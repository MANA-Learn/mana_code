package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/hunks"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

type HunkRequest struct {
	SessionID, View, Path, Action, Old, New string
	Hunk                                    linediff.Hunk
	Whole                                   bool
}
type HunkPreview struct {
	Request HunkRequest
	Digest  string
}

func (s *Store) PreviewHunk(v *Session, r HunkRequest) (HunkPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.owned(v); e != nil {
		return HunkPreview{}, e
	}
	if e := sessionOperationIdle(v); e != nil {
		return HunkPreview{}, e
	}
	cur, e := Capture(v.Dir)
	if e != nil {
		return HunkPreview{}, e
	}
	if _, e = s.hunkText(v, cur, r); e != nil {
		return HunkPreview{}, e
	}
	return HunkPreview{r, digest(cur)}, nil
}

// hunkText re-reads immutable tree objects and compares the displayed versions.
// Added/deleted files, metadata, mixed endings and EOF newline changes are not
// partial text operations. The session-wide review continues to show them.
func (s *Store) hunkText(v *Session, cur Snapshot, r HunkRequest) ([]byte, error) {
	if r.SessionID != v.ID {
		return nil, errors.New("hunk belongs to another session")
	}
	if !((r.View == UnstagedView && (r.Action == "Stage" || r.Action == "Revert")) || (r.View == StagedView && r.Action == "Unstage")) {
		return nil, errors.New("invalid hunk action for this Git layer")
	}
	if r.Whole && r.Path == "" {
		if r.Action == "Revert" {
			return nil, errors.New("whole-worktree revert requires the group preview")
		}
		return nil, nil
	}
	if _, e := safePath(v.Dir, r.Path); e != nil {
		return nil, e
	}
	if r.Whole {
		f, _, e := wholeFileTarget(v, cur, r)
		return f.Data, e
	}
	aSpec, bSpec := cur.Index+":"+r.Path, ""
	if r.View == StagedView {
		aSpec = cur.Head + ":" + r.Path
		bSpec = cur.Index + ":" + r.Path
	}
	old, ok, e := gitText(v.Dir, aSpec)
	if e != nil {
		return nil, e
	}
	if !ok {
		return nil, errors.New("partial actions require an existing tracked file")
	}
	file, exists := cur.Files[r.Path]
	if !exists {
		return nil, errors.New("partial actions require an existing working file")
	}
	newer := file.Data
	if bSpec != "" {
		newer, ok, e = gitText(v.Dir, bSpec)
		if e != nil {
			return nil, e
		}
		if !ok {
			return nil, errors.New("index file missing")
		}
	}
	for _, spec := range []string{cur.Head, cur.Index} {
		entry, e := Git(v.Dir, "ls-tree", spec, "--", r.Path)
		if e != nil {
			return nil, e
		}
		if len(entry) > 0 && !bytes.HasPrefix(entry, []byte("100644 ")) && !bytes.HasPrefix(entry, []byte("100755 ")) {
			return nil, errors.New("partial actions require regular Git files")
		}
	}
	for _, b := range [][]byte{old, newer} {
		if len(b) > 2<<20 || bytes.Count(b, []byte("\n")) > 20000 || bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
			return nil, errors.New("hunk exceeds text preview limits")
		}
		if bytes.Contains(b, []byte("\r")) && bytes.Count(b, []byte("\r\n")) != bytes.Count(b, []byte("\n")) {
			return nil, errors.New("mixed line endings: partial operation refused")
		}
		if bytes.Contains(bytes.ReplaceAll(b, []byte("\r\n"), nil), []byte("\r")) {
			return nil, errors.New("unsupported carriage return")
		}
	}
	a, b := normalize(old), normalize(newer)
	if a != r.Old || b != r.New {
		return nil, errors.New("hunk changed; refresh the diff")
	}
	if strings.HasSuffix(a, "\n") != strings.HasSuffix(b, "\n") {
		return nil, errors.New("EOF newline changes require a whole-file operation")
	}
	text, e := hunks.Apply(a, b, r.Hunk, r.Action != "Stage")
	if e != nil {
		return nil, e
	}
	endings := old
	if r.Action == "Revert" || r.Action == "Unstage" {
		endings = newer
	}
	if bytes.Contains(endings, []byte("\r\n")) {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return []byte(text), nil
}

// ApplyHunk owns Git's index lock while preparing an alternate index. Readers
// see either complete index; a competing Git writer is never overwritten.
func (s *Store) ApplyHunk(v *Session, p HunkPreview) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if remote.Is(v.Dir) {
		return s.applySSHHunk(v, p)
	}
	if e := s.owned(v); e != nil {
		return e
	}
	if e := sessionOperationIdle(v); e != nil {
		return e
	}
	dir, e := Git(v.Dir, "rev-parse", "--absolute-git-dir")
	if e != nil {
		return e
	}
	index := filepath.Join(strings.TrimSpace(string(dir)), "index")
	info, e := os.Lstat(index)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return errors.New("index is not a regular file")
	}
	lock, e := os.OpenFile(index+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if e != nil {
		return fmt.Errorf("Git index is busy: %w", e)
	}
	lockInfo, e := lock.Stat()
	if e != nil {
		lock.Close()
		return e
	}
	ours := func() bool {
		now, err := os.Lstat(index + ".lock")
		return err == nil && now.Mode().IsRegular() && os.SameFile(lockInfo, now)
	}
	ownedLock := true
	defer func() {
		lock.Close()
		if ownedLock && ours() {
			os.Remove(index + ".lock")
		}
	}()
	data, e := os.ReadFile(index)
	if e != nil {
		return e
	}
	temp := index + ".mana-" + ID()
	defer os.Remove(temp)
	defer os.Remove(temp + ".lock")
	if e = os.WriteFile(temp, data, 0600); e != nil {
		return e
	}
	cur, e := captureIndex(v.Dir, temp)
	if e != nil {
		return e
	}
	if digest(cur) != p.Digest {
		return errors.New("files, HEAD or index changed since preview; refresh")
	}
	text, e := s.hunkText(v, cur, p.Request)
	if e != nil {
		return e
	}
	after := cur
	if p.Request.Action == "Revert" {
		after.Files = make(map[string]File, len(cur.Files))
		for k, f := range cur.Files {
			after.Files[k] = f
		}
		f := after.Files[p.Request.Path]
		f.Data = text
		after.Files[p.Request.Path] = f
		if p.Request.Whole {
			f, exists, err := wholeFileTarget(v, cur, p.Request)
			if err != nil {
				return err
			}
			if exists {
				after.Files[p.Request.Path] = f
			} else {
				delete(after.Files, p.Request.Path)
			}
		}
	} else {
		run := func(b []byte, args ...string) ([]byte, error) { return gitInput(v.Dir, b, temp, args...) }
		if e = prepareFileIndex(run, p.Request, text); e != nil {
			return e
		}
		tree, e := run(nil, "write-tree")
		if e != nil {
			return e
		}
		after.Index = strings.TrimSpace(string(tree))
	}
	// Check disk and HEAD once more after preparing the alternate index.
	latest, e := captureIndex(v.Dir, temp)
	if e != nil {
		return e
	}
	latest.Index = cur.Index
	if digest(latest) != p.Digest {
		return errors.New("working files changed during hunk preparation")
	}
	if e = s.owned(v); e != nil {
		return e
	}
	if e = sessionOperationIdle(v); e != nil {
		return e
	}
	backup, e := s.saveHunkCheckpoint(v, cur, after)
	if e != nil {
		return e
	}
	if p.Request.Action == "Revert" {
		path, e := safePath(v.Dir, p.Request.Path)
		if e != nil {
			return e
		}
		if p.Request.Whole {
			e = writeWholeTarget(path, after.Files, p.Request.Path)
		} else {
			_, e = vfs.WriteFile(path, text, os.FileMode(cur.Files[p.Request.Path].Mode))
		}
		if e != nil {
			return fmt.Errorf("recovery checkpoint %s: %w", backup, e)
		}
		return nil
	}
	data, e = os.ReadFile(temp)
	if e != nil {
		return e
	}
	if _, e = lock.Write(data); e != nil {
		return e
	}
	if e = lock.Sync(); e != nil {
		return e
	}
	if e = lock.Close(); e != nil {
		return e
	}
	if !ours() {
		return fmt.Errorf("Git index lock ownership changed; recovery checkpoint %s", backup)
	}
	if e = os.Rename(index+".lock", index); e != nil {
		return fmt.Errorf("recovery checkpoint %s: %w", backup, e)
	}
	ownedLock = false
	return nil
}
func (s *Store) saveHunkCheckpoint(v *Session, before, after Snapshot) (string, error) {
	data, e := json.Marshal(journal{before, after, v.ID, time.Now()})
	if e != nil {
		return "", e
	}
	path := filepath.Join(s.Root, "checkpoints", v.ID+"-"+ID()+".json")
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return "", e
	}
	if e = os.WriteFile(path, data, 0600); e != nil {
		return "", e
	}
	old := v.Backup
	v.Backup = path
	if e = s.save(); e != nil {
		v.Backup = old
		return "", e
	}
	return path, nil
}
