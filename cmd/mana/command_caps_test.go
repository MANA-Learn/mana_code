// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/commandpalette_test.go TestAccelCaps.
package main

import (
	"slices"
	"testing"
)

func TestAccelCaps(t *testing.T) {
	for _, c := range []struct {
		accel string
		mac   bool
		want  []string
	}{
		{"Shift+CmdOrCtrl+P", true, []string{"⇧", "⌘", "P"}},
		{"Alt+CmdOrCtrl+Right", true, []string{"⌥", "⌘", "→"}},
		{"Ctrl+`", true, []string{"⌃", "`"}},
		{"Shift+Alt+F5", true, []string{"⌥", "⇧", "F5"}},
		{"CmdOrCtrl+=", true, []string{"⌘", "="}},
		{"Shift+CmdOrCtrl+P", false, []string{"Ctrl", "Shift", "P"}},
		{"", true, nil},
	} {
		if got := accelCaps(c.accel, c.mac); !slices.Equal(got, c.want) {
			t.Errorf("accelCaps(%q, %v) = %q, want %q", c.accel, c.mac, got, c.want)
		}
	}
}
