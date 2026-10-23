// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package sourcecontrol

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSourceIndexRealSymlinkStageUndoAndRetargetProtection(t *testing.T) {
	m, r := fixture(t, true)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("external sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	link := r.Abs("link [1]")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("real symlink creation unavailable: %v", err)
	}
	before, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Scope: r.Root, Paths: []string{link}}
	p, err := m.Preview(r, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing target", link); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Apply(r, p); err == nil {
		t.Fatal("retargeted link accepted stale preview")
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("stale apply changed index", err)
	}
	apply(t, m, r, req)
	if data, exists, err := r.ReadBlob("", link, 1<<16); err != nil || !exists || string(data) != "missing target" {
		t.Fatal("link text not staged", string(data), err)
	}
	if _, err := m.Undo(r); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("undo changed index", err)
	}
	apply(t, m, r, req)
	apply(t, m, r, Request{Scope: r.Root, Paths: []string{link}, Unstage: true})
	if _, exists, err := r.ReadBlob("", link, 1<<16); err != nil || exists {
		t.Fatal("unstage retained new link", err)
	}
	if got, err := os.Readlink(link); err != nil || got != "missing target" {
		t.Fatal("index operation changed working link", got, err)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "external sentinel" {
		t.Fatal("external target changed", err)
	}
}
