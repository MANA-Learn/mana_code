// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/find.go visibleMatches and editor.go match painting.
// MANA includes wrapped/multiline fragments, capped to the visible viewport.
package editor

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/theme"
	"sort"
)

func (d *Document) paintFind(pt *ui.Painter, r ui.Rect, g geometry, snap ui.TextSnapshot, p *theme.Palette, first, last int, gutter float32) {
	if d.findVersion != snap.Version() || len(d.findMatches) == 0 {
		return
	}
	from, _ := snap.LineRange(first)
	_, to := snap.LineRange(last)
	i := sort.Search(len(d.findMatches), func(i int) bool { return d.findMatches[i][1] > from })
	limit := min(len(d.findMatches), i+500)
	fragments := 0
	for ; i < limit && d.findMatches[i][0] <= to && fragments < 500; i++ {
		m := d.findMatches[i]
		if m[1] > snap.Len() {
			break
		}
		for line := max(first, snap.LineAt(m[0])); line <= min(last, snap.LineAt(m[1])) && fragments < 500; line++ {
			start, end := snap.LineRange(line)
			lo, hi := max(m[0], start), min(m[1], end)
			if hi <= lo {
				continue
			}
			// Match the existing bounded long-line decoration scan. Selection
			// still works; a distant match must not shape megabytes each frame.
			if lo-start > 12000 {
				continue
			}
			hi = min(hi, start+12000)
			rows := []int{0}
			if g.lines != nil {
				rows = g.lines.Rows(line)
			}
			for row, off := range rows {
				rowEnd := end
				if row+1 < len(rows) {
					rowEnd = start + rows[row+1]
				}
				x, y := max(lo, start+off), min(hi, rowEnd)
				if y <= x {
					continue
				}
				base := d.font.width(snap.Slice(start, start+off))
				x0 := d.font.width(snap.Slice(start, x)) - base
				x1 := d.font.width(snap.Slice(start, y)) - base
				color := p.Match
				if i == d.findCurrent {
					color = p.MatchNow
				}
				pt.Fill(ui.Rect{X: r.X + gutter + x0, Y: r.Y + 8 + g.top(line) + float32(row)*g.lineH - d.vscroll.Y, W: max(x1-x0, 2), H: g.lineH}, color, 2)
				fragments++
			}
		}
	}
}
