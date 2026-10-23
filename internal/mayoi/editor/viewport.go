// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/editor.go (scrollToCaret/stickyAt), editing.go (jumpToScope).
// MANA adaptation: standalone per-view metrics and wrapped-row measurement order.
package editor

import (
	"github.com/egoist/mygo/ui"
	"unicode/utf8"
)

type horizontalWidthCache struct {
	version     uint64
	first, last int
	font        fontMetrics
	valid       bool
	pixels      float32
}

// Preserve upstream's per-view visible-line measurement cache. Pixel widths
// also account for platform tab stops, which need not equal four font cells.
func (d *editor) visibleWidth(snap ui.TextSnapshot, first, last int) float32 {
	m := &d.measuredWidth
	if !m.valid || m.version != snap.Version() || m.font != d.font {
		*m = horizontalWidthCache{version: snap.Version(), font: d.font, first: -1, last: -1, valid: true}
	}
	if m.first != first || m.last != last {
		m.first, m.last = first, last
		for i := first; i <= last; i++ {
			s, e := snap.LineRange(i)
			text := snap.Slice(s, min(e, s+12000))
			d.widest = max(d.widest, columns(text))
			m.pixels = max(m.pixels, d.font.width(text))
		}
	}
	return m.pixels
}

// revealColumn adapts pinned Mayoi editor.go's horizontal caret reveal.
// Use the same font/tab metrics as TextArea and keep the scroll per view.
func (d *editor) revealColumn(snap ui.TextSnapshot, caret int, viewW, textX float32) {
	if viewW <= 0 {
		return
	}
	line := snap.LineAt(min(caret, snap.Len()))
	s, _ := snap.LineRange(line)
	x := textX + d.font.width(snap.Slice(s, min(caret, snap.Len())))
	left, right := d.hscroll.X+textX, d.hscroll.X+viewW-24
	switch {
	case x < left:
		d.hscroll.X = max(0, x-textX-4*d.font.charW)
	case x > right:
		d.hscroll.X = x - viewW + 24 + 4*d.font.charW
	}
}

// scrollToCaret scrolls the editor to show the caret's row, below the
// lines that stick at the top, and returns those lines. jump brings a row
// out of view a third of the way down, as going to a line does; reveal
// scrolls as little as it takes, as the caret moves.
//
// It runs before the text area takes the offset, which would otherwise
// scroll to the caret itself, under the lines that stick.
func (d *editor) scrollToCaret(g geometry, snap ui.TextSnapshot, caret int, viewH float32, jump, reveal bool) []int {
	lineH := d.font.lineH
	sticky := d.stickyAt(g, snap, viewH)
	if viewH <= 0 || !jump && !reveal {
		return sticky
	}
	caret = min(caret, snap.Len())
	line := snap.LineAt(caret)
	s, _ := snap.LineRange(line)
	// Rows measures an unvisited wrapped paragraph and updates height estimates.
	// Read it before the content height/top so all three use the same geometry.
	row := g.row(line, caret-s)
	end := max(0, 2*8+g.height()-viewH)
	top := 8 + g.top(line) + float32(row)*lineH // in the content
	if jump {
		stuck := float32(len(sticky)) * lineH
		if top < d.vscroll.Y+stuck || top+lineH > d.vscroll.Y+viewH-lineH {
			d.vscroll.Y = min(max(top-viewH/3, 0), end)
			sticky = d.stickyAt(g, snap, viewH)
		}
	}
	// Scrolling changes which lines stick: until the two agree.
	for range 3 {
		y, was := top-d.vscroll.Y, d.vscroll.Y
		switch from, to := max(8, float32(len(sticky))*lineH), viewH-8; {
		case y < from:
			d.vscroll.Y -= from - y
		case y+lineH > to:
			d.vscroll.Y += y + lineH - to
		}
		d.vscroll.Y = min(max(d.vscroll.Y, 0), end)
		if d.vscroll.Y == was {
			break
		}
		sticky = d.stickyAt(g, snap, viewH)
	}
	return sticky
}

// stickyAt returns the lines that stick at the top of the editor where it
// is scrolled: above the first line wholly in view.
func (d *editor) stickyAt(g geometry, snap ui.TextSnapshot, viewH float32) []int {
	lineH := d.font.lineH
	if d.vscroll.Y <= 8 || !isCode(d.document) {
		return nil
	}
	y := d.vscroll.Y - 8
	topLine := g.at(y)
	if g.top(topLine) <= y-1 {
		topLine++ // a pixel of it may be under the top
	}
	return stickyLines(snap, topLine, min(maxSticky, int(viewH/lineH/3)), d.scopesOf)
}

// jumpToScope follows pinned editing.go; only this view moves, not its siblings.
func (d *editor) jumpToScope(line int) {
	snap := d.buf.Snapshot()
	line = min(max(line, 0), snap.LineCount()-1)
	s, e := snap.LineRange(line)
	at := s + utf8.RuneCountInString(leading(snap.Slice(s, e)))
	g := geometry{lineH: d.font.lineH, n: snap.LineCount()}
	if d.style.WordWrap {
		g.lines = &d.lines
	}
	above := float32(len(scopes(snap, line)))
	d.vscroll.Y = max(0, g.top(line)-above*d.font.lineH)
	d.selectRange(at, at, false)
	d.vscroll.Focus()
}
