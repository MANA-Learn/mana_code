// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi projects.go closeProjectThen/dropProject/closeOthers, using
// MANA's existing asynchronous save, worktree and terminal retirement guards.
package main

import (
	"mana/internal/mayoi/settings"
	"maps"
	"slices"
)

func (a *application) closeProjectCommand() {
	if a.nativeFrame != nil {
		a.nativeFrame.closeProject(a, nil)
		return
	}
	a.requestScopeClose(true)
}

func (f *nativeFrame) closeProject(a *application, done func()) {
	if f.closing || f.merged || a.windowUnavailable() || !slices.Contains(f.tabs, a) {
		return
	}
	if a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.sourceBusyScope != "" || a.scopeClose != nil || a.anySaving() {
		a.status = "Wait for current file operations before closing this project."
		return
	}
	if len(f.tabs) < 2 {
		if f.win != nil {
			f.win.Close()
		}
		return
	}
	f.activate(a)
	p := &scopeClose{owner: true, whole: true, project: a.project, dir: a.fileRoot(), done: done}
	a.scopeClose = p
	if len(a.scopeDirty(p)) == 0 && a.scopeRunning(p) == 0 && !a.scopeSaving(p) {
		a.finishScopeClose(p, false)
	}
}

func (f *nativeFrame) dropProject(a *application) bool {
	at := slices.Index(f.tabs, a)
	if at < 0 || a.windowUnavailable() || f.closing {
		return false
	}
	if len(f.tabs) < 2 {
		if f.win == nil {
			return false
		}
		a.allowQuit = true
		f.win.Close()
		return true
	}
	nextActive := f.active
	remaining := slices.Delete(slices.Clone(f.tabs), at, at+1)
	if nextActive == a {
		nextActive = remaining[min(at, len(remaining)-1)]
	}
	old := a.settings.State
	next := old
	next.ClosedProjects = slices.Clone(old.ClosedProjects)
	for _, root := range a.projects {
		if !slices.Contains(next.ClosedProjects, root) {
			next.ClosedProjects = append(next.ClosedProjects, root)
		}
	}
	next.ProjectOrder = slices.DeleteFunc(slices.Clone(old.ProjectOrder), func(root string) bool { return slices.Contains(a.projects, root) })
	next.NativeFrames = slices.DeleteFunc(slices.Clone(old.NativeFrames), func(saved settings.NativeFrame) bool { return saved.ID == a.nativeFrameID })
	next.Sessions = maps.Clone(old.Sessions)
	delete(next.Sessions, a.looseID())
	root := nextActive.project
	next.ActiveProject = &root
	next.ActiveSession = ""
	if nextActive.selected != nil {
		next.ActiveSession = nextActive.selected.data.ID
	}
	a.settings.State = next
	if err := a.settings.PersistState(); err != nil {
		a.settings.State = old
		a.reportError("Close project: " + err.Error())
		return false
	}
	a.nativeClosing = true
	f.tabs = remaining
	if f.active == a {
		f.active = nil
	}
	f.activate(nextActive)
	a.setPostWindow(nil)
	f.g.closedNative(a)
	return true
}

func (f *nativeFrame) closeOthers(keep *application) {
	if f.closing || !slices.Contains(f.tabs, keep) {
		return
	}
	others := slices.DeleteFunc(slices.Clone(f.tabs), func(a *application) bool { return a == keep })
	var next func()
	next = func() {
		if f.closing || !slices.Contains(f.tabs, keep) {
			return
		}
		others = slices.DeleteFunc(others, func(a *application) bool { return !slices.Contains(f.tabs, a) })
		if len(others) == 0 {
			f.activate(keep)
			return
		}
		a := others[0]
		others = others[1:]
		f.closeProject(a, next)
	}
	next()
}
