// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDemoWorkingDirectoryUsesPhysicalIdentity(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "worktrees", "demo")
	if err := os.MkdirAll(target, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if runtime.GOOS == "windows" {
		testfs.Junction(t, alias, target)
	} else if err := os.Symlink(target, alias); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{target, target}, {alias, target}, {target, alias}} {
		if err := validateDemoWorkingDirectory(pair[0], pair[1]); err != nil {
			t.Fatal("same physical directory rejected", pair, err)
		}
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{root, target}, {target, root}, {target, filepath.Join(root, "missing")}, {filepath.Join(root, "missing"), target}, {file, file}} {
		if err := validateDemoWorkingDirectory(pair[0], pair[1]); err == nil {
			t.Fatal("invalid working directory accepted", pair)
		}
	}
}
