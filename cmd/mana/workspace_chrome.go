// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff view.go titleBar,
// commandCenter and keyed main/sidebar layout. Adapted to MANA's command
// registry, session navigation and cross-owner attention dispatch.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
)

func (a *application) sessionsVisible() bool {
	return a.projectNavExpanded || !a.sessionNavSet && a.selected != nil && !a.showFiles
}

func (a *application) toggleSessions() {
	a.projectNavExpanded = !a.sessionsVisible()
	a.sessionNavSet = true
}

func (a *application) showSourceFiles() {
	if a.project == "" {
		if len(a.projects) == 0 {
			return
		}
		a.project = a.projects[0]
	}
	a.selected, a.preview = nil, nil
	a.showFiles, a.scmVisible = true, false
	a.openWorkspaceState(a.project)
	a.keepActiveProject()
}

func (a *application) workspaceHeader(c *ui.Context) {
	bar := c.TitleBar()
	width, _ := c.Size()
	compact := width-bar.Left-bar.Right < 600
	left, right := float32(168), float32(170)
	if compact {
		left, right = 70, 100
	}
	ui.Row(c.Key("workspace-header")).Label(a.tr("Workspace header")).Height(max(bar.Height, 38)).
		Padding(0, bar.Right+8, 0, bar.Left+8).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Row(c).Basis(0).Grow(1).MinWidth(left).Gap(6).AlignItems(ui.Center).Children(func() {
			menuLabel := "MANA"
			if compact {
				menuLabel = "☰"
			}
			menu := ui.MenuButton(c, menuLabel, func(m *ui.Menu) {
				for _, id := range []string{"file.new", "file.open", "file.openFolder", "file.openFolderWindow", "file.openRecent", "session.source", "session.loose", "view.sessions", "file.reveal", "remote.connect", "remote.openFolder", "remote.connectURL", "file.settings", "file.keybindings", "go.commands", "session.demo"} {
					for _, cmd := range a.commands() {
						if cmd.id == id && m.Item(localization.Command(a.menuLocale(), cmd.id, cmd.label)).Disabled(cmd.available != nil && !cmd.available()).Chosen() {
							a.post(func() { a.runCommand(cmd.id) })
						}
					}
				}
			}).Label(a.tr("Application menu")).Height(26).FontSize(11)
			if compact {
				menu.Width(36).Padding(0, 4)
			}
			if f := a.fileSpace(); f != nil {
				label := "Hide sidebar"
				if a.fileSidebarLayout(f).SidebarClosed {
					label = "Show sidebar"
				}
				icon := iconSidebar
				if a.settings.SidebarRight {
					icon = iconSidebarRight
				}
				a.iconButton(c, icon, label).OnClick(a.toggleFileSidebar)
			}
			if !compact {
				ui.Button(c, a.tr("Sessions")).Height(26).FontSize(11).Tooltip(a.tr("Show or hide sessions · agent selection and launch")).OnClick(a.toggleSessions)
			}
		})
		ui.Row(c).Width(420).MaxWidthPercent(60).MinWidth(90).Shrink(1).Children(func() { a.commandCenter(c) })
		ui.Row(c).Basis(0).Grow(1).MinWidth(right).Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			count := 0
			a.eachWindow(func(owner *application) {
				if !owner.windowUnavailable() {
					owner.eachTerminal(func(s *sessionView) { count += s.attention })
				}
			})
			next := ui.Button(c, a.tr("Next attention")).Height(26).Padding(0, 6).FontSize(11).OnClick(a.nextAttention)
			if count > 0 {
				next.TextColor(amber).Tooltip(fmt.Sprintf(a.tr("%d pending notifications · jump to original terminal"), count))
			}
			if !compact {
				ui.Button(c, a.tr("Settings")).Height(26).FontSize(11).OnClick(a.openSettings)
			}
		})
	})
}

func (a *application) commandCenter(c *ui.Context) {
	p := a.pal
	b := ui.ButtonBase(c.Key("command-center")).Label(a.tr("Quick open")).Tooltip(a.tr("Quick Open · Ctrl/⌘ P")).Height(26).
		Grow(1).MinWidth(90).MaxWidth(420).Padding(0, 10).Gap(8).Radius(6).
		AlignItems(ui.Center).Justify(ui.Center).Border(1, p.Border).Background(p.Panel)
	if b.Hovered() || b.Pressed() {
		b.Background(p.Hover)
	}
	b.Children(func() {
		ui.Icon(c, iconSearch).FontSize(12).TextColor(p.Muted)
		name := "MANA Code"
		if _, path := a.activeTabPath(); path != "" {
			name = filepath.Base(path)
			if _, d := a.activeDocument(); d != nil && d.Dirty() {
				name = "● " + name
			}
		} else if a.project != "" {
			name = filepath.Base(a.project)
		} else if a.hasLooseFiles() {
			name = "Loose files"
		}
		ui.Text(c, name).FontSize(12).TextColor(p.Text).SingleLine().MinWidth(0).Shrink(1)
		if a.project != "" {
			folder := filepath.Base(a.project)
			nameWidth, _ := c.MeasureText(0, ui.Span{Text: name, Size: 12})
			folderWidth, _ := c.MeasureText(0, ui.Span{Text: folder, Size: 11})
			if nameWidth+folderWidth+52 < b.Bounds().W {
				ui.Text(c, folder).FontSize(11).TextColor(p.Muted).SingleLine().MinWidth(0).Shrink(1)
			}
		}
	})
	if b.Clicked() {
		a.openQuick()
	}
}
