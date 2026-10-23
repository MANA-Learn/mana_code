// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi cmd/mayoi/windows_test.go TestSplitPaths at the fixed UPSTREAM pin.
package launch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSplitPaths(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "internal"), 0700)
	os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0600)
	got := ArgPaths([]string{"-psn_0_1", ".", "main.go", "internal/", root, "gone.go", ""}, root)
	folders, files := SplitPaths(got)
	if !slices.Equal(folders, []string{root, filepath.Join(root, "internal")}) {
		t.Errorf("folders %v", folders)
	}
	if !slices.Equal(files, []string{filepath.Join(root, "main.go")}) {
		t.Errorf("files %v", files)
	}
}
