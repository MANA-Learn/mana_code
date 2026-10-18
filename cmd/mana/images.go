// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Image open/reload and zoom tools adapted from Mayoi viewer.go and
// viewer_test.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// MANA keeps per-workspace tabs, async reads and existing write guards.
package main

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/imageview"
)

type imageTab struct {
	path           string
	view           imageview.View
	image          *imageview.Image
	err            string
	loading, again bool
	pending        bool
	generation     int
	used           uint64
	focus          bool
}

func (a *application) selectImage(f *fileWorkspace, v *imageTab) {
	f.activeImage = v
	f.imageClock++
	v.used, v.focus = f.imageClock, true
	a.scheduleFileLayout(f)
}

// Keep inactive tabs, but bound their decoded CPU bitmap cache per workspace.
// The active bitmap is never evicted. Rendering resources are released by UI/GC.
func trimImageCache(f *fileWorkspace) {
	var bytes int64
	for _, v := range f.images {
		if v.image != nil {
			bytes += int64(v.image.Width) * int64(v.image.Height) * 4
		}
	}
	for bytes > 128<<20 {
		var oldest *imageTab
		for _, v := range f.images {
			if v != f.activeImage && v.image != nil && (oldest == nil || v.used < oldest.used) {
				oldest = v
			}
		}
		if oldest == nil {
			break
		}
		bytes -= int64(oldest.image.Width) * int64(oldest.image.Height) * 4
		oldest.image = nil
		oldest.view.ReleaseBitmap()
	}
}

func (a *application) activeImage() *imageTab {
	if a.scmVisible || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.selected != nil && !a.showFiles {
		return nil
	}
	if f := a.fileSpace(); f != nil {
		return f.activeImage
	}
	return nil
}

func (a *application) activeTabPath() (*fileWorkspace, string) {
	f := a.fileSpace()
	if v := a.activeImage(); v != nil {
		return f, v.path
	}
	if _, d := a.activeDocument(); d != nil {
		return f, d.Path()
	}
	return f, ""
}

func (a *application) openImage(f *fileWorkspace, path string) {
	a.closePreferences()
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	for _, v := range f.images {
		if v.path == path {
			a.selectImage(f, v)
			a.loadImage(f, v)
			return
		}
	}
	v := &imageTab{path: path}
	f.images = append(f.images, v)
	a.selectImage(f, v)
	a.loadImage(f, v)
}

func (a *application) loadImage(f *fileWorkspace, v *imageTab) {
	if f.closed || !slices.Contains(f.images, v) {
		return
	}
	if v.loading {
		v.again = true
		return
	}
	if f.imageLoads >= 2 {
		v.pending = true
		return
	}
	v.pending = false
	v.loading = true
	f.imageLoads++
	v.generation++
	gen, path, root := v.generation, v.path, f.root
	go func() {
		img, e := imageview.Load(root, path)
		a.post(func() {
			f.imageLoads--
			defer func() {
				if f.closed {
					return
				}
				for _, next := range f.images {
					if next.pending && f.imageLoads < 2 {
						a.loadImage(f, next)
					}
				}
			}()
			if f.closed || v.generation != gen || v.path != path || !slices.Contains(f.images, v) {
				return
			}
			v.loading = false
			if e != nil {
				v.err = e.Error()
				a.reportError("Image: " + e.Error())
			} else {
				v.err = ""
				v.image = img
				a.layoutState(f).failed = false
				a.scheduleFileLayout(f)
				f.tree.Watch(path)
				v.view.Set(img.Bitmap, img.Width, img.Height)
				trimImageCache(f)
			}
			if v.again {
				v.again = false
				a.loadImage(f, v)
			}
		})
	}()
}

func (a *application) closeImage(f *fileWorkspace, v *imageTab) {
	defer a.scheduleFileLayout(f)
	v.generation++
	v.loading, v.again = false, false
	v.pending = false
	f.images = slices.DeleteFunc(f.images, func(candidate *imageTab) bool { return candidate == v })
	f.tree.Unwatch(v.path)
	if f.activeImage == v {
		f.activeImage = nil
		if len(f.images) > 0 {
			a.selectImage(f, f.images[len(f.images)-1])
		} else if col := f.currentColumn(); col != nil && col.terminalActive && col.terminal != nil {
			a.activateColumn(f, col, true)
		} else if f.active != nil {
			f.active.Focus()
		}
	}
}

func (a *application) imageTabs(c *ui.Context, f *fileWorkspace) {
	for _, v := range f.images {
		label := filepath.Base(v.path)
		if f.activeImage == v {
			label = "▸ " + label
		}
		ui.Button(c.Key(v.path+":image"), label).OnClick(func() { a.selectImage(f, v) })
		ui.Button(c.Key(v.path+":image-close"), "×").Label("Close image " + filepath.Base(v.path)).OnClick(func() { a.closeImageTab(f, v) })
	}
}

func (a *application) imageView(c *ui.Context, f *fileWorkspace, v *imageTab) {
	if v.image == nil && v.err == "" && !v.loading {
		a.loadImage(f, v)
	}
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		label := f.tree.Rel(v.path)
		if v.image != nil {
			label = fmt.Sprintf("%s · %d × %d · %d bytes", label, v.image.Width, v.image.Height, v.image.Bytes)
		}
		ui.Text(c, label).SingleLine().Grow(1).MinWidth(0).FontSize(11)
		ui.Button(c, "Zoom out image").OnClick(func() { v.view.Zoom(-1) })
		ui.Text(c, v.view.Percent()).FontSize(11)
		ui.Button(c, "Zoom in image").OnClick(func() { v.view.Zoom(1) })
		ui.Button(c, "Fit image").OnClick(func() { v.view.Zoom(0) })
		ui.Button(c, "Reload image").Disabled(v.loading).OnClick(func() { a.loadImage(f, v) })
	})
	if v.err != "" {
		ui.Text(c, v.err).TextColor(amber)
	}
	if v.image == nil {
		text := "Loading image…"
		if v.err != "" {
			text = "Cannot show this image. The file is unchanged."
		}
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, text).TextColor(muted) })
		return
	}
	pane := v.view.Render(c, a.pal, "Image "+filepath.Base(v.path))
	if v.focus {
		pane.Focus()
		v.focus = false
	}
	if pane.Focused() {
		a.keys.focus = placeViewer
	}
	if len(a.keys.mapping.Bindings) > 0 {
		input := func(ev ui.InputEvent) bool {
			if a.keyInput(ev, placeViewer) {
				return true
			}
			return v.view.Input(ev)
		}
		pane.HandleInput(input).HandleKeyFirst(input)
	}
}
