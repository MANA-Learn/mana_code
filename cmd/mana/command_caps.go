// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/commandpalette.go accelCaps.
package main

import (
	"runtime"
	"strings"
)

func superName() string {
	if runtime.GOOS == "windows" {
		return "Win"
	}
	return "Super"
}

// accelCaps returns the keys of an accelerator as the caps of a keyboard:
// as macOS shows them with mac, as ⇧⌘P, and otherwise by name.
func accelCaps(accel string, mac bool) []string {
	if accel == "" {
		return nil
	}
	var ctrl, alt, shift, cmd bool
	key := ""
	// The key may be "+" itself, after the modifiers.
	parts := strings.Split(accel, "+")
	if strings.HasSuffix(accel, "++") {
		parts = append(parts[:len(parts)-2], "+")
	}
	for _, p := range parts {
		switch p {
		case "CmdOrCtrl", "CommandOrControl":
			if mac {
				cmd = true
			} else {
				ctrl = true
			}
		case "Cmd", "Command", "Super", "Meta":
			cmd = true
		case "Ctrl", "Control":
			ctrl = true
		case "Alt", "Option":
			alt = true
		case "Shift":
			shift = true
		default:
			key = p
		}
	}
	names := map[string][2]string{
		"Left": {"←", "Left"}, "Right": {"→", "Right"}, "Up": {"↑", "Up"}, "Down": {"↓", "Down"},
		"Tab": {"⇥", "Tab"}, "Enter": {"⏎", "Enter"}, "Return": {"⏎", "Enter"},
		"Escape": {"esc", "Esc"}, "Backspace": {"⌫", "Backspace"}, "Delete": {"⌦", "Delete"},
	}
	var caps []string
	if mac {
		for _, m := range []struct {
			on  bool
			sym string
		}{{ctrl, "⌃"}, {alt, "⌥"}, {shift, "⇧"}, {cmd, "⌘"}} {
			if m.on {
				caps = append(caps, m.sym)
			}
		}
	} else {
		for _, m := range []struct {
			on   bool
			name string
		}{{ctrl, "Ctrl"}, {alt, "Alt"}, {shift, "Shift"}, {cmd, superName()}} {
			if m.on {
				caps = append(caps, m.name)
			}
		}
	}
	if n, ok := names[key]; ok {
		if mac {
			key = n[0]
		} else {
			key = n[1]
		}
	}
	return append(caps, key)
}
