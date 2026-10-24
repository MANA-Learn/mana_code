// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi app.go closeFolder, columns.go closeTabs/closeAll, session.go
// closeKeeping and projects.go closeProjectThen/dropProject at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA retains worktrees/checkpoints.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/settings"
	"maps"
	"path/filepath"
	"slices"
)

type scopeClose struct {
	owner         bool
	done          func()
	project, dir  string
	whole, saving bool
	failures      uint64
	message       string
}

func (a *application) workspaceClosed(project, dir string) bool {
	if a.settings == nil {
		return false
	}
	if slices.Contains(a.settings.ClosedProjects, project) {
		return true
	}
	s := a.settings.Sessions[dir]
	return s != nil && s.Closed
}

func (a *application) openWorkspaceState(dir string) {
	if a.settings == nil {
		return
	}
	if old := a.settings.Sessions[dir]; old != nil && old.Closed {
		next := *old
		next.Closed = false
		a.settings.Sessions[dir] = &next
	}
}

func (a *application) keepActiveProject() {
	if a.settings == nil {
		return
	}
	root := a.project
	a.settings.ActiveProject = &root
	a.settings.ActiveSession = ""
	if a.selected != nil {
		a.settings.ActiveSession = a.selected.data.ID
	}
	if a.windows != nil {
		a.windows.rememberNativeFrames()
	}
	if err := a.settings.PersistState(); err != nil {
		a.reportError("Active project: " + err.Error())
	}
}

func (a *application) requestScopeClose(whole bool) {
	if a.project == "" || a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.scopeClose != nil {
		return
	}
	a.ensureSettings()
	p := &scopeClose{project: a.project, dir: a.fileRoot(), whole: whole}
	a.scopeClose = p
	if len(a.scopeDirty(p)) == 0 && a.scopeRunning(p) == 0 && !a.scopeSaving(p) {
		a.finishScopeClose(p, false)
	}
}

func (p *scopeClose) ownsSession(s *sessionView) bool {
	return p.owner || s.data.Project == p.project && (p.whole || s.data.Dir == p.dir)
}

func (a *application) scopeFiles(p *scopeClose) []*fileWorkspace {
	roots := map[string]bool{p.dir: true}
	if p.whole {
		roots[p.project] = true
		for _, s := range a.sessions {
			if p.ownsSession(s) {
				roots[s.data.Dir] = true
			}
		}
	}
	var out []*fileWorkspace
	for root, f := range a.files {
		if f.closed || !p.owner && !roots[root] {
			continue
		}
		// An explicitly opened project at a worktree root keeps its own buffers.
		if !p.owner && root != p.project && slices.Contains(a.projects, root) {
			continue
		}
		out = append(out, f)
	}
	slices.SortFunc(out, func(x, y *fileWorkspace) int {
		if x.root < y.root {
			return -1
		}
		if x.root > y.root {
			return 1
		}
		return 0
	})
	return out
}

func (a *application) scopeDirty(p *scopeClose) []*editor.Document {
	var docs []*editor.Document
	for _, f := range a.scopeFiles(p) {
		for _, d := range f.docs {
			if d.Dirty() {
				docs = append(docs, d)
			}
		}
	}
	return docs
}

func (a *application) scopeSaving(p *scopeClose) bool {
	for _, f := range a.scopeFiles(p) {
		if len(f.opening) > 0 {
			return true
		}
		for _, d := range f.docs {
			if d.Saving {
				return true
			}
		}
	}
	return false
}

func (a *application) scopeRunning(p *scopeClose) int {
	count := 0
	a.eachTerminal(func(s *sessionView) {
		if p.ownsSession(s) && s.running {
			count++
		}
	})
	return count
}

func (a *application) saveScopeAndClose(p *scopeClose) {
	if a.scopeClose != p || a.busy || a.scopeSaving(p) {
		return
	}
	p.failures = a.failures
	p.message = ""
	p.saving = true
	for _, f := range a.scopeFiles(p) {
		for _, d := range f.docs {
			if d.Dirty() {
				a.saveFile(f, d)
			}
		}
	}
	a.closeScopeTick()
}

func (a *application) closeScopeTick() {
	p := a.scopeClose
	if p == nil || !p.saving || a.scopeSaving(p) || a.busy {
		return
	}
	if len(a.untitledSaves) > 0 || a.filePrompt != nil && a.filePrompt.action == "Save as" {
		return
	}
	p.saving = false
	if a.failures != p.failures || len(a.scopeDirty(p)) > 0 {
		p.message = "Files remain open: a save failed or the buffer changed. Review conflicts and try again."
		return
	}
	a.finishScopeClose(p, false)
}

func (a *application) finishScopeClose(p *scopeClose, discard bool) {
	if a.scopeClose != p || a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.scopeSaving(p) {
		return
	}
	if !discard && len(a.scopeDirty(p)) > 0 {
		return
	}
	files := a.scopeFiles(p)
	// Remember the complete layout before buffers or processes are released.
	failures := a.failures
	for _, f := range files {
		if l := a.layoutState(f); l.loaded && !l.failed && !l.restoring {
			l.dirty = true
			a.persistFileLayout(f)
		}
	}
	if a.failures != failures {
		p.message = "Could not save layout; folders remain open."
		return
	}
	old := a.settings.State
	if p.owner {
		if a.nativeFrame != nil && a.nativeFrame.dropProject(a) {
			a.scopeClose = nil
			if p.done != nil {
				p.done()
			}
		} else {
			p.message = "Could not save project close state; project remains open."
		}
		return
	}
	next := maps.Clone(old.Sessions)
	if next == nil {
		next = map[string]*settings.Session{}
	}
	for _, f := range files {
		state := settings.Session{}
		if prev := next[f.root]; prev != nil {
			state = *prev
		}
		state.Closed = true
		next[f.root] = &state
	}
	if !p.whole {
		state := settings.Session{}
		if prev := next[p.dir]; prev != nil {
			state = *prev
		}
		state.Closed = true
		next[p.dir] = &state
	}
	a.settings.Sessions = next
	if p.whole {
		a.settings.ClosedProjects = append(slices.Clone(old.ClosedProjects), p.project)
		order := slices.Clone(a.projects)
		if a.windows != nil {
			order = a.windows.projectOrder(a, old.ProjectOrder)
		}
		a.settings.ProjectOrder = slices.DeleteFunc(order, func(root string) bool { return root == p.project })
	}
	active := a.project == p.project && a.fileRoot() == p.dir
	if p.whole {
		active = a.project == p.project
	}
	if active {
		empty := ""
		a.settings.ActiveProject = &empty
		a.settings.ActiveSession = ""
	}
	if err := a.settings.PersistState(); err != nil {
		a.settings.State = old
		p.message = "Could not save close state; folders remain open."
		a.reportError("Close: " + err.Error())
		return
	}
	// Data/checkpoints and project worktrees remain on disk.
	for _, s := range a.sessions {
		if p.ownsSession(s) {
			a.cancelTerminalTransfers(s)
			s.generation++
			s.running = false
			s.attention = 0
			if s.term != nil {
				a.trackTerminal(s.terminalDirectory(), s.term)
				s.term.Close()
				s.term = nil
			}
			s.watchGeneration++
			s.reviewBuild++
			s.reviewLoading = false
			if s.monitor != nil {
				s.monitor.Close()
				s.monitor = nil
			}
		}
	}
	var shells []*sessionView
	a.eachTerminal(func(s *sessionView) {
		if s.standalone && p.ownsSession(s) {
			shells = append(shells, s)
		}
	})
	for _, s := range shells {
		a.closeShell(s)
	}
	for _, f := range files {
		f.close()
		delete(a.files, f.root)
	}
	if p.whole {
		a.projects = slices.DeleteFunc(a.projects, func(root string) bool { return root == p.project })
	}
	a.scopeClose = nil
	if active {
		a.selected = nil
		a.project = ""
		a.projectRestorePending = ""
		a.keyTerm = nil
		a.preview = nil
		a.hunkPreview = nil
		a.scmVisible = false
		a.tabTerminal = false
		a.quickOpen = false
		a.reviewRoot = ""
		a.resetKeys()
		if p.whole && len(a.projects) > 0 {
			a.showProject(a.projects[0])
		} else {
			a.keepActiveProject()
		}
	}
	a.status = "Closed folder · " + filepath.Base(p.dir)
	if p.whole {
		a.status = "Closed project · " + filepath.Base(p.project)
	}
}

func (a *application) closeScopeView(c *ui.Context) {
	p := a.scopeClose
	if p == nil {
		return
	}
	kind := "folder"
	path := p.dir
	if p.whole {
		kind = "project"
		path = p.project
	}
	ui.Column(c.Key("close-scope")).Padding(12).Gap(6).Background(panel).Children(func() {
		if p.owner {
			kind = "project group"
		}
		ui.Text(c, fmt.Sprintf(a.tr("Close %s: %s"), a.tr(kind), path)).Bold().SingleLine()
		ui.Text(c, fmt.Sprintf(a.tr("%d unsaved files · %d running terminals will stop. Worktrees and checkpoints stay on disk."), len(a.scopeDirty(p)), a.scopeRunning(p))).TextColor(amber)
		if p.owner {
			ui.Text(c, a.tr("This includes this project's aliases and Loose files.")).FontSize(11).TextColor(muted)
		}
		if p.message != "" {
			ui.Text(c, p.message).TextColor(amber)
		}
		if p.saving {
			ui.Text(c, a.tr("Saving files…")).TextColor(muted)
		}
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Button(c, a.tr("Keep open")).OnClick(a.cancelScopeClose)
			blocked := p.saving || a.busy || a.scopeSaving(p)
			ui.Button(c, a.tr("Save and close")).Disabled(blocked).OnClick(func() { a.saveScopeAndClose(p) })
			ui.Button(c, a.tr("Discard and close")).Disabled(blocked).OnClick(func() { a.finishScopeClose(p, true) })
		})
	})
}

func (a *application) cancelScopeClose() {
	a.cancelCommandMacro()
	a.scopeClose = nil
	if a.windows != nil && a.windows.pendingLayout {
		a.post(func() {
			if a.windows != nil {
				a.windows.syncProjectTabs()
			}
		})
	}
}
