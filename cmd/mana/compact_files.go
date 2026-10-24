// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Sidebar header/actions and single status row adapt pinned Mayoi
// 119343b4458453c0a52f9bce8238fc5903cd9eff sidebar.go and view.go.
package main

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"strings"
)

func (a *application) fileSidebarHeader(c *ui.Context, f *fileWorkspace) {
	ui.Row(c).Height(34).Padding(0, 6).Gap(2).AlignItems(ui.Center).Children(func() {
		a.iconButton(c, iconFiles, a.tr("Files")).OnClick(func() { a.showSearch = false; a.showFileSidebar(f) })
		a.iconButton(c, iconSearch, a.tr("Search")).Disabled(f.loose).OnClick(a.openSearch)
		title := "EXPLORER"
		if a.showSearch {
			title = "SEARCH"
		}
		ui.Text(c, a.tr(title)).FontSize(11).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
		ui.MenuButton(c, "⋯", func(m *ui.Menu) {
			if m.Item(a.tr("Open files…")).Disabled(a.busy).Chosen() {
				a.chooseLocalFiles()
			}
			if m.Item(a.tr("Source Control")).Disabled(f.loose).Chosen() {
				a.openSCM()
			}
		}).Label(a.tr("Files actions")).Height(24).Padding(0, 4)
	})
	ui.Row(c).Height(24).Padding(0, 6).Gap(2).AlignItems(ui.Center).Children(func() {
		title := filepath.Base(a.project)
		if f.loose {
			title = a.tr("Loose files")
		}
		ui.Text(c, strings.ToUpper(title)).FontSize(11).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
		a.iconButton(c, iconFilePlus, a.tr("New file")).Disabled(a.busy).OnClick(func() {
			if f.loose {
				a.newUntitledFile()
			} else {
				a.askFileAction(f, "New file", "")
			}
		})
		a.iconButton(c, iconFolderPlus, a.tr("New folder")).Disabled(a.busy || f.loose).OnClick(func() { a.askFileAction(f, "New folder", "") })
		a.iconButton(c, iconRefresh, a.tr("Refresh files")).OnClick(func() {
			if !f.loose {
				a.refreshFolderCapability(a.project)
				f.tree.Refresh()
				f.stale = true
			}
			for _, d := range f.docs {
				a.checkDisk(f, d, false)
			}
		})
	})
}

func (a *application) workspaceDocumentStatus(c *ui.Context) {
	if !a.showFiles || a.settingsOpen || a.keys != nil && a.keys.open {
		return
	}
	_, d := a.activeDocument()
	if d == nil {
		return
	}
	if mode := d.VimLabel(); mode != "" {
		ui.Text(c, mode).FontSize(10).TextColor(accent).SingleLine().Padding(0, 6).Shrink(0)
	}
	ui.Text(c, d.Status()).FontSize(10).TextColor(muted).SingleLine().MaxWidthPercent(45).MinWidth(0).Shrink(1)
}
