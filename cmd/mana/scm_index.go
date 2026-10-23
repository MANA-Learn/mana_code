// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Multi-entry path collection adapts pinned Mayoi scm.go toggleStaged;
// MANA retains its scoped preview/checkpoint/locking implementation.
package main

import (
	"mana/internal/mayoi/git"
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
	"path/filepath"
)

func (a *application) sourceIndexManager() *sourcecontrol.Manager {
	if a.windows != nil && a.store != nil {
		return a.windows.index
	}
	if a.sourceIndex == nil && a.store != nil {
		a.sourceIndex = &sourcecontrol.Manager{Dir: a.store.Root}
	}
	return a.sourceIndex
}
func (a *application) sourceIndexAllowed(f *fileWorkspace) bool {
	if f == nil || f.closed || a.busy || a.store == nil || !sshOnline(f.root) || len(f.opening) > 0 {
		return false
	}
	if a.runningTerminalIn(f.root) {
		return false
	}
	for _, d := range f.docs {
		if d.Untitled() && (d.Dirty() || d.Saving) {
			return false
		}
	}
	allowed := true
	a.eachWindow(func(owner *application) {
		if !allowed {
			return
		}
		if owner != a && (owner.busy || owner.sourceBusyScope != "" || owner.hunkBusyRoot != "" || owner.fileBusyRoot != "") {
			allowed = false
			return
		}
		for _, space := range owner.files {
			for path := range space.opening {
				if sourcecontrol.SameScope(f.root, path) {
					allowed = false
					return
				}
			}
			for _, d := range space.docs {
				if sourcecontrol.SameScope(f.root, d.Path()) && (d.Saving || d.Dirty()) {
					allowed = false
					return
				}
			}
		}
	})
	return allowed
}
func (a *application) lockSourceIndex(f *fileWorkspace, locked bool) {
	a.fileBusyRoot = ""
	a.sourceBusyScope = ""
	if locked {
		a.fileBusyRoot = f.root
		a.sourceBusyScope = f.root
	}
	a.eachWindow(func(owner *application) {
		for _, space := range owner.files {
			for _, d := range space.docs {
				if !sourcecontrol.SameScope(f.root, d.Path()) {
					continue
				}
				d.SetReadOnly(locked)
				if !locked {
					owner.checkDisk(space, d, false)
				}
			}
		}
	})
}
func (a *application) sourcePathLocked(path string) bool {
	locked := false
	a.eachWindow(func(owner *application) {
		if owner.sourceBusyScope != "" && sourcecontrol.SameScope(owner.sourceBusyScope, path) {
			locked = true
		}
	})
	return locked
}
func (a *application) runSourceIndex(f *fileWorkspace, unstage, all, undo bool) {
	if !a.sourceIndexAllowed(f) {
		a.status = "Save buffers, stop the agent and wait for file IO before an SCM index operation."
		return
	}
	g := f.sourceControl()
	if g.repo == nil {
		return
	}
	req := sourcecontrol.Request{Scope: f.root, All: all, Unstage: unstage}
	if !all && !undo {
		if g.choice.entry == nil || g.choice.commit != nil {
			return
		}
		row := scmRow{entry: *g.choice.entry, key: g.choice.key, group: g.choice.group}
		seen := map[string]bool{}
		for _, entry := range g.scmActionEntries(row) {
			paths := []string{entry.Path}
			if unstage && entry.Orig != "" {
				paths = append(paths, entry.Orig)
			}
			for _, path := range paths {
				if !seen[path] {
					seen[path] = true
					req.Paths = append(req.Paths, path)
				}
			}
		}
	}
	a.applySourceIndex(f, g.repo, req, undo)
}
func (a *application) applySourceIndex(f *fileWorkspace, r *git.Repo, req sourcecontrol.Request, undo bool) {
	manager := a.sourceIndexManager()
	if manager == nil || !a.sourceIndexAllowed(f) {
		return
	}
	a.lockSourceIndex(f, true)
	ctx := f.sourceControl().ctx
	a.job("Preparing reversible SCM index operation…", func() (func(), error) {
		var err error
		var checkpoint string
		repo := r
		if repo == nil {
			repo, err = git.OpenContext(ctx, f.root)
		}
		if err == nil && undo {
			checkpoint, err = manager.Undo(repo)
		} else if err == nil {
			var p sourcecontrol.Plan
			p, err = manager.Preview(repo, req)
			if err == nil {
				checkpoint, err = manager.Apply(repo, p)
			}
		}
		hasUndo := manager.HasUndo(repo)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed {
				return
			}
			g := f.sourceControl()
			if repo != nil {
				g.repo = repo
			}
			g.stale = true
			g.hasIndexUndo = hasUndo
			if err != nil {
				a.reportError("SCM index: " + err.Error())
				return
			}
			action := "Stage"
			if req.Unstage {
				action = "Unstage"
			}
			if undo {
				action = "Undo SCM index"
			}
			a.status = action + " complete. Recovery: " + filepath.Base(checkpoint)
		}, nil
	})
}

func (a *application) indexFileCommandAllowed() bool {
	f := a.fileSpace()
	if !a.sourceIndexAllowed(f) {
		return false
	}
	if a.scmVisible {
		return f.scm != nil && f.scm.choice.entry != nil && f.scm.choice.commit == nil
	}
	return f.active != nil && !a.settingsOpen && !a.tabTerminal && (a.selected == nil || a.showFiles)
}
func (a *application) indexFileCommand(unstage bool) {
	if !a.indexFileCommandAllowed() {
		return
	}
	if a.scmVisible {
		a.runSourceIndex(a.fileSpace(), unstage, false, false)
		return
	}
	if a.selected != nil {
		a.stageSessionFile(unstage)
		return
	}
	f := a.fileSpace()
	a.applySourceIndex(f, f.sourceControl().repo, sourcecontrol.Request{Scope: f.root, Paths: []string{f.active.Path()}, Unstage: unstage}, false)
}
func (a *application) indexAllCommand(unstage bool) {
	f := a.fileSpace()
	if !a.sourceIndexAllowed(f) {
		return
	}
	if a.selected != nil && !a.scmVisible {
		s := a.selected
		action, view := "Stage", workspace.UnstagedView
		if unstage {
			action, view = "Unstage", workspace.StagedView
		}
		a.startHunk(s, workspace.HunkRequest{SessionID: s.data.ID, View: view, Action: action, Whole: true})
		return
	}
	a.applySourceIndex(f, f.sourceControl().repo, sourcecontrol.Request{Scope: f.root, All: true, Unstage: unstage}, false)
}
