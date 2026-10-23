// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSCMPeriodicStatusKeepsProjectionAndRefreshesChangesAndHistory(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	a, f, _, pump := commitHarness(t, root)
	g := f.sourceControl()
	index, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	refresh := func() {
		t.Helper()
		g.stale = true
		a.followSCM(f)
		pump(func() bool { return !g.running && g.status != nil })
	}
	refresh() // Let the initial metadata observer settle before taking identity.
	before := g.visibleRows()
	if len(before) == 0 {
		t.Fatal("missing fixture rows")
	}
	generation := g.repoGeneration
	beforeStatus := g.status
	refresh()
	if generation != g.repoGeneration {
		t.Fatal("fixture repository identity changed during periodic read")
	}
	after := g.visibleRows()
	if len(after) == 0 || &before[0] != &after[0] {
		t.Error("unchanged periodic status rebuilt visible source-control rows")
	}
	if g.status != beforeStatus {
		t.Error("unchanged status discarded the identity used by UI caches")
	}
	newPath := filepath.Join(root, "new-untracked.txt")
	if err := os.WriteFile(newPath, []byte("untracked\n"), 0600); err != nil {
		t.Fatal(err)
	}
	refresh()
	if !slices.ContainsFunc(g.visibleRows(), func(row scmRow) bool { return row.entry.Path == newPath }) {
		t.Fatal("changed status was hidden by the cache")
	}
	before = g.visibleRows()
	head := g.status.Head
	g.limit = 1
	refresh()
	if g.status.Head != head || len(g.history) != 1 || !slices.ContainsFunc(g.visibleRows(), func(row scmRow) bool { return row.more }) || &before[0] == &g.visibleRows()[0] {
		t.Fatal("same-HEAD history-page change reused stale rows")
	}
	current, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil || !bytes.Equal(index, current) {
		t.Fatal("read-only status projection changed index", err)
	}
}
