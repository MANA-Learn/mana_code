// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectSeedCopiesOnlySourceAndPreservesOriginal(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	for _, dir := range []string{"cmd/tool", "internal/pkg", ".mana"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for path, text := range map[string]string{"cmd/tool/main.go": "// copyright retained\r\npackage main\r\n", "internal/pkg/a.go": "package pkg\n", "cmd/tool/local.json": "private", ".mana/state.json": "private"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	first, err := seedProject(root, dest)
	if err != nil || len(first) != 2 {
		t.Fatalf("seed: %v %v", first, err)
	}
	second, err := seedProject(root, "")
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("original changed: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "project/cmd/tool/main.go"))
	if err != nil || string(b) != "// copyright retained\r\npackage main\r\n" {
		t.Fatalf("source bytes changed: %q %v", b, err)
	}
	for _, path := range []string{"project/cmd/tool/local.json", "project/.mana/state.json"} {
		if _, err := os.Stat(filepath.Join(dest, path)); !os.IsNotExist(err) {
			t.Fatalf("copied private file: %s", path)
		}
	}
}

func TestProjectSeedRejectsOversizeAndEmpty(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"cmd", "internal"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := seedProject(root, ""); err == nil {
		t.Fatal("accepted empty project")
	}
	if err := os.WriteFile(filepath.Join(root, "cmd/huge.go"), []byte(strings.Repeat("x", (1<<20)+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := seedProject(root, ""); err == nil {
		t.Fatal("accepted oversized source")
	}
}
