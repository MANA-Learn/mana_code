// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestQuitStatePreservesUserPreferencesBytes(t *testing.T) {
	for _, scenario := range []string{"invalid at startup", "external edit after load"} {
		t.Run(scenario, func(t *testing.T) {
			store, err := workspace.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(store.Root, "settings.json")
			initial := []byte(`{"fontSize":15,"autoSave":false}`)
			if scenario == "invalid at startup" {
				initial = []byte(`{"fontSize":`)
			}
			if err = os.WriteFile(path, initial, 0600); err != nil {
				t.Fatal(err)
			}
			statePath := filepath.Join(store.Root, "state.json")
			if err = os.WriteFile(statePath, []byte(`{"recent":[]}`), 0600); err != nil {
				t.Fatal(err)
			}
			a := &application{store: store}
			a.ensureSettings()
			want := initial
			if scenario == "external edit after load" {
				want = []byte("{\n  \"fontSize\": 21, \"autoSave\": false, \"futureOption\": true\n}\n")
				if err = os.WriteFile(path, want, 0600); err != nil {
					t.Fatal(err)
				}
			}
			root := t.TempDir()
			a.settings.ProjectOrder = []string{root}
			g := &windowGroup{seed: a}
			if err = g.flushQuitState(); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != string(want) {
				t.Fatal("quit replaced user preferences", string(data), err)
			}
			var state settings.State
			data, err = os.ReadFile(statePath)
			if err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal(data, &state); err != nil || len(state.ProjectOrder) != 1 || state.ProjectOrder[0] != root {
				t.Fatal("quit did not persist current project state", err)
			}
		})
	}
}

func TestQuitStateRefusesMalformedStateWithoutTouchingPreferences(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	prefs := []byte(`{"fontSize":`)
	badState := []byte(`{"manaNativeFrames":`)
	if err := os.WriteFile(path, prefs, 0600); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(dir, "state.json")
	if err := os.WriteFile(statePath, badState, 0600); err != nil {
		t.Fatal(err)
	}
	a := &application{settings: settings.New(path, settings.Default().Prefs)}
	g := &windowGroup{seed: a}
	if err := g.flushQuitState(); err == nil {
		t.Fatal("quit accepted malformed state")
	}
	for path, want := range map[string][]byte{path: prefs, statePath: badState} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(want) {
			t.Fatal("quit replaced existing user data", path, err)
		}
	}
}

func TestBlameSettingPersistsImmediatelyAndRejectsWriteFailure(t *testing.T) {
	a, _, _, _, _ := keyEditor(t)
	before := a.settings.Blame
	a.toggleBlame()
	loaded := settings.Load(a.settings.Path())
	if a.settings.Blame == before || loaded.Blame == before {
		t.Fatal("blame toggle is not durable before immediate quit")
	}
	// An explicit preference save must report failure before changing live UI.
	path := a.settings.Path()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	before = a.settings.Blame
	t.Cleanup(a.settings.Flush)
	a.toggleBlame()
	if a.settings.Blame != before {
		t.Fatal("failed blame preference save changed live setting")
	}
}
