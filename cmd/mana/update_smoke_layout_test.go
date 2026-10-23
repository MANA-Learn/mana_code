//go:build mana_update_smoke

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"path/filepath"
	"testing"
)

func TestUpdateSmokeOwnedLayout(t *testing.T) {
	base := t.TempDir()
	report, state := filepath.Join(base, "report.json"), filepath.Join(base, "state")
	for _, tc := range []struct {
		name, exe, state string
		mac, want        bool
	}{
		{"windows isolated", "install/MANA.exe", state, false, true},
		{"bundle isolated", "install/MANA Code.app/Contents/MacOS/mana", state, true, true},
		{"mac flat refused", "install/mana", state, true, false},
		{"external install", "outside/MANA Code.app/Contents/MacOS/mana", state, true, false},
		{"invalid bundle", "install/MANA/Contents/MacOS/mana", state, true, false},
		{"wrong resource directory", "install/MANA Code.app/Resources/MacOS/mana", state, true, false},
		{"external state", "install/MANA Code.app/Contents/MacOS/mana", filepath.Join(base, "outside", "state"), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := updateSmokeOwnedLayout(filepath.Join(base, filepath.FromSlash(tc.exe)), report, tc.state, tc.mac); got != tc.want {
				t.Fatalf("owned layout = %v, want %v", got, tc.want)
			}
		})
	}
}
