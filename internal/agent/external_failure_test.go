// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSavingProfilesPreservesExistingRecoveryTemporaryFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "agents.json.tmp")
	want := "user-retained recovery data\n"
	if err := os.WriteFile(path, []byte(want), 0600); err != nil {
		t.Fatal(err)
	}
	c := Defaults()
	c.Profiles[0].Command = "claude --version"
	if err := c.Save(root); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatal("existing recovery file overwritten or removed", string(data), err)
	}
	loaded, err := Load(root)
	if err != nil || loaded.Profiles[0].Command != c.Profiles[0].Command {
		t.Fatal("new configuration not persisted", loaded, err)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, ".agents-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatal("private temporary files retained", leftovers, err)
	}
}

func TestPreviouslyLoadedProfilesDoNotOverwriteNewlyCorruptFile(t *testing.T) {
	root := t.TempDir()
	initial := Defaults()
	if err := initial.Save(root); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "agents.json")
	bad := `{"Profiles":[`
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	next := loaded.Clone()
	if err := next.Bind("session", "project", "custom"); err != nil {
		t.Fatal(err)
	}
	if err := next.Save(root); err == nil {
		t.Fatal("previously loaded config overwrote newly corrupt file")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != bad {
		t.Fatal("external content changed", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("blocked save created temporary content", err)
	}
}
