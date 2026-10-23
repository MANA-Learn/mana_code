// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi scm.go discard/discardChosen supplies grouping and local Trash versus
// SSH removal semantics. MANA extends its existing guarded recovery transaction.
package sourcecontrol

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
)

const maxDiscardBatchBytes = 32 << 20

type discardFile struct {
	Path, BeforeHash, AfterHash string
	Before, After               image
}
type DiscardBatchPlan struct {
	plan      Plan
	files     []discardFile
	untracked map[string]bool
}

func (p DiscardBatchPlan) Count() int          { return len(p.files) }
func (p DiscardBatchPlan) UntrackedCount() int { return len(p.untracked) }
func (p DiscardBatchPlan) Paths() []string     { return slices.Clone(p.plan.paths) }

func (m *Manager) PreviewDiscardBatch(r *git.Repo, scope string, paths []string) (DiscardBatchPlan, error) {
	var out DiscardBatchPlan
	if r == nil {
		return out, errors.New("no Git repository")
	}
	if err := r.EnsureIdle(); err != nil {
		return out, err
	}
	p, err := inspect(r, Request{Scope: scope, Paths: slices.Clone(paths)})
	if err != nil {
		return out, err
	}
	if len(p.paths) > 10000 {
		return out, errors.New("too many files for one revert")
	}
	status, err := r.StatusWithin(scope)
	if err != nil {
		return out, err
	}
	entries := map[string]git.Entry{}
	for _, e := range status.Entries {
		entries[e.Path] = e
	}
	out = DiscardBatchPlan{plan: p, untracked: map[string]bool{}}
	total := 0
	for _, path := range p.paths {
		entry := entries[path]
		if entry.Conflicted() || entry.Submodule() {
			return DiscardBatchPlan{}, errors.New("resolve conflicts and leave submodules out of file revert")
		}
		if entry.Untracked() {
			out.untracked[path] = true
		} else if err = r.CheckRegularIndexFile(path, maxDiscardFile); err != nil {
			return DiscardBatchPlan{}, err
		}
		before, e := readWorkingImage(path)
		if e != nil {
			return DiscardBatchPlan{}, e
		}
		total += len(before.Data)
		if total > maxDiscardBatchBytes {
			return DiscardBatchPlan{}, errors.New("revert recovery exceeds 32 MiB")
		}
		out.files = append(out.files, discardFile{Path: path, Before: before, BeforeHash: workingFingerprint(before)})
	}
	return out, nil
}

func (m *Manager) DiscardBatch(r *git.Repo, p DiscardBatchPlan, trash func(string) error) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.plan.root || r.Dir != p.plan.dir || len(p.files) == 0 {
		return "", errors.New("revert belongs to another repository")
	}
	tx, err := lockIndex(r, p.plan.index.Mode)
	if err != nil {
		return "", err
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("revert lock cleanup; recovery %s: %v: %w", checkpoint, result, e)
		}
	}()
	fresh, err := m.PreviewDiscardBatch(r, p.plan.request.Scope, p.plan.paths)
	if err != nil {
		return "", err
	}
	if fresh.plan.signature != p.plan.signature {
		return "", errors.New("file or repository changed since revert preview")
	}
	for i, f := range p.files {
		if !sameWorkingImage(fresh.files[i].Before, f.Before) || fresh.untracked[f.Path] != p.untracked[f.Path] {
			return "", errors.New("file changed since revert preview")
		}
	}
	if err = tx.prepare(p.plan.index); err != nil {
		return "", err
	}
	alt, err := r.InIndex(tx.temp())
	if err != nil {
		return "", err
	}
	j := discardJournal{Root: r.Root, Dir: r.Dir, Scope: p.plan.request.Scope, Head: p.plan.head, Branch: p.plan.branch, Index: imageHash(p.plan.index), Files: slices.Clone(p.files)}
	total := 0
	for i := range j.Files {
		f := &j.Files[i]
		if !p.untracked[f.Path] {
			data, mode, e := alt.CheckoutIndexFile(f.Path, maxDiscardFile)
			if e != nil {
				return "", e
			}
			f.After = image{Data: data, Mode: uint32(mode), Exists: true}
		}
		f.AfterHash = workingFingerprint(f.After)
		total += len(f.Before.Data) + len(f.After.Data)
		if total > maxDiscardBatchBytes {
			return "", errors.New("revert recovery exceeds 32 MiB")
		}
	}
	return m.applyDiscardBatch(r, j, trash)
}

func checkDiscardBatch(r *git.Repo, j discardJournal, after bool) error {
	if err := r.EnsureIdle(); err != nil {
		return err
	}
	paths := make([]string, 0, len(j.Files))
	for _, f := range j.Files {
		paths = append(paths, f.Path)
	}
	// Unstage inspection fingerprints repository state without rehashing files
	// already restored earlier in the group. Every file is checked separately.
	p, err := inspect(r, Request{Scope: j.Scope, Paths: paths, Unstage: true})
	if err != nil {
		return err
	}
	if p.head != j.Head || p.branch != j.Branch || imageHash(p.index) != j.Index {
		return errors.New("HEAD, branch or index changed; group revert refused")
	}
	for _, f := range j.Files {
		expected := f.Before
		if after {
			expected = f.After
		}
		current, e := readWorkingImage(f.Path)
		if e != nil {
			return e
		}
		if !sameWorkingImage(current, expected) {
			return fmt.Errorf("file changed: %s", f.Path)
		}
	}
	return r.Context().Err()
}

func restoreDiscardFile(scope string, f discardFile, trash func(string) error) error {
	if !f.After.Exists && f.Before.Exists && !remote.Is(f.Path) {
		if trash == nil {
			return errors.New("local untracked files require system Trash")
		}
		rel, err := filepath.Rel(scope, f.Path)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			return errors.New("Trash file leaves opened folder")
		}
		resolved, err := workspace.ResolvePath(scope, filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		if filepath.Clean(resolved) != filepath.Clean(f.Path) {
			return errors.New("Trash path changed")
		}
		current, err := readWorkingImage(f.Path)
		if err != nil {
			return err
		}
		if !sameWorkingImage(current, f.Before) {
			return errors.New("file changed before Trash")
		}
		return trash(f.Path)
	}
	if !f.After.Exists && !f.Before.Exists {
		return nil
	}
	return restoreWorkingImage(scope, f.Path, f.After)
}

func (m *Manager) applyDiscardBatch(r *git.Repo, j discardJournal, trash func(string) error) (checkpoint string, result error) {
	if err := checkDiscardBatch(r, j, false); err != nil {
		return "", err
	}
	data, err := json.Marshal(j)
	if err != nil {
		return "", err
	}
	if len(data) > 64<<20 {
		return "", errors.New("recovery record exceeds 64 MiB")
	}
	checkpoint, err = m.saveRecord("source-discard", r.Root, r.Dir, j)
	if err != nil {
		return checkpoint, err
	}
	if err = checkDiscardBatch(r, j, false); err != nil {
		return checkpoint, err
	}
	// Filesystems do not provide a multi-file atomic replacement. Preserve all
	// before images first, then roll back only files still matching our writes.
	touched := 0
	for i, f := range j.Files {
		current, e := readWorkingImage(f.Path)
		if e == nil && !sameWorkingImage(current, f.Before) {
			e = errors.New("file changed during group revert")
		}
		if e == nil {
			e = r.Context().Err()
		}
		if e == nil {
			e = restoreDiscardFile(j.Scope, f, trash)
			touched = i + 1
		}
		if e != nil {
			err = e
			break
		}
	}
	if err == nil {
		err = checkDiscardBatch(r, j, true)
	}
	if err != nil {
		var rollback error
		for i := touched - 1; i >= 0; i-- {
			f := j.Files[i]
			current, e := readWorkingImage(f.Path)
			if e == nil && sameWorkingImage(current, f.Before) {
				continue
			}
			if e == nil && !sameWorkingImage(current, f.After) {
				e = errors.New("concurrent edit; recovery will not overwrite it")
			}
			if e == nil {
				e = restoreWorkingImage(j.Scope, f.Path, f.Before)
			}
			if e != nil {
				rollback = errors.Join(rollback, fmt.Errorf("%s: %w", f.Path, e))
			}
		}
		return checkpoint, fmt.Errorf("group revert failed; recovery %s: %w", checkpoint, errors.Join(err, rollback))
	}
	j.Complete = true
	final, e := m.saveRecord("source-discard", r.Root, r.Dir, j)
	if e != nil {
		return checkpoint, fmt.Errorf("group restored; final record failed, draft %s: %w", checkpoint, e)
	}
	return final, nil
}

func (m *Manager) undoDiscardBatch(r *git.Repo, scope string, j discardJournal, trash []func(string) error) (checkpoint string, result error) {
	if j.Root != r.Root || j.Dir != r.Dir || !j.Complete || len(j.Files) > 10000 || !r.Contains(scope) {
		return "", errors.New("invalid group recovery record")
	}
	seen := map[string]bool{}
	total := 0
	for _, f := range j.Files {
		if seen[f.Path] || !SameScope(scope, f.Path) || !SameScope(j.Scope, f.Path) {
			return "", errors.New("group recovery is outside this folder or has duplicate paths")
		}
		seen[f.Path] = true
		for _, im := range []image{f.Before, f.After} {
			if len(im.Data) > maxDiscardFile || im.Mode&^uint32(0777) != 0 || !im.Exists && len(im.Data) != 0 {
				return "", errors.New("invalid group recovery image")
			}
			total += len(im.Data)
		}
		if f.BeforeHash != workingFingerprint(f.Before) || f.AfterHash != workingFingerprint(f.After) {
			return "", errors.New("group recovery checksum mismatch")
		}
	}
	if total > maxDiscardBatchBytes {
		return "", errors.New("group recovery exceeds limit")
	}
	p, err := inspect(r, Request{Scope: j.Scope, Paths: []string{j.Files[0].Path}, Unstage: true})
	if err != nil {
		return "", err
	}
	tx, err := lockIndex(r, p.index.Mode)
	if err != nil {
		return "", err
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("group recovery lock cleanup; record %s: %v: %w", checkpoint, result, e)
		}
	}()
	inverse := j
	inverse.Files = slices.Clone(j.Files)
	inverse.Complete = false
	for i := range inverse.Files {
		f := &inverse.Files[i]
		f.Before, f.After = f.After, f.Before
		f.BeforeHash, f.AfterHash = f.AfterHash, f.BeforeHash
	}
	var remove func(string) error
	if len(trash) > 0 {
		remove = trash[0]
	}
	return m.applyDiscardBatch(r, inverse, remove)
}
