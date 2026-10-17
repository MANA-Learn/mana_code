// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Geometry/input/checkerboard extracted from Mayoi cmd/mayoi/viewer.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA renders with its
// exported palette and loads bounded workspace images separately.
package imageview

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"mana/internal/mayoi/theme"
	"math"
	"sync"
)

var zoomSteps = []float32{0.05, 0.1, 0.25, 1.0 / 3, 0.5, 2.0 / 3, 1, 1.5, 2, 3, 4, 6, 8, 12, 16, 24, 32}

const maxSVGSide = 2048

type View struct {
	src              ui.ImageSource
	w, h             float32
	zoom, panX, panY float32
	pane             ui.Handle
	paneW, paneH     float32
	grab             bool
	grabX, grabY     float32
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }
func (v *View) Set(src ui.ImageSource, w, h int) {
	v.SetSource(src, float32(w), float32(h))
}
func (v *View) SetSource(src ui.ImageSource, w, h float32) {
	if v.w != w || v.h != h {
		v.zoom, v.panX, v.panY = 0, 0, 0
	}
	v.src, v.w, v.h = src, w, h
}
func (v *View) Zoom(step int)               { v.zoomBy(step) }
func (v *View) Input(ev ui.InputEvent) bool { return v.input(ev) }
func (v *View) Focus()                      { v.pane.Focus() }
func (v *View) ReleaseBitmap()              { v.src = nil }
func (v *View) Percent() string {
	return fmt.Sprintf("%d%%", int(math.Round(float64(v.scaleIn(v.paneW, v.paneH)*100))))
}
func (v *View) Dimensions() (int, int) { return int(v.w), int(v.h) }
func (v *View) Render(c *ui.Context, p *theme.Palette, label string) ui.Element {
	b := v.pane.Bounds(c)
	v.paneW, v.paneH = b.W, b.H
	pane := ui.Box(c).Bind(&v.pane).Fill().Background(p.Editor).Clip().Focusable().FocusRing(false).Label(label).HandleInput(v.input)
	if v.grab {
		pane.Cursor(ui.CursorGrabbing)
	} else if v.src != nil {
		at := v.place(b.W, b.H)
		if at.W > b.W+0.5 || at.H > b.H+0.5 {
			pane.Cursor(ui.CursorGrab)
		}
	}
	pane.Draw(func(pt *ui.Painter, r ui.Rect) {
		if v.src == nil {
			return
		}
		at := v.place(r.W, r.H)
		at.X += r.X
		at.Y += r.Y
		shown := intersect(at, r)
		if shown.W <= 0 || shown.H <= 0 {
			return
		}
		pt.Clip(shown, 0, func() {
			tile := checkers(p.Dark)
			for y := at.Y + float32(int((shown.Y-at.Y)/checkTile))*checkTile; y < shown.Y+shown.H; y += checkTile {
				for x := at.X + float32(int((shown.X-at.X)/checkTile))*checkTile; x < shown.X+shown.W; x += checkTile {
					pt.Image(tile, ui.Rect{X: x, Y: y, W: checkTile, H: checkTile}, ui.FillBox)
				}
			}
			pt.Image(v.src, at, ui.FillBox)
		})
		if at.W < r.W && at.H < r.H {
			pt.Stroke(ui.Rect{X: at.X - 1, Y: at.Y - 1, W: at.W + 2, H: at.H + 2}, p.Border, 0, 1)
		}
	})
	return pane
}

// fitMargin is the room a fitted picture leaves around it, in a pane
// that has room for it.
const fitMargin = 24

// fitScale is the scale that fits the picture in a pane w×h, never above
// its own size, with fitMargin around it.
func (v *View) fitScale(w, h float32) float32 {
	if v.w <= 0 || v.h <= 0 || w <= 0 || h <= 0 {
		return 1
	}
	if w > 8*fitMargin && h > 8*fitMargin {
		w, h = w-2*fitMargin, h-2*fitMargin
	}
	return min(1, w/v.w, h/v.h)
}

// maxScale is the largest the picture zooms to.
func (v *View) maxScale() float32 {
	if _, ok := v.src.(*ui.SVG); ok {
		return max(maxSVGSide/max(v.w, v.h), 1)
	}
	return zoomSteps[len(zoomSteps)-1]
}

// scaleIn is the scale the picture shows at in a pane w×h.
func (v *View) scaleIn(w, h float32) float32 {
	if v.zoom == 0 {
		return v.fitScale(w, h)
	}
	return v.zoom
}

// place returns where the picture shows in a pane w×h, from its top
// left, keeping it from being dragged out of the pane.
func (v *View) place(w, h float32) ui.Rect {
	s := v.scaleIn(w, h)
	iw, ih := v.w*s, v.h*s
	v.panX = clamp(v.panX, -max(iw-w, 0)/2, max(iw-w, 0)/2)
	v.panY = clamp(v.panY, -max(ih-h, 0)/2, max(ih-h, 0)/2)
	return ui.Rect{X: (w-iw)/2 + v.panX, Y: (h-ih)/2 + v.panY, W: iw, H: ih}
}

// zoomAt zooms to scale s, keeping the point x, y of the pane w×h where it
// is on the picture.
func (v *View) zoomAt(s, x, y, w, h float32) {
	old := v.scaleIn(w, h)
	s = clamp(s, zoomSteps[0], v.maxScale())
	// The point, from the picture's middle.
	dx, dy := x-w/2-v.panX, y-h/2-v.panY
	v.panX = x - w/2 - dx*s/old
	v.panY = y - h/2 - dy*s/old
	v.zoom = s
}

// zoomBy zooms a step in, or out, around the middle of the pane, or back
// to fitted for 0.
func (v *View) zoomBy(step int) {
	w, h := v.paneW, v.paneH
	if step == 0 || v.src == nil {
		v.zoom, v.panX, v.panY = 0, 0, 0
		return
	}
	now := v.scaleIn(w, h)
	next := now
	if step > 0 {
		for _, s := range zoomSteps {
			if s > now*1.001 {
				next = s
				break
			}
		}
	} else {
		for i := len(zoomSteps) - 1; i >= 0; i-- {
			if zoomSteps[i] < now*0.999 {
				next = zoomSteps[i]
				break
			}
		}
	}
	v.zoomAt(next, w/2, h/2, w, h)
}

// viewerInput zooms the picture by scrolling with Cmd or Ctrl held, and
// moves it by scrolling or dragging. A double click goes between fitted
// and its own size.
func (v *View) input(ev ui.InputEvent) bool {
	w, h := v.paneW, v.paneH
	if v.src == nil {
		return false
	}
	switch ev.Kind {
	case ui.InputScroll:
		if ev.Mods&(ui.Cmd|ui.Ctrl) != 0 {
			by := ev.DY
			if !ev.Precise {
				by *= 8
			}
			v.zoomAt(v.scaleIn(w, h)*float32(math.Exp(float64(-by)/200)), ev.X, ev.Y, w, h)
			return true
		}
		v.panX -= ev.DX
		v.panY -= ev.DY
		return true
	case ui.InputPointerDown:
		v.pane.Focus()
		if ev.Button != 0 {
			return false
		}
		if ev.Clicks == 2 {
			if v.zoom == 0 && v.fitScale(w, h) < 1 {
				v.zoomAt(1, ev.X, ev.Y, w, h)
			} else {
				v.zoom, v.panX, v.panY = 0, 0, 0
			}
			return true
		}
		v.grab, v.grabX, v.grabY = true, ev.X, ev.Y
		return true
	case ui.InputPointerMove:
		if v.grab && ev.Button == 0 {
			v.panX += ev.X - v.grabX
			v.panY += ev.Y - v.grabY
			v.grabX, v.grabY = ev.X, ev.Y
			return true
		}
	case ui.InputPointerUp:
		if v.grab {
			v.grab = false
			return true
		}
	}
	return false
}

// checkTile is the size of the checkerboard's tile, in DIPs.
const checkTile = 256

// checkers returns the checkerboard's tile, of checks 8 DIPs wide.
func checkers(dark bool) *ui.Bitmap {
	if dark {
		return darkChecks()
	}
	return lightChecks()
}

var (
	lightChecks = sync.OnceValue(func() *ui.Bitmap { return checkTileOf(0xff, 0xe8) })
	darkChecks  = sync.OnceValue(func() *ui.Bitmap { return checkTileOf(0x2e, 0x26) })
)

func checkTileOf(a, b uint8) *ui.Bitmap {
	const n, cell = checkTile, 8
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			g := a
			if (x/cell+y/cell)%2 == 1 {
				g = b
			}
			img.SetRGBA(x, y, color.RGBA{g, g, g, 0xff})
		}
	}
	return ui.NewBitmap(img)
}

func intersect(a, b ui.Rect) ui.Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	return ui.Rect{X: x0, Y: y0, W: max(x1-x0, 0), H: max(y1-y0, 0)}
}
