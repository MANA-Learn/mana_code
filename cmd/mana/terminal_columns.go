// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// terminalToLockedRight/terminalToColumn/terminalToPanel adapted from Mayoi
// columnlock.go/panel.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// Moving reuses the session/VT/process; it never launches an agent.
package main

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"slices"
)

func terminalColumn(f *fileWorkspace, s *sessionView) *fileColumn {
	for _, col := range f.columns {
		if col.terminal == s {
			return col
		}
	}
	return nil
}

func (a *application) moveTerminalToLockedRight() {
	f, s := a.fileSpace(), a.currentTerminal()
	if f == nil || s == nil || f.closed || s.data.Dir != f.root || a.busy {
		return
	}
	if len(f.columns) == 0 {
		f.nextColumn++
		f.columns = []*fileColumn{{id: f.nextColumn, tabs: slices.Clone(f.docs), active: f.active, weight: 1}}
		f.column = 0
		for _, d := range f.docs {
			a.bindLayoutView(f, d)
		}
	}
	from := terminalColumn(f, s)
	last := f.columns[len(f.columns)-1]
	reusable := len(last.tabs) == 0 && (last.terminal == nil && last.locked || last.terminal == s)
	if !reusable && len(f.columns) >= 8 {
		a.reportError("At most eight columns can be open")
		return
	}
	if !reusable {
		f.nextColumn++
		last.weight /= 2
		last = &fileColumn{id: f.nextColumn, weight: last.weight, locked: true}
		f.columns = append(f.columns, last)
	}
	if from != nil && from != last {
		from.terminalView.CancelFocus()
		from.terminal = nil
		from.terminalActive = false
	}
	last.terminal, last.terminalActive, last.locked = s, true, true
	a.fileOpenColumn(f)
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	f.activeImage = nil
	a.closePreferences()
	a.activateColumn(f, last, true)
	a.terminalPanel(f).Hidden = true
	a.keepTerminalPanel(f)
	a.scheduleFileLayout(f)
}

func (a *application) terminalToPanel(f *fileWorkspace, s *sessionView) {
	if f == nil || s == nil || f.closed || s.data.Dir != f.root || a.fileRoot() != f.root {
		return
	}
	if col := terminalColumn(f, s); col != nil {
		col.terminalView.CancelFocus()
		col.body.CancelFocus()
		col.terminal, col.terminalActive = nil, false
		if f.currentColumn() == col {
			a.activateColumn(f, a.fileOpenColumn(f), s.term == nil)
		}
	}
	a.terminalPanel(f).Hidden = false
	a.tabTerminal = false
	f.panelTerminal, a.keyTerm = s, s
	f.focusTerminal = true
	a.keepTerminalPanel(f)
	a.scheduleFileLayout(f)
}

func (a *application) sessionTerminalView(c *ui.Context, f *fileWorkspace, s *sessionView, handle *ui.Handle) {
	if s.term == nil {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "Launch the session agent to use this terminal.").TextColor(muted) })
		return
	}
	view := terminal.View(c, s.term).Fill()
	if handle != nil {
		view = view.Bind(handle)
	}
	if f.focusTerminal && (f.panelTerminal == nil || f.panelTerminal == s) {
		view.Focus()
		f.focusTerminal = false
	}
	if view.Focused() {
		a.keys.focus = placeTerminal
		a.keyTerm = s
	}
}

func (a *application) terminalColumnView(c *ui.Context, f *fileWorkspace, col *fileColumn) {
	s := col.terminal
	if !s.standalone {
		a.agentBar(c, s)
	}
	ui.Button(c, "Move terminal to panel").OnClick(func() { a.terminalToPanel(f, s) })
	a.sessionTerminalView(c, f, s, &col.terminalView)
}
