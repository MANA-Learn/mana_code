// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/settings"
	"mana/internal/testfs"
)

func TestSettingsJSONSeedRejectsPhysicalMetadataAlias(t *testing.T) {
	root := t.TempDir()
	metadata := filepath.Join(root, ".git")
	if err := os.Mkdir(metadata, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(metadata, "sentinel")
	if err := os.WriteFile(sentinel, []byte("keep index and source"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "preferences")
	testfs.Junction(t, alias, metadata)
	if err := seedSettingsJSON(filepath.Join(alias, "settings.json"), settings.Default().Prefs); err == nil {
		t.Fatal("settings creation accepted a Git metadata alias")
	}
	if _, err := os.Lstat(filepath.Join(metadata, "settings.json")); !os.IsNotExist(err) {
		t.Fatal("created settings inside Git metadata", err)
	}
	data, err := os.ReadFile(sentinel)
	if err != nil || string(data) != "keep index and source" {
		t.Fatal("metadata sentinel changed", err)
	}
}
