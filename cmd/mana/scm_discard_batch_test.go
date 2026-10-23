// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi scm_selection_test.go TestScmSelectionDiscard, extending
// confirmation with actual scoped recovery, binary preservation and Undo/redo.
package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSCMGroupDiscardConfirmCancelUndoAndUnselectedRow(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "new.txt")
	if err := os.WriteFile(path, []byte("untracked\x00\xff"), 0600); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	g := f.scm
	trashed := 0
	a.sourceTrash = func(path string) error { trashed++; return os.Remove(path) }
	index, e := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
		tt.Frame()
	}
	click("Changes: code.txt")
	if e := tt.ClickWith(ui.Ctrl, "Untracked: new.txt"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	expectSCMSelection(t, g, "code.txt", "new.txt")
	open := func() {
		t.Helper()
		if e := tt.RightClick("Changes: code.txt"); e != nil {
			t.Fatal(e)
		}
		if e := tt.ChooseMenuItem("Discard Changes…"); e != nil {
			t.Fatal(e)
		}
		pump(func() bool { return !a.busy && g.discardBatch != nil })
	}
	open()
	if g.discardBatch.Count() != 2 || trashed != 0 {
		t.Fatal("preview wrote files or selected wrong scope")
	}
	if shot := os.Getenv("MANA_DISCARD_BATCH_SHOT"); shot != "" {
		file, e := os.Create(shot)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		ce := file.Close()
		if e != nil || ce != nil {
			t.Fatal(e, ce)
		}
	}
	click("Cancel SCM group discard")
	if g.discardBatch != nil || trashed != 0 {
		t.Fatal("cancel changed files")
	}
	open()
	click("Confirm SCM group discard")
	pump(func() bool { return !a.busy && !g.running && g.hasDiscardUndo })
	data, e := os.ReadFile(filepath.Join(root, "code.txt"))
	if e != nil || string(data) != "index\n" || trashed != 1 {
		t.Fatal("mixed discard failed", string(data), e, trashed, a.status)
	}
	click("Undo SCM file revert")
	pump(func() bool { return !a.busy && !g.running })
	data, e = os.ReadFile(path)
	if e != nil || !bytes.Equal(data, []byte("untracked\x00\xff")) {
		t.Fatal("batch undo lost untracked bytes", data, e)
	}
	data, e = os.ReadFile(filepath.Join(root, "code.txt"))
	if e != nil || string(data) != "disk\n" {
		t.Fatal("batch undo lost working file", string(data), e)
	}
	after, e := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if e != nil || !bytes.Equal(index, after) {
		t.Fatal("batch changed index", e)
	}
	// Acting on an unselected row must preview only that one file.
	click("Changes: code.txt")
	if e := tt.RightClick("Untracked: new.txt"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ChooseMenuItem("Discard Changes…"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.busy && g.discardBatch != nil })
	if g.discardBatch.Count() != 1 || g.discardBatch.Paths()[0] != path {
		t.Fatal("unselected row expanded to old selection")
	}
}

func TestSCMDiscardLateResultsDoNotRestoreReboundState(t *testing.T) {
	for _, apply := range []bool{false, true} {
		name := "preview"
		if apply {
			name = "apply"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			scmFixture(t, root)
			a, f, tt, pump := commitHarness(t, root)
			g := f.scm
			var row scmRow
			for _, r := range g.rows {
				if r.group == groupChanges && r.file() {
					row = r
					break
				}
			}
			if apply {
				a.prepareSCMDiscardRows(f, row)
				pump(func() bool { return !a.busy && g.discardBatch != nil })
			}
			queue := make(chan func(), 4096)
			a.dispatch = func(fn func()) { queue <- fn }
			if apply {
				a.applySCMDiscardBatch(f, g.discardBatch)
			} else {
				a.prepareSCMDiscardRows(f, row)
			}
			g.discardGeneration++
			g.repoGeneration++
			g.discardBatch = nil
			g.hasDiscardUndo = false
			deadline := time.NewTimer(20 * time.Second)
			defer deadline.Stop()
			for a.busy {
				select {
				case fn := <-queue:
					fn()
				case <-deadline.C:
					t.Fatal("late discard callback timeout")
				}
			}
			tt.Frame()
			if g.discardBatch != nil || g.hasDiscardUndo {
				t.Fatal("late result overwrote rebound UI")
			}
		})
	}
}
