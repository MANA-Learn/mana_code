// Package sourcecontrol adds reversible publication around Mayoi's Git actions.
// Source worktrees never acquire the permissions of a managed agent session.
package sourcecontrol

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/physicalpath"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

const maxIndex = 64 << 20

var ErrNoMatchingChanges = errors.New("no matching changes")

type Manager struct {
	Dir string
	mu  sync.Mutex
}
type Request struct {
	Scope        string
	Paths        []string
	All, Unstage bool
}
type image struct {
	Data   []byte
	Exists bool
	Mode   uint32
}
type Plan struct {
	request                            Request
	root, dir, head, branch, signature string
	paths                              []string
	index                              image
	text                               *string
	symlinks                           map[string]string
	editorExpanded, editorConfirmed    bool
	editorBefore                       string
}
type indexJournal struct {
	Root, Dir, Head, Branch, After string
	Before                         image
}

func sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func imageHash(i image) string {
	if !i.Exists {
		return "missing"
	}
	return sum(i.Data)
}
func (p Plan) Count() int                { return len(p.paths) }
func (p Plan) EditorStageExpanded() bool { return p.editorExpanded }
func (p Plan) ConfirmEditorStage() Plan  { p.editorConfirmed = true; return p }
func (p Plan) EditorStageContents() (string, string) {
	if p.text == nil {
		return "", ""
	}
	return p.editorBefore, *p.text
}

// Preview is opaque: Apply recomputes its paths and saved-file fingerprints.
// No object, working file, branch or real index is written while inspecting.
func (m *Manager) Preview(r *git.Repo, req Request) (Plan, error) {
	req.Paths = slices.Clone(req.Paths)
	return inspect(r, req)
}
func inspect(r *git.Repo, req Request) (Plan, error) {
	var p Plan
	if r == nil {
		return p, errors.New("no Git repository")
	}
	if e := r.Context().Err(); e != nil {
		return p, e
	}
	fresh, e := git.OpenContext(r.Context(), r.Root)
	if e != nil {
		return p, e
	}
	if fresh.Root != r.Root || fresh.Dir != r.Dir {
		return p, errors.New("repository identity changed")
	}
	if !r.Contains(req.Scope) {
		return p, errors.New("scope is outside repository")
	}
	if !vfs.IsRemote(req.Scope) {
		info, e := os.Lstat(req.Scope)
		if e != nil {
			return p, e
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return p, errors.New("opened folder was redirected")
		}
		realRoot, e := physicalpath.Resolve(r.Root)
		if e != nil {
			return p, e
		}
		realScope, e := physicalpath.Resolve(req.Scope)
		if e != nil {
			return p, e
		}
		wanted, e := filepath.Rel(r.Root, req.Scope)
		if e != nil {
			return p, e
		}
		actual, e := filepath.Rel(realRoot, realScope)
		if e != nil {
			return p, e
		}
		same := actual == wanted
		if runtime.GOOS == "windows" {
			same = strings.EqualFold(actual, wanted)
		}
		if !same || !filepath.IsLocal(actual) {
			return p, errors.New("opened folder was redirected")
		}
	}
	st, e := r.StatusWithin(req.Scope)
	if e != nil {
		return p, e
	}
	paths := slices.Clone(req.Paths)
	if req.All {
		paths = nil
		for _, entry := range st.Entries {
			wanted := entry.Untracked() || entry.Unstaged() || entry.Conflicted()
			if req.Unstage {
				wanted = entry.Staged() || entry.Conflicted()
			}
			if !wanted {
				continue
			}
			paths = append(paths, entry.Path)
			if req.Unstage && entry.Orig != "" {
				paths = append(paths, entry.Orig)
			}
		}
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)
	if len(paths) == 0 {
		return p, ErrNoMatchingChanges
	}
	if len(paths) > 100000 {
		return p, errors.New("too many selected paths")
	}
	entries := make(map[string]git.Entry, len(st.Entries))
	for _, entry := range st.Entries {
		entries[filepath.Clean(entry.Path)] = entry
	}
	fingerprints := make([]string, 0, len(paths))
	symlinks := map[string]string{}
	for _, file := range paths {
		if !SameScope(req.Scope, file) {
			return p, errors.New("selected file leaves opened folder")
		}
		rel, e := filepath.Rel(req.Scope, file)
		if e != nil || !filepath.IsLocal(rel) || rel == "." {
			return p, errors.New("selected file leaves opened folder")
		}
		// Use the same parent-link and Git-metadata protection as session/file IO,
		// with the selected folder as the boundary, without granting Store ownership.
		resolved, e := workspace.ResolveEntryPath(req.Scope, filepath.ToSlash(rel))
		if e != nil {
			return p, e
		}
		if filepath.Clean(resolved) != filepath.Clean(file) {
			return p, errors.New("selected path changed")
		}
		info, e := vfs.Lstat(file)
		if errors.Is(e, os.ErrNotExist) {
			fingerprints = append(fingerprints, file+"\x00missing")
			continue
		}
		if e != nil {
			return p, e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			// A gitlink replaced by a directory alias retains the existing
			// refusal; this branch grants only opaque file-link publication.
			if entries[filepath.Clean(file)].Submodule() || r.IndexGitlink(file) {
				return p, errors.New("submodule worktree was redirected")
			}
			target, err := vfs.ReadlinkContext(r.Context(), file)
			if err != nil {
				return p, err
			}
			if len(target) > 64<<10 {
				return p, errors.New("symlink text exceeds index preview limit")
			}
			symlinks[file] = target
			fingerprints = append(fingerprints, file+"\x00symlink:"+sum([]byte(target)))
			continue
		}
		if info.IsDir() {
			entry := entries[filepath.Clean(file)]
			if !entry.Submodule() && !entry.Untracked() {
				return p, errors.New("selected directory is not a changed submodule or nested repository")
			}
			if e := validateGitlinkDirectory(req.Scope, file); e != nil {
				return p, e
			}
			hash := ""
			if !req.Unstage {
				var exists bool
				hash, exists, e = r.WorkSubproject(file, false)
				if e != nil {
					return p, e
				}
				if !exists {
					return p, errors.New("submodule has no checked-out commit to stage")
				}
			}
			fingerprints = append(fingerprints, file+"\x00gitlink:"+hash)
			continue
		}
		if !info.Mode().IsRegular() {
			return p, errors.New("staging this entry requires regular files")
		}
		hash := ""
		if !req.Unstage {
			hash, e = r.WorkingHash(file)
			if e != nil {
				return p, e
			}
		}
		fingerprints = append(fingerprints, fmt.Sprintf("%s\x00%d:%d:%s", file, info.Mode().Perm(), info.Size(), hash))
	}
	idx, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return p, e
	}
	// Unstage only changes the index; later disk edits need not invalidate it.
	if req.Unstage {
		fingerprints = paths
	}
	signature, _ := json.Marshal([]any{r.Root, r.Dir, req.Scope, st.Head, st.Branch, imageHash(idx), fingerprints})
	return Plan{request: req, root: r.Root, dir: r.Dir, head: st.Head, branch: st.Branch, signature: sum(signature), paths: paths, index: idx, symlinks: symlinks}, nil
}
func readIndex(file string) (image, error) {
	info, e := vfs.Lstat(file)
	if errors.Is(e, os.ErrNotExist) {
		return image{}, nil
	}
	if e != nil {
		return image{}, e
	}
	if !info.Mode().IsRegular() {
		return image{}, errors.New("Git index is not a regular file")
	}
	b, e := vfs.ReadFileLimit(file, maxIndex)
	return image{Data: b, Exists: true, Mode: uint32(info.Mode().Perm())}, e
}

// Apply writes only an alternate index until validation and the recovery record
// are durable. Other files, HEAD and refs are never published by this API.
func (m *Manager) Apply(r *git.Repo, p Plan) (checkpoint string, result error) {
	if p.editorExpanded && !p.editorConfirmed {
		return "", errors.New("review and confirm the combined index changes before staging")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.root || r.Dir != p.dir {
		return "", errors.New("plan belongs to another repository")
	}
	tx, e := lockIndex(r, p.index.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("index cleanup: %v; checkpoint %s: %v", e, checkpoint, result)
		}
	}()
	current, e := inspect(r, p.request)
	if e != nil {
		return "", e
	}
	if current.signature != p.signature {
		return "", errors.New("saved files, HEAD, branch or index changed; refresh")
	}
	if p.text != nil {
		if e := r.EnsureIdle(); e != nil {
			return "", e
		}
	}
	if e = tx.prepare(current.index); e != nil {
		return "", e
	}
	alt, e := r.InIndex(tx.temp())
	if e != nil {
		return "", e
	}
	if p.text != nil {
		e = alt.StageText(p.paths[0], *p.text)
	} else if p.request.Unstage {
		e = alt.Unstage(p.paths...)
	} else {
		var regular []string
		for _, path := range p.paths {
			if _, link := p.symlinks[path]; !link {
				regular = append(regular, path)
			}
		}
		if len(regular) > 0 {
			e = alt.Stage(regular...)
		}
		for _, path := range p.paths {
			if target, link := p.symlinks[path]; link && e == nil {
				e = alt.StageSymlink(path, target)
			}
		}
	}
	if e != nil {
		return "", e
	}
	after, e := readIndex(tx.temp())
	if e != nil {
		return "", e
	}
	latest, e := inspect(r, p.request)
	if e != nil {
		return "", e
	}
	if latest.signature != p.signature {
		return "", errors.New("saved files, HEAD, branch or index changed during preparation")
	}
	if p.text != nil {
		if e := r.EnsureIdle(); e != nil {
			return "", e
		}
	}
	checkpoint, e = m.save(indexJournal{Root: r.Root, Dir: r.Dir, Head: p.head, Branch: p.branch, After: imageHash(after), Before: current.index})
	if e != nil {
		return "", e
	}
	if e = r.Context().Err(); e != nil {
		return checkpoint, e
	}
	if e = tx.publish(after); e != nil {
		return checkpoint, fmt.Errorf("index publication failed; recovery %s: %w", checkpoint, e)
	}
	return checkpoint, nil
}

func (m *Manager) journalPath(r *git.Repo) string {
	return filepath.Join(m.Dir, "source-index", sum([]byte(r.Root+"\x00"+r.Dir))+".json")
}
func (m *Manager) HasUndo(r *git.Repo) bool {
	if r == nil {
		return false
	}
	_, e := os.Stat(m.journalPath(r))
	return e == nil
}
func (m *Manager) save(j indexJournal) (string, error) {
	return m.saveRecord("source-index", j.Root, j.Dir, j)
}
func (m *Manager) saveRecord(kind, root, gitDir string, record any) (string, error) {
	if !filepath.IsAbs(m.Dir) {
		return "", errors.New("recovery directory must be absolute")
	}
	dir := filepath.Join(m.Dir, kind)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	data, e := json.Marshal(record)
	if e != nil {
		return "", e
	}
	// Keep a unique recovery record even if publishing or updating the pointer
	// fails. The pointer replaces only this worktree's previous index operation.
	backup := filepath.Join(dir, "checkpoint-"+workspace.ID()+".json")
	file, e := os.OpenFile(backup, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	_, e = file.Write(data)
	if e == nil {
		e = file.Sync()
	}
	closed := file.Close()
	if e == nil {
		e = closed
	}
	if e != nil {
		return backup, e
	}
	pointer := filepath.Join(dir, sum([]byte(root+"\x00"+gitDir))+".json")
	tmp, e := os.CreateTemp(dir, ".index-*")
	if e != nil {
		return backup, e
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, e = tmp.Write(data)
	if e == nil {
		e = tmp.Sync()
	}
	closed = tmp.Close()
	if e == nil {
		e = closed
	}
	if e == nil {
		e = os.Rename(name, pointer)
	}
	return backup, e
}

// Undo restores only the index, preserving subsequent working-file edits. A
// changed index, HEAD or branch refuses undo rather than overwriting Git work.
func (m *Manager) Undo(r *git.Repo) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil {
		return "", errors.New("no Git repository")
	}
	if e := r.EnsureIdle(); e != nil {
		return "", e
	}
	data, e := vfs.ReadFileLimit(m.journalPath(r), maxIndex*2+(1<<20))
	if e != nil {
		return "", e
	}
	var j indexJournal
	if e = json.Unmarshal(data, &j); e != nil {
		return "", e
	}
	if j.Root != r.Root || j.Dir != r.Dir {
		return "", errors.New("recovery belongs to another worktree")
	}
	tx, e := lockIndex(r, j.Before.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("index cleanup: %v; checkpoint %s: %v", e, checkpoint, result)
		}
	}()
	fresh, e := git.OpenContext(r.Context(), r.Root)
	if e != nil {
		return "", e
	}
	if fresh.Root != j.Root || fresh.Dir != j.Dir {
		return "", errors.New("repository identity changed")
	}
	head, branch, e := r.HeadAndBranch()
	if e != nil {
		return "", e
	}
	current, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return "", e
	}
	if head != j.Head || branch != j.Branch || imageHash(current) != j.After {
		return "", errors.New("HEAD, branch or index changed after SCM operation; undo refused")
	}
	if len(j.Before.Data) > maxIndex || (!j.Before.Exists && len(j.Before.Data) != 0) {
		return "", errors.New("invalid recovery index")
	}
	if e = tx.prepare(j.Before); e != nil {
		return "", e
	}
	alt, e := r.InIndex(tx.temp())
	if e != nil {
		return "", e
	}
	if e = alt.CheckIndex(); e != nil {
		return "", fmt.Errorf("invalid recovery index: %w", e)
	}
	head, branch, e = r.HeadAndBranch()
	if e != nil {
		return "", e
	}
	latest, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return "", e
	}
	if head != j.Head || branch != j.Branch || imageHash(latest) != j.After {
		return "", errors.New("HEAD, branch or index changed during restore preparation")
	}
	if e = r.EnsureIdle(); e != nil {
		return "", e
	}
	checkpoint, e = m.save(indexJournal{Root: r.Root, Dir: r.Dir, Head: j.Head, Branch: j.Branch, After: imageHash(j.Before), Before: current})
	if e != nil {
		return checkpoint, e
	}
	if e = r.Context().Err(); e != nil {
		return checkpoint, e
	}
	if e = tx.publish(j.Before); e != nil {
		return checkpoint, fmt.Errorf("index restore failed; recovery %s: %w", checkpoint, e)
	}
	return checkpoint, nil
}

// SameScope is shared with UI selection validation without interpreting a Git
// pathspec. All command arguments name literal paths.
func SameScope(root, file string) bool {
	if remote.Is(root) {
		if !remote.Within(root, file) {
			return false
		}
		_, base, _ := remote.Split(root)
		_, target, _ := remote.Split(file)
		return base != target
	}
	if remote.Is(file) {
		return false
	}
	rel, e := filepath.Rel(root, file)
	return e == nil && filepath.IsLocal(rel) && rel != "." && !strings.ContainsRune(rel, 0)
}
func WithinScope(root, p string) bool {
	if remote.Is(root) {
		return remote.Within(root, p)
	}
	if remote.Is(p) {
		return false
	}
	rel, e := filepath.Rel(root, p)
	return e == nil && filepath.IsLocal(rel) && !strings.ContainsRune(rel, 0)
}
