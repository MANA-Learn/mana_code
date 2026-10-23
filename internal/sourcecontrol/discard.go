package sourcecontrol

import (
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
)

const maxDiscardFile = 16 << 20

type DiscardPlan struct {
	plan   Plan
	before image
}

func (p DiscardPlan) Path() string {
	if len(p.plan.paths) != 1 {
		return ""
	}
	return p.plan.paths[0]
}

type discardJournal struct {
	Files                                       []discardFile `json:",omitempty"`
	Root, Dir, Scope, Path, Head, Branch, Index string
	BeforeHash, AfterHash                       string
	Before, After                               image
	Complete                                    bool
}

func readWorkingImage(path string) (image, error) {
	info, e := vfs.Lstat(path)
	if errors.Is(e, os.ErrNotExist) {
		return image{}, nil
	}
	if e != nil {
		return image{}, e
	}
	if !info.Mode().IsRegular() {
		return image{}, errors.New("revert recovery requires a regular working file")
	}
	if info.Size() > maxDiscardFile {
		return image{}, errors.New("working file exceeds 16 MiB recovery limit")
	}
	data, e := vfs.ReadFileLimit(path, maxDiscardFile)
	return image{Data: data, Exists: true, Mode: uint32(info.Mode().Perm())}, e
}
func sameWorkingImage(a, b image) bool { return imageHash(a) == imageHash(b) && a.Mode == b.Mode }
func workingFingerprint(i image) string {
	return sum([]byte(fmt.Sprintf("%t:%d:%s", i.Exists, i.Mode, imageHash(i))))
}

func (m *Manager) PreviewDiscard(r *git.Repo, scope, path string) (DiscardPlan, error) {
	var out DiscardPlan
	if r == nil {
		return out, errors.New("no Git repository")
	}
	if e := r.EnsureIdle(); e != nil {
		return out, e
	}
	p, e := inspect(r, Request{Scope: scope, Paths: []string{path}})
	if e != nil {
		return out, e
	}
	if e = r.CheckRegularIndexFile(path, maxDiscardFile); e != nil {
		return out, e
	}
	before, e := readWorkingImage(path)
	if e != nil {
		return out, e
	}
	return DiscardPlan{plan: p, before: before}, nil
}

// Discard freezes the index used by native checkout filters, saves original
// working bytes first, and publishes that prepared result for guarded undo.
func (m *Manager) Discard(r *git.Repo, p DiscardPlan) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.plan.root || r.Dir != p.plan.dir || len(p.plan.paths) != 1 {
		return "", errors.New("revert belongs to another repository")
	}
	tx, e := lockIndex(r, p.plan.index.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("revert lock cleanup; recovery %s: %v: %w", checkpoint, result, e)
		}
	}()
	fresh, e := m.PreviewDiscard(r, p.plan.request.Scope, p.Path())
	if e != nil {
		return "", e
	}
	if fresh.plan.signature != p.plan.signature || !sameWorkingImage(fresh.before, p.before) {
		return "", errors.New("file, HEAD, branch or index changed since revert preview")
	}
	if e = tx.prepare(p.plan.index); e != nil {
		return "", e
	}
	alt, e := r.InIndex(tx.temp())
	if e != nil {
		return "", e
	}
	data, mode, e := alt.CheckoutIndexFile(p.Path(), maxDiscardFile)
	if e != nil {
		return "", e
	}
	j := discardJournal{Root: r.Root, Dir: r.Dir, Scope: p.plan.request.Scope, Path: p.Path(), Head: p.plan.head, Branch: p.plan.branch, Index: imageHash(p.plan.index), Before: p.before, After: image{Data: data, Mode: uint32(mode), Exists: true}}
	j.BeforeHash, j.AfterHash = workingFingerprint(j.Before), workingFingerprint(j.After)
	checkpoint, e = m.saveRecord("source-discard", r.Root, r.Dir, j)
	if e != nil {
		return checkpoint, e
	}
	latest, e := m.PreviewDiscard(r, j.Scope, j.Path)
	if e != nil {
		return checkpoint, e
	}
	if latest.plan.signature != p.plan.signature || !sameWorkingImage(latest.before, p.before) {
		return checkpoint, errors.New("file or repository changed during revert preparation")
	}
	if e = r.Context().Err(); e != nil {
		return checkpoint, e
	}
	if e = restoreWorkingImage(j.Scope, j.Path, j.After); e != nil {
		return checkpoint, fmt.Errorf("file restore failed; inspect file and recovery %s: %w", checkpoint, e)
	}
	j.Complete = true
	final, e := m.saveRecord("source-discard", r.Root, r.Dir, j)
	if e != nil {
		return checkpoint, fmt.Errorf("file restored; final record failed, draft %s: %w", checkpoint, e)
	}
	return final, nil
}

func (m *Manager) discardPath(r *git.Repo) string {
	return filepath.Join(m.Dir, "source-discard", sum([]byte(r.Root+"\x00"+r.Dir))+".json")
}
func (m *Manager) HasDiscardUndo(r *git.Repo) bool {
	if r == nil {
		return false
	}
	_, e := os.Stat(m.discardPath(r))
	return e == nil
}

func (m *Manager) UndoDiscard(r *git.Repo, scope string, trash ...func(string) error) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil {
		return "", errors.New("no Git repository")
	}
	data, e := vfs.ReadFileLimit(m.discardPath(r), 64<<20)
	if e != nil {
		return "", e
	}
	var j discardJournal
	if e = json.Unmarshal(data, &j); e != nil {
		return "", e
	}
	if len(j.Files) > 0 {
		return m.undoDiscardBatch(r, scope, j, trash)
	}
	if j.Root != r.Root || j.Dir != r.Dir || !j.Complete || len(j.Before.Data) > maxDiscardFile || len(j.After.Data) > maxDiscardFile || j.Before.Mode&^uint32(0777) != 0 || j.After.Mode&^uint32(0777) != 0 || (!j.Before.Exists && len(j.Before.Data) != 0) || (!j.After.Exists && len(j.After.Data) != 0) {
		return "", errors.New("invalid or incomplete file recovery record; inspect the saved checkpoint")
	}
	if j.BeforeHash != workingFingerprint(j.Before) || j.AfterHash != workingFingerprint(j.After) {
		return "", errors.New("file recovery checksum mismatch")
	}
	if !r.Contains(scope) || !SameScope(scope, j.Path) {
		return "", errors.New("file recovery is outside this folder; open its repository to review it")
	}
	if e = r.EnsureIdle(); e != nil {
		return "", e
	}
	p, e := inspect(r, Request{Scope: j.Scope, Paths: []string{j.Path}})
	if e != nil {
		return "", e
	}
	tx, e := lockIndex(r, p.index.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("file recovery lock cleanup; record %s: %v: %w", checkpoint, result, e)
		}
	}()
	check := func() error {
		p, e := inspect(r, Request{Scope: j.Scope, Paths: []string{j.Path}})
		if e != nil {
			return e
		}
		if p.head != j.Head || p.branch != j.Branch || imageHash(p.index) != j.Index {
			return errors.New("HEAD, branch or index changed after file revert; undo refused")
		}
		current, e := readWorkingImage(j.Path)
		if e != nil {
			return e
		}
		if !sameWorkingImage(current, j.After) {
			return errors.New("file changed after revert; undo refused")
		}
		return r.EnsureIdle()
	}
	if e = check(); e != nil {
		return "", e
	}
	inverse := j
	inverse.Before, inverse.After, inverse.Complete = j.After, j.Before, false
	inverse.BeforeHash, inverse.AfterHash = j.AfterHash, j.BeforeHash
	checkpoint, e = m.saveRecord("source-discard", r.Root, r.Dir, inverse)
	if e != nil {
		return checkpoint, e
	}
	if e = check(); e != nil {
		return checkpoint, e
	}
	if e = r.Context().Err(); e != nil {
		return checkpoint, e
	}
	if e = restoreWorkingImage(j.Scope, j.Path, j.Before); e != nil {
		return checkpoint, fmt.Errorf("file recovery failed; record %s: %w", checkpoint, e)
	}
	inverse.Complete = true
	final, e := m.saveRecord("source-discard", r.Root, r.Dir, inverse)
	if e != nil {
		return checkpoint, fmt.Errorf("file recovered; final record failed, draft %s: %w", checkpoint, e)
	}
	return final, nil
}

func restoreWorkingImage(scope, path string, i image) error {
	rel, e := filepath.Rel(scope, path)
	if e != nil {
		return e
	}
	resolved, e := workspace.ResolvePath(scope, filepath.ToSlash(rel))
	if e != nil {
		return e
	}
	if filepath.Clean(resolved) != filepath.Clean(path) {
		return errors.New("recovery path changed")
	}
	if !i.Exists {
		if c, rp, ok := remote.Lookup(path); ok {
			_, e = c.Run(nil, `test ! -L "$1" && test -f "$1" && rm -- "$1"`, rp)
			return e
		}
		return os.Remove(path)
	}
	if e = vfs.MkdirAll(filepath.Dir(path)); e != nil {
		return e
	}
	if _, e = vfs.WriteFile(path, i.Data, os.FileMode(i.Mode)); e != nil {
		return e
	}
	if c, rp, ok := remote.Lookup(path); ok {
		_, e = c.Run(nil, `chmod "$1" "$2"`, fmt.Sprintf("%o", i.Mode&0777), rp)
		return e
	}
	return os.Chmod(path, os.FileMode(i.Mode))
}
