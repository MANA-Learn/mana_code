// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/wrap.go geometry.
package editor

import "github.com/egoist/mygo/ui"

// geometry places the lines of an editor in the text area's content,
// below its padding: one row each, lineH apart, or where the area laid
// them out, as it wraps them.
type geometry struct {
	lines *ui.TextLines // nil while the editor does not wrap
	lineH float32
	n     int // the lines
}

// top returns the top of line i.
func (g geometry) top(i int) float32 {
	if g.lines != nil {
		return g.lines.Top(i)
	}
	return float32(i) * g.lineH
}

// at returns the line at y, within the text.
func (g geometry) at(y float32) int {
	if g.lines != nil {
		return g.lines.At(y)
	}
	return min(max(0, int(y/g.lineH)), g.n-1)
}

// height returns the height of all the lines.
func (g geometry) height() float32 { return g.top(g.n) }

// row returns the row of line i that rune off of the line is on, 0 where
// the editor does not wrap.
func (g geometry) row(i, off int) int {
	if g.lines == nil {
		return 0
	}
	rows := g.lines.Rows(i)
	k := 0
	for k+1 < len(rows) && rows[k+1] <= off {
		k++
	}
	return k
}
