// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateSavePreservesSyntacticallyValidButUnreadableState(t *testing.T) {
	for _, bad := range []string{`[]`, `"recover me"`, `{"recent":42}`, `{"manaNativeFrames":"keep"}`} {
		t.Run(bad, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "state.json")
			if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
				t.Fatal(err)
			}
			s := New(filepath.Join(dir, "settings.json"), Default().Prefs)
			if err := s.ReadState(); err == nil {
				t.Fatal("fixture is readable")
			}
			if err := s.PersistState(); err == nil {
				t.Fatal("unreadable state silently replaced")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != bad {
				t.Fatal("original state lost", string(data), err)
			}
		})
	}
}

func TestPreferencesSaveRequiresRepairOfUnreadableOriginal(t *testing.T) {
	for _, bad := range []string{`{"fontSize":`, `[]`, `{"fontSize":"keep this"}`} {
		t.Run(bad, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "settings.json")
			if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
				t.Fatal(err)
			}
			s := New(path, Default().Prefs)
			prefs := s.Prefs
			prefs.FontSize = 21
			if err := s.PersistPrefs(prefs); err == nil {
				t.Fatal("unreadable preferences silently replaced")
			}
			if s.FontSize != Default().FontSize {
				t.Fatal("rejected preferences applied")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != bad {
				t.Fatal("original preferences lost", string(data), err)
			}
			if err := os.WriteFile(path, []byte(`{"fontSize":15}`), 0600); err != nil {
				t.Fatal(err)
			}
			if err := s.PersistPrefs(prefs); err != nil || s.FontSize != 21 {
				t.Fatal("save after explicit repair", err)
			}
		})
	}
}
