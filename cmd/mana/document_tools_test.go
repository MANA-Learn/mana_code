// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi tabs.go trailing actions/view.go previewButton scenarios adapted to
// MANA's shared documents, narrow columns and cross-owner preferences.
package main

import (
	"fmt"
	"os"
	"testing"
)

func TestColumnToolbarLockSplitAndBoundUndoKeepPrivateBuffers(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.ProjectTabs = false
	d.SetText("private initial\n")
	d.Select(0, 0)
	d.InsertText("appended ")
	tt.Frame()
	bar, ok := tt.Find("Column tab bar")
	lock, locked := tt.Find("Lock column")
	if !ok || !locked || bar.H != columnTabStripHeight || lock.Y < bar.Y || lock.Y+lock.H > bar.Y+bar.H {
		t.Fatal("lock button was not integrated into tab strip", bar, lock)
	}
	left := f.currentColumn()
	if err := tt.Click("Lock column"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return left.locked })
	before := len(f.columns)
	original, _ := tt.Find(fmt.Sprintf("Editor column %d", left.id))
	tt.ClickAt(original.X+original.W-13, original.Y+columnTabStripHeight/2)
	pump(func() bool { return len(f.columns) == before+1 && f.currentColumn() != left })
	right := f.currentColumn()
	if right == left || right.locked || !right.active.SameBuffer(d) || !d.Dirty() {
		t.Fatal("split replaced private buffer or inherited lock")
	}
	// The menu belongs to the left column while the right one is current.
	if err := tt.Click("Editor actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Undo"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.Text() == "private initial\n" })
	if f.currentColumn() != left || right.active.Text() != d.Text() {
		t.Fatal("menu targeted another column or broke shared undo")
	}
	if err := tt.Click("Editor actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Redo"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.Text() == "appended private initial\n" })
	tt.SetSize(720, 520)
	for range 3 {
		tt.Frame()
	}
	tools, ok := tt.Find("Document toolbar")
	column, _ := tt.Find("Editor column 1")
	if !ok || tools.H > 28 {
		t.Fatal("narrow document tools expanded to multiple rows", tools)
	}
	for _, label := range []string{"Editor actions", "Save", "Unlock column"} {
		r, found := tt.Find(label)
		if !found || r.X < column.X || r.X+r.W > column.X+column.W {
			t.Fatal("narrow column action outside its column", label, r, column)
		}
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "disk\n" {
		t.Fatal("column actions saved private text", err)
	}
}

func TestDocumentVimMenuPublishesToBackgroundOwner(t *testing.T) {
	_, frame, owners, tt, pump := railFixture(t, 2)
	a, b := owners[0], owners[1]
	d0 := railDocument(t, a, pump)
	d1 := railDocument(t, b, pump)
	d0.SetText("private first\n")
	d1.SetText("private second\n")
	frame.activate(a)
	tt.Frame()
	if err := tt.Click("Editor actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Vim mode"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.vimEnabled })
	if !b.vimEnabled || !d0.VimOwnsControlKeys() || !d1.VimOwnsControlKeys() {
		t.Fatal("Vim preference remained stale in background owner")
	}
	frame.activate(b)
	tt.Frame()
	if err := tt.Click("Editor actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Vim mode"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !b.vimEnabled })
	if a.vimEnabled || d0.VimOwnsControlKeys() || d1.VimOwnsControlKeys() || d0.Text() != "private first\n" || d1.Text() != "private second\n" || !d0.Dirty() || !d1.Dirty() {
		t.Fatal("Vim toggle lost global preference or private buffers")
	}
}
