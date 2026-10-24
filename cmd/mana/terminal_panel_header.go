// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Header/chips/icon actions adapt pinned Mayoi panel.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Existing MANA handlers retain
// process ownership, generation, drag/drop, focus and panel persistence.
package main

import (
	"github.com/egoist/mygo/ui"
)

func (a *application) terminalPanelHeader(c *ui.Context, f *fileWorkspace, owner, selected *sessionView) {
	ui.Row(c.Key("terminal-panel-header")).Label(a.tr("Terminal panel header")).MinHeight(32).MinWidth(0).
		Wrap().Padding(2, 6).Gap(4).AlignItems(ui.Center).Background(a.pal.Chrome).Children(func() {
		ui.Text(c, a.tr("TERMINAL")).FontSize(10).Bold().TextColor(muted).SingleLine()
		ui.ScrollHorizontal(c.Key("panel-terminals")).Label(a.tr("Terminal panel tabs")).Grow(1).MinWidth(64).Height(28).Children(func() {
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				selectTerm := func(v *sessionView) {
					label := v.data.Name
					if v.attention > 0 {
						label += " •"
					}
					chip := ui.ButtonBase(c.Key(v.data.ID+"-panel-select")).Label(label).Tooltip(v.data.Name).
						Padding(3, 8).Radius(5).Height(26).AlignItems(ui.Center).
						Drag(tabDrag{workspace: f, tab: columnTab{term: v}}).
						OnClick(func() { a.terminalToPanel(f, v) })
					if v == selected {
						chip.Background(a.pal.Active)
					} else if chip.Hovered() {
						chip.Background(a.pal.Hover)
					}
					chip.Children(func() { ui.Text(c, label).FontSize(11).TextColor(a.pal.Text).SingleLine().MaxWidth(180) })
					if chip.Dragging() {
						a.tabDragNow, a.tabDragTerminalNow = true, true
					}
				}
				if owner != nil {
					selectTerm(owner)
				}
				for _, v := range f.terminals {
					selectTerm(v)
				}
			})
		})
		a.terminalAttentionAction(c, selected)
		a.iconButton(c, iconPlus, a.tr("New terminal")).Disabled(a.busy).OnClick(a.newShell)
		a.iconButton(c, iconToEditor, a.tr("Move to editor area")).Disabled(a.busy).OnClick(a.moveTerminalEditor)
		a.iconButton(c, iconColumns, a.tr("Move to locked right")).Disabled(a.busy).OnClick(a.moveTerminalToLockedRight)
		if selected.standalone {
			a.iconButton(c, iconTrash, a.tr("Close shell")).OnClick(func() { a.closeShell(selected) })
		}
		icon, label := iconMaximize, "Maximize terminal"
		if a.tabTerminal {
			icon, label = iconMinimize, "Restore terminal panel"
		}
		a.iconButton(c, icon, label).OnClick(a.moveTerminalPanel)
		a.iconButton(c, iconX, a.tr("Hide terminal panel")).OnClick(a.toggleTerminalPanel)
	})
}
