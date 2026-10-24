// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Fixed Mayoi main.go setMenu/run and projects.go active-owner routing,
// adapted to MANA's shared-state group and delayed UI delivery.
package main

import (
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/keymap"
)

type nativeMenuSnapshot struct {
	owner                                                                   *application
	root, theme, appearance, locale, language                               string
	keys                                                                    *keymap.Map
	focus                                                                   keyPlace
	notes                                                                   int
	vimControl                                                              bool
	sessions                                                                bool
	autoSave, sidebarRight, wordWrap, vim, projectTabs, projectIcons, blame bool
	recent                                                                  []string
	menu                                                                    *mygo.Menu
}

func (a *application) nativeMenuSnapshot() nativeMenuSnapshot {
	a.ensureSettings()
	p, k := a.settings.Prefs, a.ensureKeys()
	vimControl := false
	if k.focus == placeEditor {
		if _, d := a.activeDocument(); d != nil {
			vimControl = d.VimOwnsControlKeys()
		}
	}
	return nativeMenuSnapshot{owner: a, root: a.fileRoot(), theme: p.Theme, appearance: p.Appearance, locale: a.menuLocale(), language: p.Language,
		keys: k.mapping, focus: k.focus, notes: a.nativeReviewCount(), vimControl: vimControl, sessions: a.sessionsVisible(), autoSave: p.AutoSave,
		sidebarRight: p.SidebarRight, wordWrap: p.WordWrap, vim: p.Vim, projectTabs: p.ProjectTabs,
		projectIcons: p.ProjectIcons, blame: p.Blame, recent: a.settings.Recent}
}

func sameNativeMenu(old *nativeMenuSnapshot, next nativeMenuSnapshot) bool {
	if old == nil {
		return false
	}
	a, b := *old, next
	a.recent, b.recent, a.menu, b.menu = nil, nil, nil, nil
	// Slices are compared separately; the remaining fields form a cheap key.
	return a.owner == b.owner && a.root == b.root && a.theme == b.theme && a.appearance == b.appearance && a.locale == b.locale && a.language == b.language &&
		a.sessions == b.sessions && a.keys == b.keys && a.focus == b.focus && a.vimControl == b.vimControl && a.notes == b.notes && a.autoSave == b.autoSave &&
		a.sidebarRight == b.sidebarRight && a.wordWrap == b.wordWrap && a.vim == b.vim &&
		a.projectTabs == b.projectTabs && a.projectIcons == b.projectIcons && a.blame == b.blame &&
		slices.Equal(old.recent, next.recent)
}

func (f *nativeFrame) syncNativeMenu(a *application) {
	if f.win == nil || f.g == nil || f.active != a || a.windowUnavailable() {
		return
	}
	if runtime.GOOS == "darwin" && f.g.front() != a {
		return
	}
	snapshot := a.nativeMenuSnapshot()
	previous := f.menu
	if runtime.GOOS == "darwin" {
		previous = f.g.menu
	}
	if sameNativeMenu(previous, snapshot) {
		return
	}
	snapshot.recent = slices.Clone(snapshot.recent)
	snapshot.menu = a.nativeMenu(true, f.g.runNativeMenu)
	f.menu = &snapshot
	if runtime.GOOS == "darwin" {
		f.g.menu = &snapshot
		mygo.App.SetMenu(snapshot.menu)
		var recent []*mygo.MenuItem
		for _, path := range snapshot.recent {
			recent = append(recent, &mygo.MenuItem{Label: path, Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				if front := f.g.front(); front != nil {
					front.showLaunchWindow()
					f.g.runNativeMenu(nativeRecentCommand+path, nil)
				}
			}})
		}
		var dock *mygo.Menu
		if len(recent) > 0 {
			dock = mygo.NewMenu(recent)
		}
		mygo.App.Dock.SetMenu(dock)
	} else {
		f.win.SetMenu(snapshot.menu)
	}
}

func (g *windowGroup) nativeMenuOwner(win *mygo.Window) *application {
	if win == nil {
		return g.front()
	}
	for _, frame := range g.frames {
		if frame.win == win && !frame.closing && !frame.merged {
			if a := frame.active; a != nil && !a.windowUnavailable() && a.windows == g && slices.Contains(g.apps, a) {
				return a
			}
			return nil
		}
	}
	return nil
}

func (g *windowGroup) runNativeMenu(id string, win *mygo.Window) {
	a := g.nativeMenuOwner(win)
	if a == nil {
		return
	}
	frame, root := a.nativeFrame, a.fileRoot()
	a.post(func() {
		if a.windowUnavailable() || a.windows != g || !slices.Contains(g.apps, a) {
			return
		}
		// A queued menu click must not migrate to another project after reparenting,
		// tab selection, closing, or a workspace replacement.
		if a.nativeFrame != frame || frame != nil && frame.active != a || a.fileRoot() != root {
			return
		}
		if win != nil && g.nativeMenuOwner(win) != a {
			return
		}
		if path, ok := strings.CutPrefix(id, nativeRecentCommand); ok {
			a.openFolderPath(path)
		} else {
			a.runCommand(id)
		}
	})
}
