// Package workspace owns isolated session directories and reversible checkpoints.
package workspace

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/physicalpath"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type File struct {
	Data []byte
	Mode uint32
}
type Snapshot struct {
	Head, Index string
	Files       map[string]File
}
type Session struct {
	ID, Name, Project, Dir string
	Base                   Snapshot
	Backup                 string
	Attention              int
	Message                string
}
type Store struct {
	Root     string
	Sessions []*Session
	mu       sync.RWMutex
}
type Preview struct {
	SessionID, Digest string
	Files             int
	Restoring         bool
	Current, Target   Snapshot
}
type journal struct {
	Before, After Snapshot
	SessionID     string
	Created       time.Time
}

func New(root string) (*Store, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	s := &Store{Root: root}
	data, err := os.ReadFile(filepath.Join(root, "sessions.json"))
	if err == nil {
		err = json.Unmarshal(data, &s.Sessions)
	}
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return s, err
}
func (s *Store) save() error {
	data, err := json.MarshalIndent(s.Sessions, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.Root, "sessions.json")
	if err = os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
func ID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func Git(dir string, args ...string) ([]byte, error) {
	return gitInput(dir, nil, "", args...)
}
func gitInput(dir string, stdin []byte, index string, args ...string) ([]byte, error) {
	if remote.Is(dir) {
		return remoteGit(dir, stdin, index, args...)
	}
	c := exec.Command("git", append([]string{"-c", "core.quotepath=false", "-c", "color.ui=false", "-C", dir}, args...)...)
	hide(c)
	// Inherited repository overrides must never redirect a managed operation.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			continue
		}
		c.Env = append(c.Env, entry)
	}
	c.Env = append(c.Env, "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	if index != "" {
		c.Env = append(c.Env, "GIT_INDEX_FILE="+index)
	}
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	c.Stderr = &stderr
	b, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, stderr.String())
	}
	return b, nil
}
func Root(dir string) (string, error) {
	b, e := Git(dir, "rev-parse", "--show-toplevel")
	if e != nil {
		return "", e
	}
	if host := remote.HostOf(dir); host != "" {
		return remote.Path(host, strings.TrimSpace(string(b))), nil
	}
	return filepath.Clean(strings.TrimSpace(string(b))), nil
}
func (s *Store) Create(project, name string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := Root(project)
	if err != nil {
		return nil, err
	}
	head, err := checkpointHead(root)
	if err != nil {
		return nil, err
	}
	id := ID()
	dir := s.sessionDir(root, id)
	destination := dir
	if _, rp, ok := remote.Split(dir); ok {
		destination = rp
	}
	if _, err = Git(root, "worktree", "add", "--detach", destination, head); err != nil {
		return nil, fmt.Errorf("session was not registered; inspect %s for a partial checkout: %w", dir, err)
	}
	// The source worktree and its dirty index are never modified.
	base, err := Capture(dir)
	if err != nil {
		return nil, retainedSessionWorktree(dir, err)
	}
	v := &Session{ID: id, Name: name, Project: root, Dir: dir, Base: base}
	previous := s.Sessions
	s.Sessions = append(s.Sessions, v)
	if err = s.save(); err != nil {
		s.Sessions = previous
		return nil, retainedSessionWorktree(dir, err)
	}
	return v, nil
}
func (s *Store) owned(v *Session) error {
	if v != nil && remote.Is(v.Dir) {
		return s.ownedSSH(v)
	}
	if v == nil || filepath.Clean(v.Dir) != filepath.Join(s.Root, "worktrees", v.ID) || strings.ContainsAny(v.ID, "/\\.") {
		return errors.New("session directory is not managed by MANA")
	}
	root, e := Root(v.Dir)
	if e != nil {
		return e
	}
	actual, e := physicalpath.Resolve(root)
	if e != nil {
		return e
	}
	want, e := physicalpath.Resolve(v.Dir)
	if e != nil {
		return e
	}
	if !strings.EqualFold(actual, want) {
		return errors.New("worktree root changed")
	}
	base, e := physicalpath.Resolve(s.Root)
	if e != nil {
		return e
	}
	if !strings.EqualFold(want, filepath.Join(base, "worktrees", v.ID)) {
		return errors.New("managed worktree was redirected")
	}
	if _, e = Git(v.Dir, "symbolic-ref", "-q", "HEAD"); e == nil {
		return errors.New("session switched to a named branch; rollback refused")
	}
	return nil
}
func Capture(dir string) (Snapshot, error) {
	return captureIndex(dir, "")
}
func captureIndex(dir, index string) (Snapshot, error) {
	git := func(args ...string) ([]byte, error) { return gitInput(dir, nil, index, args...) }
	out := Snapshot{Files: map[string]File{}}
	b, e := git("rev-parse", "HEAD")
	if e != nil {
		return out, e
	}
	out.Head = strings.TrimSpace(string(b))
	b, e = git("write-tree")
	if e != nil {
		return out, e
	}
	out.Index = strings.TrimSpace(string(b))
	b, e = git("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if e != nil {
		return out, e
	}
	// Submodules cannot be checkpointed as ordinary files.
	stages, e := git("ls-files", "--stage", "-z")
	if e != nil {
		return out, e
	}
	for _, entry := range bytes.Split(stages, []byte{0}) {
		if bytes.HasPrefix(entry, []byte("160000 ")) {
			return out, errors.New("prototype checkpoints do not support submodules")
		}
	}
	total := 0
	for _, name := range strings.Split(string(b), "\x00") {
		if name == "" {
			continue
		}
		path, e := safePath(dir, name)
		if e != nil {
			return out, e
		}
		info, e := vfs.Lstat(path)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return out, e
		}
		if !info.Mode().IsRegular() {
			return out, fmt.Errorf("checkpoint only supports regular files: %s", name)
		}
		if info.Size() > 16<<20 {
			return out, fmt.Errorf("checkpoint file exceeds 16 MB: %s", name)
		}
		data, e := vfs.ReadFileLimit(path, 16<<20)
		if e != nil {
			return out, e
		}
		total += len(data)
		if total > 64<<20 {
			return out, errors.New("prototype checkpoint exceeds 64 MB")
		}
		out.Files[name] = File{data, uint32(info.Mode().Perm())}
	}
	return out, nil
}

// ResolvePath shares checkpoint containment checks with explicit file actions.
// Names are slash-relative, and must never name the workspace itself or .git.
func ResolvePath(root, name string) (string, error) { return safePath(root, name) }

func safePath(root, name string) (string, error) {
	return resolvePath(root, name, false)
}

// ResolveEntryPath validates the entry's parents without following its leaf.
// Only link-metadata/index callers use it; normal file/rollback IO retains
// ResolvePath's remote final-link refusal and its other existing guards.
func ResolveEntryPath(root, name string) (string, error) {
	return resolvePath(root, name, true)
}

func resolvePath(root, name string, entry bool) (string, error) {
	if host, _, ok := remote.Split(root); ok {
		if name == "" || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\:") {
			return "", errors.New("unsafe remote path")
		}
		for _, part := range strings.Split(name, "/") {
			if part == ".." || part == "." || strings.EqualFold(part, ".git") {
				return "", errors.New("unsafe remote path")
			}
		}
		_, base, _ := remote.Split(root)
		if entry {
			return vfs.ResolveLeafUnder(root, remote.Path(host, base+"/"+name))
		}
		return vfs.ResolveUnder(root, remote.Path(host, base+"/"+name), true)
	}
	canonicalRoot, e := physicalpath.Resolve(root)
	if e != nil {
		return "", e
	}
	if name == "" || filepath.IsAbs(name) || strings.Contains(name, "\\") {
		return "", errors.New("unsafe checkpoint path")
	}
	parts := strings.Split(name, "/")
	for _, p := range parts {
		if p == ".." || p == "." || strings.EqualFold(p, ".git") || strings.Contains(p, ":") {
			return "", errors.New("unsafe checkpoint path")
		}
	}
	path := filepath.Join(root, filepath.FromSlash(name))
	rel, e := filepath.Rel(root, path)
	if e != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("path escapes session")
	}
	// Refuse parent symlinks and Windows junctions resolving outside the worktree.
	for parent := filepath.Dir(path); parent != root; parent = filepath.Dir(parent) {
		info, e := os.Lstat(parent)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return "", e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("symlink parent refused")
		}
		real, e := physicalpath.Resolve(parent)
		if e != nil {
			return "", e
		}
		r, e := filepath.Rel(canonicalRoot, real)
		if e != nil || strings.HasPrefix(r, "..") {
			return "", errors.New("redirected parent refused")
		}
		expected, e := filepath.Rel(root, parent)
		if e != nil {
			return "", e
		}
		same := r == expected
		if runtime.GOOS == "windows" {
			same = strings.EqualFold(r, expected)
		}
		if !same {
			return "", errors.New("redirected parent refused")
		}
	}
	return path, nil
}
func digest(v Snapshot) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func different(a, b Snapshot) int {
	n := 0
	for p, f := range a.Files {
		g, ok := b.Files[p]
		if !ok || !bytes.Equal(f.Data, g.Data) || f.Mode != g.Mode {
			n++
		}
	}
	for p := range b.Files {
		if _, ok := a.Files[p]; !ok {
			n++
		}
	}
	return n
}
func (s *Store) Preview(v *Session, restore bool) (Preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.preview(v, restore)
}
func (s *Store) preview(v *Session, restore bool) (Preview, error) {
	p := Preview{}
	if e := s.owned(v); e != nil {
		return p, e
	}
	if e := sessionOperationIdle(v); e != nil {
		return p, e
	}
	cur, e := Capture(v.Dir)
	if e != nil {
		return p, e
	}
	target := v.Base
	if restore {
		if v.Backup == "" {
			return p, errors.New("no rollback backup")
		}
		b, e := os.ReadFile(v.Backup)
		if e != nil {
			return p, e
		}
		var j journal
		if e = json.Unmarshal(b, &j); e != nil {
			return p, e
		}
		if j.SessionID != v.ID {
			return p, errors.New("backup belongs to another session")
		}
		if digest(cur) != digest(j.After) {
			return p, errors.New("files changed after rollback; automatic undo refused")
		}
		target = j.Before
	}
	return Preview{v.ID, digest(cur), different(cur, target), restore, cur, target}, nil
}
func (s *Store) Apply(v *Session, p Preview) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fresh, e := s.preview(v, p.Restoring)
	if e != nil {
		return e
	}
	if p.SessionID != v.ID || p.Digest != fresh.Digest {
		return errors.New("files changed since preview; refresh before rollback")
	}
	// Recompute target from trusted persisted state; never trust a caller supplied snapshot.
	j := journal{fresh.Current, fresh.Target, v.ID, time.Now()}
	data, e := json.Marshal(j)
	if e != nil {
		return e
	}
	backup := filepath.Join(s.Root, "checkpoints", v.ID+"-"+ID()+".json")
	if e = os.MkdirAll(filepath.Dir(backup), 0700); e != nil {
		return e
	}
	if e = os.WriteFile(backup, data, 0600); e != nil {
		return e
	}
	old := v.Backup
	v.Backup = backup
	if e = s.save(); e != nil {
		v.Backup = old
		return e
	}
	if e = sessionOperationIdle(v); e != nil {
		return e
	}
	if e = applyFiles(v.Dir, fresh.Current, fresh.Target); e != nil {
		return fmt.Errorf("partial rollback; recovery checkpoint at %s: %w", backup, e)
	}
	if _, e = Git(v.Dir, "read-tree", fresh.Target.Index); e != nil {
		return e
	}
	if _, e = Git(v.Dir, "update-ref", "--no-deref", "HEAD", fresh.Target.Head, fresh.Current.Head); e != nil {
		return e
	}
	return nil
}
func applyFiles(root string, from, to Snapshot) error {
	names := make([]string, 0, len(from.Files)+len(to.Files))
	seen := map[string]bool{}
	for p := range from.Files {
		seen[p] = true
		names = append(names, p)
	}
	for p := range to.Files {
		if !seen[p] {
			names = append(names, p)
		}
	}
	sort.Strings(names)
	// Validate the entire operation before its first write.
	for _, p := range names {
		path, e := safePath(root, p)
		if e != nil {
			return e
		}
		info, e := vfs.Lstat(path)
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return e
		}
		if e == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("refusing to overwrite non-file %s", p)
		}
	}
	for _, p := range names {
		path, e := safePath(root, p)
		if e != nil {
			return e
		}
		f, ok := to.Files[p]
		if !ok {
			if e := fileRemove(path); e != nil && !errors.Is(e, os.ErrNotExist) {
				return e
			}
			continue
		}
		if e := vfs.MkdirAll(filepath.Dir(path)); e != nil {
			return e
		}
		if e := fileWrite(path, f.Data, os.FileMode(f.Mode)); e != nil {
			return e
		}
		if e := fileChmod(path, os.FileMode(f.Mode)); e != nil {
			return e
		}
	}
	return nil
}
func Diff(v *Session) (string, error) {
	b, e := Git(v.Dir, "diff", "--no-ext-diff", "--no-textconv", "--stat", v.Base.Head, "--")
	if e != nil {
		return "", e
	}
	d, e := Git(v.Dir, "diff", "--no-ext-diff", "--no-textconv", "--no-color", v.Base.Head, "--")
	if e != nil {
		return "", e
	}
	out := string(b) + "\n" + string(d)
	u, e := Git(v.Dir, "ls-files", "--others", "--exclude-standard", "-z")
	if e != nil {
		return "", e
	}
	for _, p := range strings.Split(string(u), "\x00") {
		if p == "" {
			continue
		}
		path, e := ResolveEntryPath(v.Dir, p)
		if e != nil {
			return "", e
		}
		info, e := vfs.Lstat(path)
		if e != nil {
			return "", e
		}
		out += "\n+++ New file: " + p + "\n"
		if (!info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0) || info.Size() > 1<<20 {
			out += "[preview omitted]\n"
			continue
		}
		data, e := readPreviewEntry(path, info)
		if e != nil {
			return "", e
		}
		if bytes.IndexByte(data, 0) >= 0 {
			out += "[binary file]\n"
		} else {
			for line := range strings.SplitSeq(string(data), "\n") {
				out += "+" + line + "\n"
			}
		}
	}
	if strings.TrimSpace(out) == "" {
		out = "No changes in this session."
	}
	if len(out) > 2<<20 {
		out = out[:2<<20] + "\n[diff preview truncated]"
	}
	return out, nil
}

// ReadDiff serializes reads with MANA's checkpoint mutations. External writers
// are observed by the file monitor and trigger another read.
func (s *Store) ReadDiff(v *Session) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Diff(v)
}
