// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Open/reload/zoom scenarios adapted from Mayoi viewer_test.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA buffer and scope checks.
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/imageview"
)

func writeImageFixture(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w / 2 {
			img.SetNRGBA(x, y, color.NRGBA{200, 60, 40, 255})
		}
	}
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, img); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestImageTabsZoomReloadRenameAndClosePreserveDirtyText(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("unsaved text\n")
	path := filepath.Join(f.root, "art.png")
	writeImageFixture(t, path, 400, 300)
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && !f.activeImage.loading })
	v := f.activeImage
	if v.image == nil || len(f.docs) != 1 || a.activeImage() != v {
		t.Fatal("image opened as text", v.err)
	}
	if _, active := a.activeDocument(); active != nil {
		t.Fatal("image exposes old text as active")
	}
	if !tt.HasText("400 × 300") {
		t.Fatal("image dimensions missing", tt.Texts())
	}
	a.openFile(f, path)
	pump(func() bool { return !v.loading })
	if len(f.images) != 1 {
		t.Fatal("reopen duplicated image tab")
	}
	withKeys(t, a, `[{"key":"ctrl+. i","command":"view.zoomIn","when":"editorFocus && !editorTextFocus"}]`)
	if e := tt.Click("Image art.png"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.KeyI, "i")
	pump(func() bool { return v.view.Percent() == "150%" })
	a.runCommand("view.zoomReset")
	size := a.settings.FontSize
	if !a.runCommand("view.zoomIn") {
		t.Fatal("zoom unavailable")
	}
	tt.Frame()
	if v.view.Percent() != "150%" || a.settings.FontSize != size {
		t.Fatal("image zoom changed code font", v.view.Percent())
	}
	if a.runCommand("file.save") || a.runCommand("edit.find") {
		t.Fatal("image executed text commands")
	}
	writeImageFixture(t, path, 320, 180)
	pump(func() bool { return v.image != nil && v.image.Width == 320 && !v.loading })
	if d.Text() != "unsaved text\n" || !d.Dirty() {
		t.Fatal("image reload lost dirty buffer")
	}
	to := filepath.Join(f.root, "renamed.png")
	if e := os.Rename(path, to); e != nil {
		t.Fatal(e)
	}
	a.filesRenamed(f, path, to)
	pump(func() bool { return !v.loading })
	if v.path != to || !tt.HasText("renamed.png") {
		t.Fatal("image rename lost tab")
	}
	a.cycleFile(-1)
	tt.Frame()
	if f.activeImage != nil || f.active != d {
		t.Fatal("cycle did not return to text")
	}
	a.cycleFile(1)
	tt.Frame()
	if f.activeImage != v {
		t.Fatal("cycle did not return to image")
	}
	if root := os.Getenv("MANA_TEST_SCREENSHOTS"); root != "" {
		if e := os.MkdirAll(root, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(root, "prototype-0.25-image-viewer.png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	a.loadImage(f, v)
	a.runCommand("file.close")
	// A late read cannot resurrect its closed tab.
	pump(func() bool { return f.imageLoads == 0 })
	if len(f.images) != 0 || f.activeImage != nil {
		t.Fatal("late read resurrected image")
	}
	if f.active != d || !d.Dirty() {
		t.Fatal("close image lost old document")
	}
}

func TestImageCacheEvictsInactiveBitmapsWithoutRemovingTabs(t *testing.T) {
	f := &fileWorkspace{}
	for i := range 4 {
		f.images = append(f.images, &imageTab{used: uint64(i), image: &imageview.Image{Width: 4000, Height: 4000}})
	}
	f.activeImage = f.images[0]
	trimImageCache(f)
	if f.activeImage.image == nil || len(f.images) != 4 || f.images[1].image != nil || f.images[2].image != nil || f.images[3].image == nil {
		t.Fatal("cache eviction order or active image changed")
	}
}

func TestImageDecodesAreBoundedAndPendingTabsResume(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	for _, name := range []string{"one.png", "two.png", "three.png"} {
		path := filepath.Join(f.root, name)
		writeImageFixture(t, path, 20, 16)
		a.openFile(f, path)
	}
	if f.imageLoads != 2 || !f.images[2].pending {
		t.Fatal("image worker limit not enforced", f.imageLoads)
	}
	tt.Frame()
	pump(func() bool { return f.imageLoads == 0 && !f.images[2].pending })
	for _, v := range f.images {
		if v.image == nil || v.loading {
			t.Fatal("pending image did not resume", v.path, v.err)
		}
	}
	if f.active != d || d.Text() != "disk\n" {
		t.Fatal("decode queue changed old document")
	}
}
