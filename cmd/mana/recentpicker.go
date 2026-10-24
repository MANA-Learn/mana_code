// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/recentpicker.go. MANA preserves all workspaces on selection and
// opens remote recents through the existing guarded SSH connection flow.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/workspace"
	"strings"
)

type recentPicker struct {
	open        bool
	query       string
	sel         int
	dirs, names []string
}

func (a *application) openRecentPicker() {
	a.ensureSettings()
	a.quickOpen = false
	r := recentPicker{open: true, dirs: a.settings.RecentExcept(a.project)}
	r.names = make([]string, len(r.dirs))
	for i, dir := range r.dirs {
		r.names[i] = remote.Display(dir)
	}
	a.recents = r
}

func (a *application) clearRecent() {
	a.ensureSettings()
	old := a.settings.State
	// Clearing navigation history must not delete unsent review comments.
	kept := map[string]*settings.Session{}
	for root, s := range a.settings.Sessions {
		if s != nil && (len(s.Review) > 0 || a.files[root] != nil && !a.files[root].closed) {
			kept[root] = s
		}
	}
	a.settings.Recent, a.settings.Sessions = nil, kept
	if e := a.settings.PersistState(); e != nil {
		a.settings.State = old
		a.reportError("Recent folders: " + e.Error())
		return
	}
	if a.recents.open {
		a.openRecentPicker()
	}
	a.status = "Recent folder history cleared"
}

func (a *application) recentPickerView(c *ui.Context) {
	r := &a.recents
	if !r.open {
		return
	}
	results := workspace.Fuzzy(r.names, strings.TrimSpace(r.query), 60)
	if strings.TrimSpace(r.query) == "" {
		results = nil
		for i := range r.names {
			results = append(results, workspace.Match{Index: i})
		}
	}
	choose := func(i int) {
		if i < 0 || i >= len(results) || a.busy {
			return
		}
		root := r.dirs[results[i].Index]
		r.open = false
		a.openFolderPath(root)
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.9))
		if a.escapeOverlay(back) {
			a.cancelCommandMacro()
			r.open = false
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label(a.tr("Open Recent")).Children(func() {
				in := a.textInput(c, &r.query).Label(a.tr("Open Recent")).Placeholder(a.tr("Find a recent folder")).AutoFocus()
				if in.Changed() {
					r.sel = 0
				}
				if a.defaultShortcut(in, "picker.next", 0, ui.KeyDown) {
					r.sel = min(r.sel+1, len(results)-1)
				}
				if a.defaultShortcut(in, "picker.previous", 0, ui.KeyUp) {
					r.sel = max(r.sel-1, 0)
				}
				if in.Submitted() {
					choose(r.sel)
				}
				ui.Scroll(c).MaxHeight(380).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for i, m := range results {
							row := ui.ButtonBase(c.Key(r.dirs[m.Index])).Label(a.tr("Open ")+r.dirs[m.Index]).FillWidth().MinHeight(32).Padding(5, 8)
							if i == r.sel {
								row.Background(a.pal.Active)
								row.ScrollIntoView()
							}
							if row.Clicked() {
								choose(i)
							}
							row.Children(func() { ui.Text(c, r.names[m.Index]).SingleLine().Grow(1).MinWidth(0) })
						}
						if len(results) == 0 {
							ui.Text(c, a.tr("No matching recent folders")).TextColor(muted).Padding(10)
						}
					})
				})
				ui.Row(c).Gap(8).Children(func() {
					ui.Button(c, a.tr("Clear recent folder history")).OnClick(a.clearRecent)
					ui.Button(c, a.tr("Close recent folders")).OnClick(func() { a.cancelCommandMacro(); r.open = false })
				})
			})
		})
	})
}
