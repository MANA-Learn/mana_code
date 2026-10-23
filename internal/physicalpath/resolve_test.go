// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package physicalpath

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveExistingObjectsAndMissingPath(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "世界 file.txt")
	if err := os.WriteFile(file, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{root, file} {
		real, err := Resolve(path)
		if err != nil {
			t.Fatal(err)
		}
		if !filepath.IsAbs(real) {
			t.Fatal("resolved path is not absolute", real)
		}
		a, ea := os.Stat(path)
		b, eb := os.Stat(real)
		if ea != nil || eb != nil || !os.SameFile(a, b) {
			t.Fatal("physical identity changed", ea, eb)
		}
	}
	if _, err := Resolve(filepath.Join(root, "missing")); !os.IsNotExist(err) {
		t.Fatal("missing path did not preserve not-exist error", err)
	}
}
