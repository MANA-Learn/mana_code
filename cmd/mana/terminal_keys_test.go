// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi platform_test.go shell-skip cases with MANA's macOS UI accelerators.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/keymap"
	"testing"
)

func TestTerminalControlToggleAndShellEditingPolicyAcrossHosts(t *testing.T) {
	for _, host := range []string{"windows", "darwin", "linux"} {
		for _, test := range []struct {
			id   string
			mods ui.Modifiers
			key  ui.Key
			want bool
		}{
			{"view.terminal", ui.Ctrl, ui.KeyBackquote, true},
			{"view.newTerminal", ui.Ctrl | ui.Shift, ui.KeyBackquote, true},
			{"go.nextTab", ui.Ctrl, ui.KeyTab, true},
			{"file.close", ui.Ctrl, ui.KeyW, false},
			{"edit.find", ui.Ctrl, ui.KeyF, false},
			{"edit.copy", ui.Ctrl | ui.Shift, ui.KeyC, false},
			{"edit.paste", ui.Ctrl | ui.Shift, ui.KeyV, false},
		} {
			if got := terminalCommandKeyForOS(host, command{id: test.id}, keymap.Stroke{Mods: test.mods, Key: test.key}); got != test.want {
				t.Fatalf("%s %s: %v, want %v", host, test.id, got, test.want)
			}
		}
	}
	if !terminalCommandKeyForOS("darwin", command{id: "file.close"}, keymap.Stroke{Mods: ui.Super, Key: ui.KeyW}) {
		t.Fatal("macOS Command W did not stay an application command")
	}
}
