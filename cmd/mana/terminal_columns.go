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
	if f == nil || s == nil {
		return nil
	}
	for _, col := range f.columns {
		if col.terminal == s || slices.Contains(col.terminals, s) {
			return col
		}
	}
	return nil
}

func columnTerminals(col *fileColumn) []*sessionView {
	if col == nil {
		return nil
	}
	if col.terminal != nil && !slices.Contains(col.terminals, col.terminal) {
		return append(slices.Clone(col.terminals), col.terminal)
	}
	return col.terminals
}

func detachColumnTerminal(col *fileColumn, s *sessionView) {
	at := slices.Index(col.orderedTabs(), columnTab{term: s})
	active := col.activeTab() == (columnTab{term: s})
	col.terminals = slices.DeleteFunc(columnTerminals(col), func(v *sessionView) bool { return v == s })
	if col.terminal == s {
		col.terminalView.CancelFocus()
		col.terminal = nil
		if len(col.terminals) > 0 {
			col.terminal = col.terminals[len(col.terminals)-1]
		}
		if col.terminal == nil {
			col.terminalActive = false
			if col.active == nil && col.diff != nil {
				col.diffActive = true
			}
		}
	}
	if active {
		if tabs := col.orderedTabs(); len(tabs) > 0 {
			col.selectTab(tabs[min(max(at, 0), len(tabs)-1)])
		}
	}
}

func (a *application) terminalToColumn(f *fileWorkspace, s *sessionView, col *fileColumn) {
	if f == nil || f.closed || !a.knownTerminal(s) || s.data.Dir != f.root || !slices.Contains(f.columns, col) {
		return
	}
	if from := terminalColumn(f, s); from != nil && from != col {
		detachColumnTerminal(from, s)
	}
	if !slices.Contains(columnTerminals(col), s) {
		col.terminals = append(columnTerminals(col), s)
		col.insertAfterActive(columnTab{term: s})
	}
	col.terminal, col.terminalActive = s, true
	col.diffActive = false
	col.image = nil
	a.keyTerm = s
	f.activeImage = nil
	a.showFiles, a.scmVisible, a.tabTerminal = true, false, false
	a.closePreferences()
	a.activateColumn(f, col, true)
	f.panelTerminal = a.panelSession(f, a.selected)
	a.terminalPanel(f).Hidden = f.panelTerminal == nil
	a.keepTerminalPanel(f)
	a.scheduleFileLayout(f)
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
	reusable := len(last.tabs) == 0 && len(last.diffs) == 0 && (last.terminal == nil && last.locked || last.terminal == s)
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
		detachColumnTerminal(from, s)
	}
	if !slices.Contains(columnTerminals(last), s) {
		last.terminals = append(columnTerminals(last), s)
	}
	last.terminal, last.terminalActive, last.locked = s, true, true
	last.diffActive = false
	last.image = nil
	a.fileOpenColumn(f)
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	f.activeImage = nil
	a.closePreferences()
	a.activateColumn(f, last, true)
	f.panelTerminal = a.panelSession(f, a.selected)
	a.terminalPanel(f).Hidden = f.panelTerminal == nil
	a.keepTerminalPanel(f)
	a.scheduleFileLayout(f)
}

func (a *application) terminalToPanel(f *fileWorkspace, s *sessionView) {
	if f == nil || s == nil || f.closed || s.data.Dir != f.root || a.fileRoot() != f.root {
		return
	}
	if col := terminalColumn(f, s); col != nil {
		active := f.currentColumn() == col
		col.terminalView.CancelFocus()
		col.body.CancelFocus()
		detachColumnTerminal(col, s)
		f.pruneDiffColumn(col)
		if active {
			a.activateColumn(f, a.fileOpenColumn(f), s.term == nil)
		}
	}
	a.terminalPanel(f).Hidden = false
	a.tabTerminal = false
	f.panelTerminal, a.keyTerm = s, s
	f.focusTerminal = true
	f.focusTerminalTarget = s
	a.keepTerminalPanel(f)
	a.scheduleFileLayout(f)
}

func (a *application) sessionTerminalView(c *ui.Context, f *fileWorkspace, s *sessionView, handle *ui.Handle) {
	if s.term == nil {
		ui.Column(c).Grow(1).Center().Children(func() {
			if s.standalone {
				ui.Button(c, a.tr("Start shell")).Disabled(a.busy || !sshOnline(s.data.Dir)).OnClick(func() { a.startShell(s) })
			} else {
				ui.Text(c, a.tr("Launch the session agent to use this terminal.")).TextColor(muted)
			}
		})
		return
	}
	view := terminal.View(c, s.term).Fill().Bind(&s.terminalHandle)
	if a.tabDraggingFile {
		if drag, ok := ui.Drop[tabDrag](view); ok && drag.file != nil {
			a.queueWorkspaceTerminalDrop(f, s, *drag.file)
		}
	}
	if paths := view.DroppedFiles(); paths != nil {
		a.queueTerminalFileDrop(f, s, paths)
	}
	if handle != nil {
		view = view.Bind(handle)
	}
	if f.focusTerminal && (f.focusTerminalTarget == nil || f.focusTerminalTarget == s) {
		view.Focus()
		f.focusTerminal = false
		f.focusTerminalTarget = nil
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
	ui.Row(c).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
		ui.Button(c, a.tr("Move terminal to panel")).OnClick(func() { a.terminalToPanel(f, s) })
		if s.standalone {
			ui.Button(c, a.tr("Close shell")).OnClick(func() { a.closeShellTab(f, s) })
		}
		a.terminalAttentionAction(c, s)
	})
	a.sessionTerminalView(c, f, s, &col.terminalView)
}
