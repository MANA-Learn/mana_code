// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi scm.go group collapse and Space stage/unstage scenarios.
package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/workspace"
)

func TestSCMGroupCollapseKeepsEditorAndRefreshState(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Changes: code.txt"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool {
		return a.activeDiffTab() != nil && a.activeDiffTab().state.review != nil && a.activeDiffTab().state.review.reviewModel != nil
	})
	tab := a.activeDiffTab()
	if err := tt.Click("Toggle SCM Changes"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.scm.collapsed[groupChanges] })
	_, changes := tt.Find("Changes: code.txt")
	_, staged := tt.Find("Staged Changes: code.txt")
	if changes || !staged || a.activeDiffTab() != tab {
		t.Fatal("collapse affected another group or closed the editor")
	}
	f.scm.stale = true
	a.followSCM(f)
	pump(func() bool {
		if f.scm.running || tab.state.reviewRunning || tab.state.review == nil {
			return false
		}
		for _, input := range tab.state.review.reviewInputs {
			if input.Layer == "Unstaged" && input.New == "disk\n" {
				return true
			}
		}
		return false
	})
	_, changes = tt.Find("Changes: code.txt")
	if changes || !f.scm.collapsed[groupChanges] {
		t.Fatal("refresh expanded a collapsed group")
	}
	if path := os.Getenv("MANA_SCM_COLLAPSE_SHOT"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	if err := tt.Click("Toggle SCM Changes"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !f.scm.collapsed[groupChanges] })
	if _, found := tt.Find("Changes: code.txt"); !found {
		t.Fatal("expand did not restore entries")
	}
	// Folding a preceding group must not turn a commit choice into a file.
	if err := tt.Click("Toggle SCM Staged Changes"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.scm.collapsed[groupStaged] })
	commit := f.scm.history[0]
	if err := tt.Click("Commit " + commit.Short() + ": " + commit.Subject); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.activeDiffTab() == nil || a.activeDiffTab().state.choice.commit == nil || a.activeDiffTab().state.choice.commit.Hash != commit.Hash {
		t.Fatal("collapsed list row mapping opened the wrong comparison")
	}
	f.scm.list.Handle.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	rows := f.scm.visibleRows()
	if f.scm.selected < 0 || f.scm.selected >= len(rows) || rows[f.scm.selected].header || rows[f.scm.selected].group != groupChanges {
		t.Fatal("Home did not skip collapsed/header rows")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	rows = f.scm.visibleRows()
	if f.scm.selected < 0 || f.scm.selected >= len(rows) || rows[f.scm.selected].commit == nil {
		t.Fatal("End did not reach the visible commit")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.currentColumn().transient.diff != nil || a.activeDiffTab() == nil || a.activeDiffTab().state.choice.commit == nil {
		t.Fatal("Enter did not retain the keyboard-selected commit")
	}
}

func BenchmarkSCMVisibleRowsCached100K(b *testing.B) {
	g := &scmState{rows: make([]scmRow, 100000)}
	for i := range g.rows {
		g.rows[i] = scmRow{key: fmt.Sprint(i), group: groupChanges}
	}
	g.visibleRows()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		g.visibleRows()
	}
}

func TestSCMListSpaceStagesSelectedLayerAndKeepsRecoveryGuard(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	initial, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	space := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		f.scm.list.Handle.Focus()
		tt.Frame()
		if !tt.Focused("SCM entries") {
			t.Fatal("SCM list did not get keyboard")
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		pump(func() bool { return !a.busy && !f.scm.running })
	}
	space("Changes: code.txt")
	if staged, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(staged) != "disk\n" {
		t.Fatal("Space did not stage selected working file", string(staged), err, a.status)
	}
	if !a.sourceIndexManager().HasUndo(repo) {
		t.Fatal("Space stage skipped recovery")
	}
	space("Staged Changes: code.txt")
	if staged, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(staged) != "base\n" {
		t.Fatal("Space did not unstage selected layer", string(staged), err, a.status)
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil && a.activeDiffTab() == nil })
	f.active.SetText("private unsaved\n")
	before, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	space("Changes: code.txt")
	after, _ := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if !bytes.Equal(before, after) || !f.active.Dirty() || f.active.Text() != "private unsaved\n" || bytes.Equal(initial, before) {
		t.Fatal("Space bypassed dirty-buffer protection or fixture did not exercise writes")
	}
}
