// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff: commands.go shortcuts/
// showTabKey, platform.go tabMod and projects.go showProject. Adapted to MANA
// mixed columns, persistent owner identities and guarded terminal callbacks.
package main

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/keymap"
)

func tabModifiers(hostOS string) ui.Modifiers {
	if hostOS == "darwin" {
		return ui.Super
	}
	return ui.Alt
}

// Nine selects the last member, including when there are more than nine.
// Explicit bindings (also removals and chord prefixes) take the stroke away
// from these defaults, as they do in the pinned upstream implementation.
func (a *application) indexedShortcut(mods ui.Modifiers, key ui.Key) (index int, project, ok bool) {
	if key < ui.Key1 || key > ui.Key9 || a.quickOpen || a.chording() || a.windowUnavailable() {
		return
	}
	if a.nativeFrame != nil && a.nativeFrame.active != a {
		return
	}
	if a.ensureKeys().mapping.Binds(keymap.Stroke{Mods: mods, Key: key}) {
		return
	}
	base := tabModifiers(runtime.GOOS)
	switch mods {
	case base:
	case base | ui.Ctrl:
		if a.nativeFrame == nil || a.settings == nil || !a.settings.ProjectTabs {
			return
		}
		project = true
	default:
		return
	}
	index = int(key - ui.Key1)
	if key == ui.Key9 {
		index = -1
	}
	return index, project, true
}

func (a *application) runIndexedShortcut(mods ui.Modifiers, key ui.Key) {
	i, project, ok := a.indexedShortcut(mods, key)
	if !ok {
		return
	}
	if project {
		f := a.nativeFrame
		if i < 0 {
			i = len(f.tabs) - 1
		}
		if i >= 0 && i < len(f.tabs) {
			f.activate(f.tabs[i])
		}
		return
	}
	f := a.fileSpace()
	if f == nil || f.closed {
		return
	}
	col := f.currentColumn()
	if col == nil {
		return
	}
	tabs := col.orderedTabs()
	if i < 0 {
		i = len(tabs) - 1
	}
	if i >= 0 && i < len(tabs) {
		a.closePreferences()
		a.showFiles, a.tabTerminal = true, false
		a.activateMixedTab(f, col, tabs[i])
		a.scheduleFileLayout(f)
	}
}

func (a *application) indexedShortcuts(c *ui.Context) {
	base := tabModifiers(runtime.GOOS)
	for key := ui.Key1; key <= ui.Key9; key++ {
		for _, mods := range [...]ui.Modifiers{base, base | ui.Ctrl} {
			if _, _, ok := a.indexedShortcut(mods, key); ok && c.Shortcut(mods, key) {
				a.post(func() { a.runIndexedShortcut(mods, key) })
			}
		}
	}
}
