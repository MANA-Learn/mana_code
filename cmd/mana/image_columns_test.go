// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Column image reuse/split/drag follows pinned Mayoi columns.go openImage,
// splitRight/moveTab; guarded close/restart cases extend its column scenarios.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"mana/internal/mayoi/settings"
)

func TestImageColumnsSplitDragMergeAndReopenPreserveDirtyText(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep private unsaved text\n")
	path := filepath.Join(f.root, "column.png")
	writeImageFixture(t, path, 400, 300)
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && f.activeImage.image != nil })
	left, original := f.currentColumn(), f.activeImage
	original.view.Zoom(1)
	tt.Frame()
	zoom := original.view.Percent()
	if !a.runCommand("view.splitRight") {
		t.Fatal("image split unavailable")
	}
	tt.Frame()
	right, copy := f.currentColumn(), f.activeImage
	if left == right || copy == original || copy.image != original.image || copy.view.Percent() == zoom || original.view.Percent() != zoom {
		t.Fatal("split did not retain independent views", zoom, copy.view.Percent())
	}
	if !tt.HasText("Image column.png") || len(f.columns) != 2 {
		t.Fatal("picture columns missing")
	}
	if dir := os.Getenv("MANA_TEST_SCREENSHOTS"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		out, err := os.Create(filepath.Join(dir, "image-columns.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(out, tt.Image())
		closeErr := out.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
	a.openFile(f, path)
	if len(f.images) != 2 || f.activeImage != copy {
		t.Fatal("same-column image open duplicated viewer")
	}
	a.focusFileColumn(-1)
	tt.Frame()
	if a.activeImage() != original {
		t.Fatal("focus did not select left image")
	}
	// Actual mouse movement retains the original viewer and its zoom.
	dragTerminalTestElement(t, tt, "▸ column.png", "● code.txt")
	pump(func() bool { return left.orderedTabs()[0].image == original })
	if original.view.Percent() != zoom || !d.Dirty() {
		t.Fatal("reorder lost image/text state")
	}
	dragTerminalTestElement(t, tt, "▸ column.png", "Drop tab in new right column")
	pump(func() bool { return len(f.columns) == 3 })
	if moved, _ := f.locateMixedTab(columnTab{image: original}); moved == left || moved == right || original.view.Percent() != zoom {
		t.Fatal("edge drag did not move original picture view")
	}
	a.dropMixedTab(f, left, columnTab{image: original}, 0)
	tt.Frame()
	if len(f.columns) != 2 {
		t.Fatal("returning picture left an empty column")
	}
	a.closeMixedTab(f, left, columnTab{image: original})
	tt.Frame()
	if len(f.images) != 1 || f.activeImage != nil || f.active != d {
		t.Fatal("closing image lost neighbor")
	}
	a.reopenClosed()
	pump(func() bool { return f.activeImage != nil && f.reopening == nil })
	restored := f.activeImage
	if col, at := f.locateMixedTab(columnTab{image: restored}); col != left || at != 0 {
		t.Fatal("image not reopened in original mixed position", at)
	}
	// Merge the same file into the target viewer, retaining that view's state.
	a.dropMixedTab(f, right, columnTab{image: restored}, 0)
	tt.Frame()
	if len(f.images) != 1 || f.activeImage != copy || !d.Dirty() || d.Text() != "keep private unsaved text\n" {
		t.Fatal("duplicate merge lost viewer/buffer")
	}
	if a.validTabDrop(f, columnTab{image: restored}) {
		t.Fatal("closed image accepts delayed drop")
	}
}

func TestImageColumnsPersistMixedOrderAndIndependentViewers(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "restart.png")
	writeImageFixture(t, path, 30, 20)
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && f.activeImage.image != nil })
	original := f.activeImage
	a.splitFileRight()
	tt.Frame()
	copy := f.activeImage
	left, right := f.columns[0], f.columns[1]
	shell := a.shellPlaceholder(f)
	a.terminalToColumn(f, shell, right)
	a.selectImage(f, copy)
	left.placeTab(columnTab{image: original}, 0)
	left.locked = true
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	state := saved.Sessions[f.root]
	if state == nil || len(state.Columns) != 2 || state.Column != 1 || !state.Columns[0].Locked || len(state.Columns[0].Tabs) != 2 || state.Columns[0].Tabs[0].File != "restart.png" || len(state.Columns[1].Tabs) != 2 || !state.Columns[1].Tabs[1].Terminal {
		t.Fatal("image mixed layout lost", state)
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	fresh := a.fileSpace()
	t.Cleanup(fresh.close)
	a.beginFileLayout(fresh)
	pump(func() bool { return fresh.layout.loaded && !fresh.layout.restoring })
	if len(fresh.columns) != 2 || len(fresh.images) != 2 || fresh.images[0] == fresh.images[1] || fresh.images[0].image != fresh.images[1].image {
		t.Fatal("restored image viewers/source not independent/shared")
	}
	l, r := fresh.columns[0], fresh.columns[1]
	if !l.locked || fresh.activeImage != r.image || l.image != fresh.images[0] || r.image != fresh.images[1] {
		t.Fatal("restored column image selection lost")
	}
	if tabs := r.orderedTabs(); len(tabs) != 2 || tabs[0].image == nil || tabs[1].term == nil || tabs[1].term.term != nil || tabs[1].term.running {
		t.Fatal("image order or ready shell changed")
	}
	ready := r.orderedTabs()[1].term
	picture := r.image
	a.terminalToColumn(fresh, ready, r)
	a.terminalToPanel(fresh, ready)
	if r.image != picture || fresh.activeImage != picture || len(r.orderedTabs()) != 1 {
		t.Fatal("moving terminal to panel left its picture column blank")
	}
	a.selectImage(fresh, r.image)
	a.closeMixedTab(fresh, l, columnTab{image: l.images[0]})
	if fresh.currentColumn() != r || fresh.activeImage != r.image || len(fresh.images) != 1 || !slices.Contains(l.tabs, fresh.docs[0]) || fresh.docs[0].Text() != d.Text() {
		t.Fatal("background image close changed focus/text")
	}
}
