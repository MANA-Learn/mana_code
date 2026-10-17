// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/scm.go graphColor/paintGraphRow.
// MANA adaptation: exported palette fields.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/theme"
)

const (
	graphLaneW    = 10
	graphMaxLanes = 6
)

func graphColor(p *theme.Palette, i int) ui.Color {
	cols := [...]ui.Color{p.Accent, p.Ansi[3], p.Ansi[2], p.Ansi[1], p.Ansi[5], p.Ansi[6]}
	return cols[i%len(cols)]
}

// paintGraphRow paints a row's lanes in b: those that lead to the commit
// down to its dot, those to its parents from it, and the rest straight
// through; then the dot, a ring for HEAD and a hollow one for a merge.
func (a *application) paintGraphRow(pt *ui.Painter, b ui.Rect, gr *graphRow, cm *git.Commit, head bool) {
	p := a.pal
	x := func(i int) float32 { return b.X + 6 + graphLaneW*float32(min(i, graphMaxLanes-1)) }
	top, mid, bottom := b.Y, b.Y+b.H/2, b.Y+b.H
	line := func(x1, y1, x2, y2 float32, col ui.Color) {
		var path ui.Path
		path.MoveTo(x1, y1)
		if x1 == x2 {
			path.LineTo(x2, y2)
		} else {
			ym := (y1 + y2) / 2
			path.CubeTo(x1, ym, x2, ym, x2, y2)
		}
		pt.StrokePath(&path, 1.5, col)
	}
	for i, l := range gr.above {
		if l.hash == "" {
			continue
		}
		if l.hash == cm.Hash {
			line(x(i), top, x(gr.lane), mid, graphColor(p, l.color))
		} else {
			line(x(i), top, x(i), mid, graphColor(p, l.color))
		}
	}
	for i, l := range gr.below {
		if l.hash == "" {
			continue
		}
		through := i != gr.lane && i < len(gr.above) && gr.above[i].hash == l.hash
		if through || !gr.from[i] {
			line(x(i), mid, x(i), bottom, graphColor(p, l.color))
		}
		if gr.from[i] {
			line(x(gr.lane), mid, x(i), bottom, graphColor(p, l.color))
		}
	}
	col := graphColor(p, gr.color)
	cx := x(gr.lane)
	switch {
	case head:
		dot := ui.Rect{X: cx - 5, Y: mid - 5, W: 10, H: 10}
		pt.Fill(dot, p.Panel, 5)
		pt.Stroke(dot, col, 5, 2)
	case gr.merge:
		dot := ui.Rect{X: cx - 3.5, Y: mid - 3.5, W: 7, H: 7}
		pt.Fill(dot, p.Panel, 3.5)
		pt.Stroke(dot, col, 3.5, 1.5)
	default:
		pt.Fill(ui.Rect{X: cx - 4, Y: mid - 4, W: 8, H: 8}, col, 4)
	}
}
