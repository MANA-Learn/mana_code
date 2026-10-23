// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package sourcecontrol

import (
	"bytes"
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

// Junctions are irregular directory reparse points, distinct from symlinks.
func TestSourceIndexWindowsJunctionRemainsRefusedWithoutTargetChanges(t *testing.T) {
	m, r := fixture(t, true)
	outside := t.TempDir()
	sentinel := filepath.Join(outside, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	link := r.Abs("link [1]")
	testfs.Junction(t, link, outside)
	req := Request{Scope: r.Root, Paths: []string{link}}
	before, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Preview(r, req); err == nil {
		t.Fatal("irregular directory junction accepted")
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("index not restored", err)
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "untouched" {
		t.Fatal("target changed", err)
	}
}
