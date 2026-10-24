// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/commandpalette.go: grouped titles, fuzzy search, MRU and keyboard
// navigation. MANA uses the shared guarded command registry and native widgets.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
	"mana/internal/mayoi/workspace"
	"runtime"
	"slices"
	"strings"
)

func (a *application) openCommands() {
	a.ensureSettings()
	a.quickOpen = true
	a.commandMode = true
	a.quickQuery = ">"
	a.quickSelection = 0
}
func (a *application) closeQuick() {
	a.cancelCommandMacro()
	a.quickOpen = false
	if _, d := a.activeDocument(); d != nil {
		d.Focus()
	}
}
func commandTitle(cmd command) string {
	prefix, _, _ := strings.Cut(cmd.id, ".")
	group := map[string]string{"file": "File", "edit": "Edit", "sel": "Selection", "go": "Go", "view": "View", "git": "Git", "remote": "Remote", "session": "Session", "review": "Review"}[prefix]
	if strings.HasPrefix(cmd.id, "view.theme.") || strings.HasPrefix(cmd.id, "view.appearance.") {
		group = "Theme"
	}
	return group + ": " + cmd.label
}
func (a *application) localizedCommandTitle(cmd command) string {
	canonical := commandTitle(cmd)
	group, _, _ := strings.Cut(canonical, ": ")
	return a.tr(group) + ": " + localization.Command(a.menuLocale(), cmd.id, cmd.label)
}
func (a *application) commandView(c *ui.Context) {
	// Filtering/sorting must not mutate the shared registry across frames.
	entries := slices.Clone(a.commands())
	entries = slices.DeleteFunc(entries, func(cmd command) bool { return cmd.id == "go.commands" })
	slices.SortStableFunc(entries, func(x, y command) int { return strings.Compare(a.localizedCommandTitle(x), a.localizedCommandTitle(y)) })
	titles := make([]string, len(entries))
	searchTitles := make([]string, len(entries))
	for i, cmd := range entries {
		titles[i] = a.localizedCommandTitle(cmd)
		searchTitles[i] = titles[i] + " " + commandTitle(cmd) + " " + cmd.id
	}
	query := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(a.quickQuery), ">"))
	results := workspace.Fuzzy(searchTitles, query, len(entries))
	if query == "" {
		first := []workspace.Match{}
		for _, id := range a.commandUsed {
			if i := slices.IndexFunc(entries, func(cmd command) bool { return cmd.id == id }); i >= 0 {
				first = append(first, workspace.Match{Index: i})
			}
		}
		for _, r := range results {
			if !slices.ContainsFunc(first, func(v workspace.Match) bool { return v.Index == r.Index }) {
				first = append(first, r)
			}
		}
		results = first
	}
	choose := func(i int) {
		if i < 0 || i >= len(results) {
			return
		}
		cmd := entries[results[i].Index]
		if cmd.available != nil && !cmd.available() {
			return
		}
		a.commandUsed = slices.DeleteFunc(a.commandUsed, func(id string) bool { return id == cmd.id })
		a.commandUsed = slices.Insert(a.commandUsed, 0, cmd.id)
		a.commandUsed = a.commandUsed[:min(8, len(a.commandUsed))]
		a.quickOpen = false
		a.post(func() { a.runCommand(cmd.id) })
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(0.9))
		if a.escapeOverlay(back) {
			a.closeQuick()
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Background(panel).Border(1, a.pal.Border).Radius(10).Padding(12).Gap(8).Role(ui.RoleDialog).Label(a.tr("Command Palette")).Children(func() {
				input := a.textInput(c, &a.quickQuery).Label(a.tr("Command Palette")).Placeholder(a.tr("> Run a command by name")).AutoFocus()
				if input.Changed() {
					a.quickSelection = 0
				}
				if a.defaultShortcut(input, "picker.next", 0, ui.KeyDown) {
					a.quickSelection = min(a.quickSelection+1, len(results)-1)
				}
				if a.defaultShortcut(input, "picker.previous", 0, ui.KeyUp) {
					a.quickSelection = max(a.quickSelection-1, 0)
				}
				if input.Submitted() {
					choose(a.quickSelection)
				}
				ui.Scroll(c).MaxHeight(420).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for i, r := range results {
							cmd := entries[r.Index]
							title := titles[r.Index]
							row := ui.ButtonBase(c.Key(cmd.id)).Label(title).FillWidth().MinHeight(30).Padding(5, 8).Gap(10).Disabled(cmd.available != nil && !cmd.available())
							if i == a.quickSelection {
								row.Background(a.pal.Active)
							}
							if row.Clicked() {
								choose(i)
							}
							row.Children(func() {
								ui.Text(c, title).SingleLine().Grow(1)
								ui.Text(c, strings.Join(accelCaps(a.shortcutLabel(cmd), runtime.GOOS == "darwin"), " ")).FontSize(11).TextColor(muted)
							})
						}
						if len(results) == 0 {
							ui.Text(c, a.tr("No matching commands")).Padding(10).TextColor(muted)
						}
					})
				})
				ui.Text(c, a.tr("↑ ↓ select · Enter run · Esc close")).FontSize(11).TextColor(muted)
			})
		})
	})
}
