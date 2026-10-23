// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/mayoi/settings"
)

func TestSettingsApplyReportsUnreadableOriginalWithoutChangingPreferences(t *testing.T) {
	for _, bad := range []string{`{"fontSize":`, `{"fontSize":"keep"}`} {
		t.Run(bad, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
				t.Fatal(err)
			}
			a := &application{settings: settings.New(path, settings.Default().Prefs)}
			a.openSettings()
			a.settingsDraft.FontSize = 21
			a.saveSettings()
			if a.settings.FontSize != settings.Default().FontSize || !a.settingsOpen {
				t.Fatal("rejected settings changed active preferences or closed recovery form")
			}
			if !strings.Contains(a.status, "Settings not saved") || !strings.Contains(a.status, path) {
				t.Fatal("missing actionable error", a.status)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != bad {
				t.Fatal("original settings lost", err)
			}
		})
	}
}

func TestQuitStatePreservesUnreadableTypedLayout(t *testing.T) {
	for _, bad := range []string{`[]`, `{"recent":42}`, `{"manaNativeFrames":"keep"}`} {
		t.Run(bad, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "state.json")
			if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
				t.Fatal(err)
			}
			a := &application{settings: settings.New(filepath.Join(dir, "settings.json"), settings.Default().Prefs)}
			g := &windowGroup{seed: a}
			if err := g.flushQuitState(); err == nil {
				t.Fatal("quit replaced unreadable layout")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != bad {
				t.Fatal("original layout lost", err)
			}
		})
	}
}
