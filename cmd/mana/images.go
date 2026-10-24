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
	preview        *previewOpen
	previewColumn  *fileColumn
	path           string
	readRoot       string // Explicit local-file grant; empty uses workspace root.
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
	if f.closed || !slices.Contains(f.images, v) {
		return
	}
	col, _ := f.locateMixedTab(columnTab{image: v})
	if col == nil {
		col = a.imageOpenColumn(f)
		col.images = append(col.images, v)
		col.insertAfterActive(columnTab{image: v})
	}
	col.selectTab(columnTab{image: v})
	a.activateColumn(f, col, true)
	f.activeImage = v
	f.imageClock++
	v.used, v.focus = f.imageClock, true
	a.scheduleFileLayout(f)
}

func (a *application) imageOpenColumn(f *fileWorkspace) *fileColumn {
	if col := a.fileOpenColumn(f); col != nil {
		return col
	}
	f.nextColumn++
	col := &fileColumn{id: f.nextColumn, weight: 1, tabs: slices.Clone(f.docs), active: f.active}
	f.columns = append(f.columns, col)
	f.column, f.fileColumn = 0, col
	return col
}

// The upstream splitRight picture branch shares the decoded source, but fits
// a fresh viewer; copying View would also copy its live UI handle and gestures.
func (a *application) splitImageRight(f *fileWorkspace, v *imageTab) {
	if f == nil || f.closed || a.busy || len(f.columns) >= 8 {
		return
	}
	from := f.currentColumn()
	if from == nil {
		return
	}
	copy := &imageTab{path: v.path, readRoot: v.readRoot, image: v.image, err: v.err}
	if copy.image != nil {
		copy.view.Set(copy.image.Bitmap, copy.image.Width, copy.image.Height)
	}
	f.images = append(f.images, copy)
	f.nextColumn++
	from.weight /= 2
	col := &fileColumn{id: f.nextColumn, weight: from.weight, images: []*imageTab{copy}, image: copy}
	f.columns = slices.Insert(f.columns, f.column+1, col)
	a.selectImage(f, copy)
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
			visible := false
			for _, col := range f.columns {
				if col.image == v {
					visible = true
					break
				}
			}
			if !visible && v != f.activeImage && v.image != nil && (oldest == nil || v.used < oldest.used) {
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
	if a.scmReviewVisible() || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.selected != nil && !a.showFiles {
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
	a.openImageRoot(f, path, "")
}

func (a *application) openImageRoot(f *fileWorkspace, path, readRoot string, previews ...*previewOpen) {
	a.closePreferences()
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	col := a.imageOpenColumn(f)
	var request *previewOpen
	if len(previews) > 0 {
		request = previews[0]
	} else {
		col.previewPending = nil
	}
	for _, v := range col.images {
		if v.path == path {
			if v.preview == nil && col.previewPending == request {
				col.previewPending = nil
			}
			if request == nil || request.keep {
				a.keepPreviewTab(f, col, columnTab{image: v})
			}
			if readRoot != "" {
				v.readRoot = readRoot
			}
			a.selectImage(f, v)
			a.loadImage(f, v)
			return
		}
	}
	v := &imageTab{path: path, readRoot: readRoot, preview: request, previewColumn: col}
	f.images = append(f.images, v)
	col.images = append(col.images, v)
	col.insertAfterActive(columnTab{image: v})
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
	readRoot := v.readRoot
	go func() {
		var img *imageview.Image
		var e error
		if readRoot != "" {
			root = readRoot
			e = validateLocalFile(path)
		}
		if e == nil {
			img, e = imageview.Load(root, path)
		}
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
			if request := v.preview; request != nil {
				col := v.previewColumn
				v.preview, v.previewColumn = nil, nil
				keepTree := a.fileSpace() == f && a.previewListFocused() && !request.keep
				if col.previewPending != request || e != nil {
					if col.previewPending == request {
						col.previewPending = nil
					}
					a.closeImage(f, v)
					if e != nil {
						a.reportError("Image: " + e.Error())
					}
					if keepTree {
						a.keepExplorerFocus(f)
					}
					return
				}
				a.finishPreviewOpen(f, col, columnTab{image: v}, request)
				if keepTree {
					a.keepExplorerFocus(f)
				}
			}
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
	if !slices.ContainsFunc(f.images, func(other *imageTab) bool { return other.path == v.path }) {
		f.tree.Unwatch(v.path)
	}
	previous := f.currentColumn()
	for _, col := range slices.Clone(f.columns) {
		if col.transient.image == v {
			col.transient = columnTab{}
		}
		at := slices.Index(col.orderedTabs(), columnTab{image: v})
		if at < 0 {
			continue
		}
		col.images = slices.DeleteFunc(col.images, func(other *imageTab) bool { return other == v })
		if col.image == v {
			col.image = nil
			tabs := col.orderedTabs()
			if len(tabs) > 0 {
				col.selectTab(tabs[min(at, len(tabs)-1)])
			}
		}
		f.pruneDiffColumn(col)
	}
	if slices.Contains(f.columns, previous) {
		a.activateColumn(f, previous, f.activeImage == v)
	} else if len(f.columns) > 0 {
		a.activateColumn(f, f.currentColumn(), true)
	} else {
		f.activeImage = nil
	}
	v.image = nil
	v.view.ReleaseBitmap()
}

func (a *application) imageTabs(c *ui.Context, f *fileWorkspace) {
	for _, v := range f.images {
		label := filepath.Base(v.path)
		if f.activeImage == v {
			label = "▸ " + label
		}
		ui.Button(c.Key(v.path+":image"), label).OnClick(func() { a.selectImage(f, v) })
		ui.Button(c.Key(v.path+":image-close"), "×").Label(a.tr("Close image ") + filepath.Base(v.path)).OnClick(func() { a.closeImageTab(f, v) })
	}
}

func (a *application) imageView(c *ui.Context, f *fileWorkspace, v *imageTab) {
	if v.image == nil && v.err == "" && !v.loading {
		a.loadImage(f, v)
	}
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		label := f.tree.Rel(v.path)
		if v.readRoot != "" && layoutRelative(f.root, v.path) == "" {
			label = v.path
		}
		if v.image != nil {
			label = fmt.Sprintf("%s · %d × %d · %d bytes", label, v.image.Width, v.image.Height, v.image.Bytes)
		}
		ui.Text(c, label).SingleLine().Grow(1).MinWidth(0).FontSize(11)
		ui.Button(c, a.tr("Zoom out image")).OnClick(func() { v.view.Zoom(-1) })
		ui.Text(c, v.view.Percent()).FontSize(11)
		ui.Button(c, a.tr("Zoom in image")).OnClick(func() { v.view.Zoom(1) })
		ui.Button(c, a.tr("Fit image")).OnClick(func() { v.view.Zoom(0) })
		ui.Button(c, a.tr("Reload image")).Disabled(v.loading).OnClick(func() { a.loadImage(f, v) })
	})
	if v.err != "" {
		ui.Text(c, v.err).TextColor(amber)
	}
	if v.image == nil {
		text := "Loading image…"
		if v.err != "" {
			text = "Cannot show this image. The file is unchanged."
		}
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, a.tr(text)).TextColor(muted) })
		return
	}
	pane := v.view.Render(c, a.pal, "Image "+filepath.Base(v.path))
	if v.focus {
		pane.Focus()
		v.focus = false
	}
	if pane.Focused() {
		if col := f.currentColumn(); col != nil && col.image == v {
			f.columnFocus = false
		}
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
