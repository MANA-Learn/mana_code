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
	"slices"
)

func (a *application) newShell() {
	a.createShell()
}

func (a *application) activeTerminalTab() *sessionView {
	f := a.fileSpace()
	if f == nil || a.scmVisible || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.selected != nil && !a.showFiles {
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
	keepClosed(f, closedFile{tab: settings.Tab{Terminal: true, TerminalKind: "shell", File: f.root}, column: col.id, columnAt: slices.Index(f.columns, col), at: len(col.tabs) + slices.Index(columnTerminals(col), s), weight: col.weight})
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
	f.nextTerminal++
	s := &sessionView{standalone: true, data: &workspace.Session{ID: fmt.Sprintf("shell-%d", f.nextTerminal), Name: fmt.Sprintf("Shell %d", f.nextTerminal), Dir: f.root, Project: f.root}}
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
	if s == nil || !s.standalone || !a.knownTerminal(s) || !sshOnline(s.data.Dir) || a.busy || s.running {
		return
	}
	command := shell("")
	if c, dir, ok := remote.Lookup(s.data.Dir); ok {
		command = c.TerminalCommand(dir)
	}
	a.launch(s, command)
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
		a.trackTerminal(s.data.Dir, s.term)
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
