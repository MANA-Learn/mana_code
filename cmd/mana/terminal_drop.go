// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Panel chip drag/drop adapts Mayoi panel.go panel/terminalToPanel and
// view.go dropInColumn at the UPSTREAM.md pin. Moves preserve MANA's existing
// VT/process and scoped ownership; no agent is launched by dropping a tab.
package main

import "github.com/egoist/mygo/ui"

func (a *application) takeTerminalDrop(box ui.Element, f *fileWorkspace) {
	if it, over := ui.DragOver[tabDrag](box); over && it.workspace == f && it.tab.term != nil && a.validTabDrop(f, it.tab) {
		box.Border(1, accent).Background(accent.Alpha(.12))
	}
	if it, ok := ui.Drop[tabDrag](box); ok && it.workspace == f && it.tab.term != nil {
		a.post(func() {
			if a.validTabDrop(f, it.tab) {
				a.terminalToPanel(f, it.tab.term)
			}
		})
	}
}

func (a *application) terminalDropTray(c *ui.Context, f *fileWorkspace) {
	if !a.tabDragging || !a.tabDraggingTerminal {
		return
	}
	box := ui.Column(c).Height(64).MinWidth(0).Shrink(0).Center().Background(a.pal.Panel).Radius(8).Label(a.tr("Drop terminal in panel"))
	a.takeTerminalDrop(box, f)
	box.Children(func() { ui.Text(c, a.tr("Drop terminal here")).TextColor(muted) })
}
