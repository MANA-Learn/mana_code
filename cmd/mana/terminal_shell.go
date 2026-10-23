// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi panel.go startTerminal/spawnTerminal/newTerminal at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Shells retain MANA scope guards.
package main

import (
	"fmt"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"slices"
)

func (a *application) newShell() {
	a.createShell()
}

func (a *application) activeTerminalTab() *sessionView {
	f := a.fileSpace()
	if f == nil || f.activeImage != nil || a.scmVisible || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.selected != nil && !a.showFiles {
		return nil
	}
	col := f.currentColumn()
	if col != nil && col.terminalActive {
		return col.terminal
	}
	return nil
}

// Like Mayoi reopen.go, retain only the terminal's directory and position.
func (a *application) closeShellTab(f *fileWorkspace, s *sessionView) {
	col := terminalColumn(f, s)
	if col == nil {
		return
	}
	if !s.standalone {
		a.terminalToPanel(f, s)
		return
	}
	keepClosed(f, closedFile{tab: settings.Tab{Terminal: true, TerminalKind: "shell", File: f.root}, column: col.id, columnAt: slices.Index(f.columns, col), at: slices.Index(col.orderedTabs(), columnTab{term: s}), weight: col.weight})
	a.closeShell(s)
	a.activateColumn(f, col, true)
}

func (a *application) createShell() *sessionView {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy || !sshOnline(f.root) {
		return nil
	}
	s := a.shellPlaceholder(f)
	if s == nil {
		a.reportError("At most sixteen shell terminals per workspace")
		return nil
	}
	f.panelTerminal, a.keyTerm = s, s
	a.terminalPanel(f).Hidden = false
	a.scmVisible = false
	f.focusTerminal = true
	f.focusTerminalTarget = s
	a.startShell(s)
	return s
}

func (a *application) shellPlaceholder(f *fileWorkspace) *sessionView {
	if f.closed || len(f.terminals) >= 16 {
		return nil
	}
	directory := f.root
	if f.loose {
		var err error
		directory, err = os.UserHomeDir()
		if err != nil || !filepath.IsAbs(directory) {
			a.reportError("Cannot find a home directory for the terminal")
			return nil
		}
	}
	f.nextTerminal++
	s := &sessionView{standalone: true, data: &workspace.Session{ID: fmt.Sprintf("shell-%d", f.nextTerminal), Name: fmt.Sprintf("Shell %d", f.nextTerminal), Dir: f.root, Project: f.root}}
	s.shellDirectory = directory
	for _, owner := range a.sessions {
		if owner.data.Dir == f.root && (!slices.Contains(a.projects, f.root) || a.selected == owner) {
			s.owner = owner
			s.data.Project = owner.data.Project
			break
		}
	}
	f.terminals = append(f.terminals, s)
	return s
}

func (a *application) startShell(s *sessionView) {
	a.startShellWithResult(s, nil)
}

func (a *application) startShellWithResult(s *sessionView, started func(bool)) {
	if s == nil || !s.standalone || !a.knownTerminal(s) || !sshOnline(s.data.Dir) || a.busy || s.running {
		if started != nil {
			started(false)
		}
		return
	}
	command := shell("")
	if c, dir, ok := remote.Lookup(s.data.Dir); ok {
		command = c.TerminalCommand(dir)
		if len(command) == 0 {
			a.reportError("Terminal error: cannot prepare SSH shell")
			if started != nil {
				started(false)
			}
			return
		}
	}
	a.launchWithResult(s, command, started)
}

// Adapts pinned Mayoi columns.go splitRight's terminal branch and panel.go
// newTerminalTab. A split starts a fresh shell, never the agent's command.
func (a *application) splitTerminalRight(f *fileWorkspace, source *sessionView) {
	if f == nil || f.closed || a.busy || !a.knownTerminal(source) || source.data.Dir != f.root || !sshOnline(f.root) {
		return
	}
	from := f.currentColumn()
	if from == nil || from.activeTab() != (columnTab{term: source}) {
		return
	}
	if len(f.columns) >= 8 {
		a.reportError("At most eight columns can be open")
		return
	}
	s := a.shellPlaceholder(f)
	if s == nil {
		a.reportError("At most sixteen shell terminals per workspace")
		return
	}
	f.nextColumn++
	from.weight /= 2
	col := &fileColumn{id: f.nextColumn, weight: from.weight}
	f.columns = slices.Insert(f.columns, f.column+1, col)
	a.terminalToColumn(f, s, col)
	a.startShellWithResult(s, func(ok bool) {
		if ok || f.closed {
			return
		}
		focused := a.fileRoot() == f.root && f.currentColumn() == col
		a.closeShell(s)
		f.pruneDiffColumn(col)
		if !slices.Contains(f.columns, col) && slices.Contains(f.columns, from) {
			from.weight += col.weight
		}
		if focused {
			if slices.Contains(f.columns, from) {
				a.activateColumn(f, from, true)
			} else if len(f.columns) > 0 {
				a.activateColumn(f, f.currentColumn(), true)
			}
		}
		a.scheduleFileLayout(f)
	})
}

func (a *application) newShellTab() {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy {
		return
	}
	col := a.terminalTargetColumn(f)
	if s := a.createShell(); s != nil {
		a.terminalToColumn(f, s, col)
	}
}

func (a *application) terminalTargetColumn(f *fileWorkspace) *fileColumn {
	col := f.currentColumn()
	if col == nil {
		f.nextColumn++
		col = &fileColumn{id: f.nextColumn, tabs: slices.Clone(f.docs), active: f.active, weight: 1}
		f.columns = append(f.columns, col)
		for _, d := range f.docs {
			a.bindLayoutView(f, d)
		}
	}
	return col
}

func (a *application) moveTerminalEditor() {
	f, s := a.fileSpace(), a.currentTerminal()
	if f == nil || f.closed || a.busy {
		return
	}
	if s == nil {
		a.newShellTab()
		return
	}
	if terminalColumn(f, s) != nil {
		a.terminalToPanel(f, s)
		return
	}
	a.terminalToColumn(f, s, a.terminalTargetColumn(f))
}

func (a *application) closeShell(s *sessionView) {
	if s == nil || !s.standalone || !a.knownTerminal(s) {
		return
	}
	f := a.files[s.data.Dir]
	col := terminalColumn(f, s)
	activeColumn := col != nil && f.currentColumn() == col && col.terminalActive && col.terminal == s
	activePanel := col == nil && (f.panelTerminal == s || a.keyTerm == s)
	a.cancelTerminalTransfers(s)
	s.generation++
	s.running = false
	if s.term != nil {
		a.trackTerminal(s.terminalDirectory(), s.term)
		s.term.Close()
		s.term = nil
	}
	if col != nil {
		detachColumnTerminal(col, s)
	}
	f.terminals = slices.DeleteFunc(f.terminals, func(v *sessionView) bool { return v == s })
	if f.panelTerminal == s {
		f.panelTerminal = nil
		f.panelTerminal = a.panelSession(f, a.selected)
	}
	if a.keyTerm == s {
		a.keyTerm = nil
	}
	if f.focusTerminalTarget == s {
		f.focusTerminal = false
		f.focusTerminalTarget = nil
	}
	if a.fileRoot() == f.root {
		if activeColumn {
			a.activateColumn(f, col, true)
		} else if activePanel {
			if f.panelTerminal == nil {
				a.tabTerminal = false
			}
			if next := f.panelTerminal; next != nil {
				a.keyTerm = next
				f.focusTerminal = true
				f.focusTerminalTarget = next
			} else if current := f.currentColumn(); current != nil {
				a.activateColumn(f, current, true)
			} else if f.active != nil {
				f.active.Focus()
			}
		}
	}
	a.scheduleFileLayout(f)
}
