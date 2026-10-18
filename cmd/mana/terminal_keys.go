// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi platform.go shellSkip at 119343b4458453c0a52f9bce8238fc5903cd9eff.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/keymap"
	"runtime"
)

var shellSkips = map[string]bool{
	"go.quickOpen": true, "go.commands": true, "go.nextTab": true, "go.prevTab": true,
	"view.terminal": true, "view.newTerminal": true, "view.sidebar": true,
	"view.zoomIn": true, "view.zoomOut": true, "view.zoomReset": true,
}

func (a *application) terminalFocused(c *ui.Context) bool {
	focused := false
	a.eachTerminal(func(s *sessionView) {
		if s.data != nil && s.data.Dir == a.fileRoot() && s.terminalHandle.Focused(c) {
			focused = true
		}
	})
	return focused
}

func terminalCommandKey(cmd command, st keymap.Stroke) bool {
	return terminalCommandKeyForOS(runtime.GOOS, cmd, st)
}

func terminalCommandKeyForOS(hostOS string, cmd command, st keymap.Stroke) bool {
	if hostOS == "darwin" && st.Mods&ui.Super == 0 && cmd.id != "go.nextTab" && cmd.id != "go.prevTab" && cmd.id != "view.newTerminal" && cmd.id != "view.terminal" {
		return false
	}
	ctrlShift := st.Mods&(ui.Ctrl|ui.Shift) == ui.Ctrl|ui.Shift && st.Key != ui.KeyC && st.Key != ui.KeyV
	fkey := st.Key >= ui.KeyF1 && st.Key <= ui.KeyF12
	return shellSkips[cmd.id] || ctrlShift || fkey || hostOS == "darwin" && st.Mods&ui.Super != 0
}

func (a *application) shellSkip(st keymap.Stroke) (string, bool) {
	if st.Mods == 0 && (st.Key < ui.KeyF1 || st.Key > ui.KeyF12) {
		return "", false
	}
	k := a.ensureKeys()
	if k.defaults == nil {
		for _, cmd := range a.commands() {
			if stroke, ok := keymap.ParseAccel(cmd.accel); ok {
				k.defaults = append(k.defaults, commandShortcut{cmd, stroke})
			}
		}
	}
	for _, binding := range k.defaults {
		if binding.stroke != st {
			continue
		}
		cmd := binding.command
		if terminalCommandKey(cmd, st) && !a.defaultKeyDisabled(cmd.id, st.Mods, st.Key) && (cmd.available == nil || cmd.available()) {
			return cmd.id, true
		}
	}
	return "", false
}
