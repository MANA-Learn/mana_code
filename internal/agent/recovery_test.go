// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUnreadableProfilesRemainReadOnlyUntilReload(t *testing.T) {
	for _, text := range []string{`{"Profiles":[{"ID":"partial","Name":"Partial","Command":"do-not-run"}],`, `{"Profiles":[]}`, `{"Profiles":[{"ID":"x","Name":"X","Command":"bad\u0000command"}]}`} {
		t.Run(text, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "agents.json")
			if err := os.WriteFile(path, []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
			c, err := Load(root)
			if err == nil {
				t.Fatal("invalid profiles accepted")
			}
			if !reflect.DeepEqual(c.Profiles, Defaults().Profiles) || len(c.Sessions) != 0 || len(c.Projects) != 0 {
				t.Fatal("partial commands or bindings published", c)
			}
			copy := c.Clone()
			if err := copy.Bind("session", "project", "custom"); err != nil {
				t.Fatal(err)
			}
			if err := copy.Save(root); err == nil {
				t.Fatal("fallback overwrote corrupt profiles")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != text {
				t.Fatal("original changed", err)
			}
			if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
				t.Fatal("blocked save created a temporary file", err)
			}
			fixed := Defaults()
			fixed.Profiles[2].Command = "echo repaired"
			data, err := json.Marshal(fixed)
			if err != nil {
				t.Fatal(err)
			}
			// Simulate the user's explicit on-disk repair, not a guarded Save.
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			reloaded, err := Load(root)
			if err != nil || reloaded.Profiles[2].Command != "echo repaired" {
				t.Fatal("repair not loadable", err)
			}
			if err := reloaded.Save(root); err != nil {
				t.Fatal("valid reload retained fallback guard", err)
			}
		})
	}
}

func TestUnreadableProfilesDirectoryIsNotReplaced(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "agents.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	c, err := Load(root)
	if err == nil || c.Clone().Save(root) == nil {
		t.Fatal("unreadable path accepted for saving")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatal("unreadable directory replaced", err)
	}
}
