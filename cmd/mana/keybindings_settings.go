// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// JSONC loading/watch/open flow follows Mayoi keymap.go at the pinned
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA provides an in-app settings
// editor, keeps valid live bindings on failure and checks external changes.
package main

import (
	"bytes"
	"fmt"
	"mana/internal/mayoi/keymap"
	"os"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *application) acceptKeybindings(km *keymap.Map, err error) bool {
	if err == nil && km != nil && len(km.Errors) > 0 {
		err = fmt.Errorf("%s", strings.Join(km.Errors, "; "))
	}
	if err != nil {
		a.keys.error = err.Error()
		a.reportError("Keybindings: " + err.Error())
		return false
	}
	if km == nil {
		km = &keymap.Map{}
	}
	a.keys.mapping, a.keys.error = km, ""
	a.resetKeys()
	return true
}

func (a *application) loadKeybindings() {
	a.ensureSettings()
	path := keymap.Path(a.settings.Path())
	if path == "" {
		return
	}
	a.acceptKeybindings(keymap.Load(path))
}

func (a *application) startKeybindingsWatch() {
	k := a.ensureKeys()
	if k.stop != nil {
		k.stop()
	}
	stop, e := keymap.Watch(keymap.Path(a.settings.Path()), func(km *keymap.Map, err error) {
		a.post(func() { a.acceptKeybindings(km, err) })
	})
	if e != nil {
		a.reportError("Keybindings watch: " + e.Error())
		return
	}
	k.stop = stop
}

func (a *application) openKeybindings() {
	a.ensureKeys()
	a.settingsOpen = false
	a.keys.open = true
	a.resetKeys()
	a.reloadKeybindingsDraft()
}

func (a *application) closePreferences() {
	a.settingsOpen = false
	if a.keys != nil {
		a.keys.open = false
	}
}

func (a *application) reloadKeybindingsDraft() {
	k := a.ensureKeys()
	path := keymap.Path(a.settings.Path())
	if path == "" {
		k.error = "No settings directory is available"
		return
	}
	data, e := os.ReadFile(path)
	k.existed = e == nil
	if os.IsNotExist(e) {
		data, e = nil, nil
	}
	if e != nil {
		k.error = e.Error()
		return
	}
	k.base = bytes.Clone(data)
	k.draft = string(data)
	if !k.existed {
		k.draft = strings.ReplaceAll(keymap.Template, "Mayoi", "MANA Code")
	}
	k.error = ""
}

func (a *application) saveKeybindings() {
	k := a.ensureKeys()
	data := []byte(k.draft)
	km, e := keymap.Parse(data)
	if e != nil || len(km.Errors) > 0 {
		if e == nil {
			e = fmt.Errorf("%s", strings.Join(km.Errors, "; "))
		}
		k.error = e.Error()
		return
	}
	path, base, existed := keymap.Path(a.settings.Path()), bytes.Clone(k.base), k.existed
	a.job("Saving keybindings…", func() (func(), error) {
		current, err := os.ReadFile(path)
		exists := err == nil
		if os.IsNotExist(err) {
			err = nil
		}
		if err == nil && (exists != existed || !bytes.Equal(current, base)) {
			err = fmt.Errorf("keybindings changed on disk; Reload keybindings before applying")
		}
		if err == nil {
			err = a.settings.PersistKeybindings(data)
		}
		return func() {
			if err != nil {
				k.error = err.Error()
				return
			}
			k.base, k.existed = data, true
			a.acceptKeybindings(km, nil)
			a.status = "Keybindings saved"
		}, nil
	})
}

func (a *application) keybindingsView(c *ui.Context) {
	k := a.keys
	k.focus = placeInput // Keep custom bindings out of the editor of their own rules.
	ui.Column(c).Fill().Gap(12).Children(func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Text(c, a.tr("Keyboard Shortcuts")).FontSize(23).Bold().Grow(1)
			ui.Button(c, a.tr("Open Keyboard Shortcuts (JSON)")).Disabled(a.busy).OnClick(a.openKeybindingsJSON)
			ui.Button(c, a.tr("Apply keybindings")).Disabled(a.busy).OnClick(a.saveKeybindings)
			ui.Button(c, a.tr("Reload keybindings")).Disabled(a.busy).OnClick(a.reloadKeybindingsDraft)
			ui.Button(c, a.tr("Close keybindings")).Disabled(a.busy).OnClick(func() {
				a.cancelCommandMacro()
				k.open = false
				if _, d := a.activeDocument(); d != nil {
					d.Focus()
				}
			})
		})
		ui.Text(c, keymap.Path(a.settings.Path())).FontSize(11).TextColor(muted).Selectable()
		ui.Text(c, a.tr("JSONC · key/chord, command, args, when · Ctrl on Windows/Linux, Cmd on macOS")).TextColor(muted)
		// This field deliberately uses native text editing without the custom
		// map, so a printable-key binding cannot lock someone out of fixing it.
		ui.TextArea(c, &k.draft).Label(a.tr("Keybindings JSONC")).Font(reviewFont()).FontSize(13).Grow(1).MinHeight(180).ReadOnly(a.busy)
		if k.error != "" {
			ui.Text(c, k.error).TextColor(amber).Selectable()
		}
		ui.Text(c, a.tr(`Example: { "key": "ctrl+k s", "command": "file.save", "when": "editorTextFocus" }`)).FontSize(11).TextColor(muted)
		ui.Text(c, a.tr("Use -command to remove a default binding. External saves reload automatically; invalid files keep the last valid map.")).FontSize(11).TextColor(muted)
	})
}
