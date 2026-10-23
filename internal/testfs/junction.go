// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Package testfs supplies owned temporary filesystem fixtures for tests.
package testfs

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Junction creates a real Windows junction within the test temporary area.
// Cleanup removes the entry itself, never recursively traverses the target.
func Junction(t testing.TB, alias, target string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("Windows directory junctions")
		return
	}
	for _, path := range []string{alias, target} {
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(os.TempDir(), abs)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			t.Fatal("junction fixture must stay inside owned temporary area", path)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "cmd.exe", "/d", "/c", "mklink", "/J", alias, target).CombinedOutput()
	if err != nil {
		t.Fatalf("create owned junction: %v: %s", err, out)
	}
	t.Cleanup(func() {
		if err := os.Remove(alias); err != nil && !os.IsNotExist(err) {
			t.Error("remove junction entry", err)
		}
	})
	a, ea := os.Stat(alias)
	b, eb := os.Stat(target)
	if ea != nil || eb != nil || !os.SameFile(a, b) {
		t.Fatalf("junction target identity differs: %v / %v", ea, eb)
	}
}
