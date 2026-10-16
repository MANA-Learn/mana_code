// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff:
// cmd/mayoi/editor.go (text-area lifecycle), editing.go (key routing).
// MANA adaptation: standalone view with extracted Vim engine; no SCM/sticky-scroll integration.
package editor

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/highlight"
	"runtime"
)

const lineHeight float32 = 21

func codeFont() string {
	switch runtime.GOOS {
	case "windows":
		return "Consolas"
	case "darwin":
		return "Menlo"
	default:
		return "DejaVu Sans Mono"
	}
}

func (d *Document) View(c *ui.Context) {
	d.vimEngine.services = c.Services()
	edited := d.buf.Version() != d.hist.snap.Version()
	d.observe()
	snap := d.buf.Snapshot()
	ui.ScrollHorizontal(c.Key("editor-horizontal")).Fill().TrackScroll(&d.hscroll).Background(ui.Hex("#111923")).Children(func() {
		area := ui.TextAreaBufferBase(c.Key(d.path), d.buf).Label("Editor "+d.name()).Font(codeFont()).FontSize(13).FixedLineHeight(lineHeight).TextColor(ui.Hex("#d9e2ef")).FillHeight().Padding(8, 24, 8, 58).NoWrap()
		area.ReadOnly(d.locked() || d.vimEnabled && d.vim.mode != vimInsert)
		area.HandleInput(func(ev ui.InputEvent) bool {
			if d.locked() {
				return false
			}
			if d.vimEnabled && d.vimEngine.vimKey(d.editor, ev) {
				return true
			}
			return d.key(ev)
		})
		if d.pending != nil {
			area.SetTextSelection(d.pending[0], d.pending[1])
			d.sel = *d.pending
			d.pending = nil
		}
		if !d.caretSeen {
			area.SetTextSelection(d.sel[0], d.sel[1])
			d.caretSeen = true
		}
		anchor, caret := area.TextAnchorCaret()
		if sel := [2]int{anchor, caret}; sel != d.sel {
			if !edited {
				d.hist.typing = false
			}
			d.sel = sel
		}
		if len(d.cmds) > 0 {
			cmds := d.cmds
			d.cmds = nil
			for _, cmd := range cmds {
				cmd(d.editor)
			}
			c.Invalidate()
		}
		if d.focusNext {
			d.focusNext = false
			d.vscroll.Focus(c)
		}
		// Mayoi binds the scroll after queued Vim commands update its position.
		area.TrackScroll(&d.vscroll)
		rect := d.hscroll.Bounds(c)
		d.vim.viewH = rect.H
		first := max(0, int(d.vscroll.Y/lineHeight)-1)
		last := min(snap.LineCount()-1, first+int(rect.H/lineHeight)+4)
		for i := first; i <= last; i++ {
			s, e := snap.LineRange(i)
			d.widest = max(d.widest, columns(snap.Slice(s, min(e, s+12000))))
		}
		area.Width(max(rect.W, 58+float32(d.widest)*8+24))
		if d.hl != nil {
			d.hl.Request(snap, first, last)
			var ranges []ui.TextRange
			for i := first; i <= last; i++ {
				s, e := snap.LineRange(i)
				text := snap.Slice(s, e)
				for _, token := range d.hl.Line(i, text) {
					ranges = append(ranges, ui.TextRange{Start: s + token.Start, End: s + token.End, Color: tokenColor(token.Kind)})
				}
			}
			area.TextRanges(ranges...)
		}
		area.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if d.vimEnabled && d.vim.mode != vimInsert && d.vscroll.Focused(c) {
				at := vimCursor(d.editor, snap)
				line := snap.LineAt(at)
				start, end := snap.LineRange(line)
				if at-start < 12000 {
					font := ui.Font{Family: codeFont(), Size: 13}
					x, _ := ui.ShapeText(snap.Slice(start, at), font, 0).Size()
					w := float32(8)
					if at < end {
						next, _ := ui.ShapeText(snap.Slice(start, at+1), font, 0).Size()
						w = max(next-x, 2)
					}
					p.Stroke(ui.Rect{X: r.X + 58 + x, Y: r.Y + 8 + float32(line)*lineHeight - d.vscroll.Y, W: w, H: lineHeight}, ui.Hex("#8fdfc4"), 0, 1)
				}
			}
			for i := first; i <= last; i++ {
				y := r.Y + 8 + float32(i)*lineHeight - d.vscroll.Y
				if y+lineHeight < r.Y || y > r.Y+r.H {
					continue
				}
				p.Text(r.X+8, y, fmt.Sprintf("%4d", i+1), 11, ui.Hex("#8795aa"))
			}
		})
	})
}
func (d *Document) key(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown {
		return false
	}
	var cmd func(*editor)
	switch m := ev.Mods; {
	case ev.Key == ui.KeyTab && (m == 0 || m == ui.Shift):
		cmd = func(e *editor) { tab(e, m == ui.Shift) }
	case ev.Key == ui.KeyEnter && m == 0:
		cmd = newline
	case ev.Key == ui.KeyZ && m == ui.Cmd:
		cmd = func(e *editor) { e.undo() }
	case ev.Key == ui.KeyZ && m == ui.Cmd|ui.Shift, ev.Key == ui.KeyY && m == ui.Ctrl:
		cmd = func(e *editor) { e.redo() }
	case ev.Key == ui.KeySlash && m == ui.Cmd:
		cmd = toggleComment
	case (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown) && (m == ui.Alt || m == ui.Alt|ui.Shift):
		down := ev.Key == ui.KeyDown
		if m&ui.Shift != 0 {
			cmd = func(e *editor) { copyLines(e, down) }
		} else {
			cmd = func(e *editor) { moveLines(e, down) }
		}
	case ev.Key == ui.KeyHome && (m == 0 || m == ui.Shift):
		cmd = func(e *editor) { home(e, m == ui.Shift) }
	default:
		return false
	}
	d.cmds = append(d.cmds, cmd)
	return true
}
func tokenColor(k highlight.Kind) ui.Color {
	switch k {
	case highlight.Keyword, highlight.Type:
		return ui.Hex("#bb9af7")
	case highlight.String:
		return ui.Hex("#9ece6a")
	case highlight.Number, highlight.Constant:
		return ui.Hex("#e0af68")
	case highlight.Comment:
		return ui.Hex("#73849a")
	case highlight.Function, highlight.Builtin:
		return ui.Hex("#7aa2f7")
	default:
		return ui.Hex("#d9e2ef")
	}
}
