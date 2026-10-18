// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff:
// cmd/mayoi/editor.go (text-area lifecycle), editing.go (key routing).
// MANA adaptation: standalone Vim/review view and cached blame decoration;
// the application owns Git IO. Sticky-scroll integration continues separately.
package editor

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/highlight"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/theme"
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
	if d.ViewClosed() {
		return
	}
	if now := c.Now(); now != d.frameAt {
		d.frameAt = now
		d.frame++
	}
	if d.pinFrame != 0 && d.frame > d.pinFrame {
		d.pinFrame = 0
		d.vscroll.Y = d.pinY
	}
	if d.font.charW == 0 {
		d.Configure(d.style, nil)
	}
	p := d.pal
	if p == nil {
		p = theme.For("", c.Theme().Dark)
	}
	f := d.font
	lineHeight := f.lineH
	d.vimEngine.services = c.Services()
	edited := d.buf.Version() != d.hist.snap.Version()
	d.observe()
	snap := d.buf.Snapshot()
	gutterW := f.gutterWidth(snap.LineCount())
	if len(d.reviewHints) > 0 {
		gutterW += 16
	}
	g := geometry{lineH: lineHeight, n: snap.LineCount()}
	if d.style.WordWrap {
		g.lines = &d.lines
	}
	ui.ScrollHorizontal(c.Key("editor-horizontal")).Fill().TrackScroll(&d.hscroll).Background(p.Editor).Children(func() {
		area := ui.TextAreaBufferBase(c.Key(d.path), d.buf).Label("Editor "+d.name()).Font(f.family).FontSize(f.size).FontWeight(f.weight).FontFeatures(f.featureList()...).FixedLineHeight(lineHeight).TextColor(p.Text).FillHeight().Padding(8, 24, 8, gutterW)
		if id := area.ID(); d.areaID != id {
			d.areaID = id
			d.resync = true
		}
		if d.onAddReview != nil {
			area.ContextMenu(func(m *ui.Menu) {
				if m.Item("Add Review Comment").Chosen() {
					d.onAddReview()
				}
				m.Separator()
				m.EditItems()
			})
		}
		if d.style.WordWrap {
			area.Wrap().TrackLines(&d.lines)
		} else {
			area.NoWrap()
		}
		area.ReadOnly(d.locked() || d.vimEnabled && d.vim.mode != vimInsert || d.keysBlocked != nil && d.keysBlocked())
		if d.keyRoute != nil {
			area.HandleKeyFirst(func(ev ui.InputEvent) bool {
				if d.locked() {
					return false
				}
				d.takeTypingView()
				return d.keyRoute(d, ev)
			})
		}
		area.HandleInput(func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputText, ui.InputCompose, ui.InputKeyDown, ui.InputCommand, ui.InputPointerDown:
				d.takeTypingView()
			}
			if d.locked() {
				// The lock can change between frames. Consume editing events before
				// the TextArea's previous-frame ReadOnly state sees them.
				switch ev.Kind {
				case ui.InputText, ui.InputCompose, ui.InputKeyDown:
					return true
				case ui.InputCommand:
					return ev.Text != "copy" && ev.Text != "selectAll"
				}
				return false
			}
			if d.keyRoute != nil && d.keyRoute(d, ev) {
				return true
			}
			if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape && ev.Mods == 0 && d.peekChange != nil {
				d.peekChange = nil
				if d.vimEnabled {
					d.vimEngine.vimKey(d.editor, ev)
				}
				return true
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
			d.resync = false
			d.parked = -1
		}
		if !d.caretSeen {
			area.SetTextSelection(d.sel[0], d.sel[1])
			d.caretSeen = true
			d.resync = false
		}
		if d.resync {
			d.resync = false
			d.parked = -1
			view := d.hscroll.Bounds(c)
			top := 8 + g.top(snap.LineAt(min(d.sel[1], snap.Len())))
			if !d.vscroll.Focused(c) && view.H > 0 && (top < d.vscroll.Y || top+lineHeight > d.vscroll.Y+view.H) {
				d.parked, _ = snap.LineRange(g.at(d.vscroll.Y + view.H/2 - 8))
				area.SetTextSelection(d.parked, d.parked)
			} else {
				area.SetTextSelection(d.sel[0], d.sel[1])
				d.pinFrame, d.pinY = d.frame, d.vscroll.Y
			}
		}
		anchor, caret := area.TextAnchorCaret()
		if d.parked >= 0 {
			switch {
			case anchor != d.parked || caret != d.parked:
				d.parked = -1
			case d.vscroll.Focused(c):
				d.parked = -1
				area.SetTextSelection(d.sel[0], d.sel[1])
				d.pinFrame, d.pinY = d.frame, d.vscroll.Y
				anchor, caret = d.sel[0], d.sel[1]
			default:
				anchor, caret = d.sel[0], d.sel[1]
			}
		}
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
		first := max(0, g.at(max(0, d.vscroll.Y-8))-1)
		last := min(snap.LineCount()-1, g.at(max(0, d.vscroll.Y+rect.H-8))+4)
		for i := first; i <= last; i++ {
			s, e := snap.LineRange(i)
			d.widest = max(d.widest, columns(snap.Slice(s, min(e, s+12000))))
		}
		if d.style.WordWrap {
			area.Width(rect.W)
		} else {
			area.Width(max(rect.W, gutterW+float32(d.widest)*f.charW+24))
		}
		if d.hl != nil {
			d.hl.Request(snap, first, last)
			var ranges []ui.TextRange
			for i := first; i <= last; i++ {
				s, e := snap.LineRange(i)
				text := snap.Slice(s, e)
				for _, token := range d.hl.Line(i, text) {
					ranges = append(ranges, ui.TextRange{Start: s + token.Start, End: s + token.End, Color: p.Syntax[token.Kind]})
				}
			}
			area.TextRanges(ranges...)
		}
		palette := p
		caretLine := snap.LineAt(caret)
		blame, blameX := "", float32(0)
		if d.blameProvider != nil {
			show := !d.style.WordWrap && d.vscroll.Focused(c)
			for _, hint := range d.reviewHints {
				if hint.From <= caretLine && caretLine <= hint.To {
					show = false
					break
				}
			}
			blame = d.blameProvider(d, caretLine, snap.Version(), show)
			if blame != "" {
				s, e := snap.LineRange(caretLine)
				blameX = gutterW + f.width(snap.Slice(s, min(e, s+2000))) + 4*f.charW
			}
		}
		area.Draw(func(pt *ui.Painter, r ui.Rect) { d.paintFind(pt, r, g, snap, palette, first, last, gutterW) })
		area.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if blame != "" && caretLine >= first && caretLine <= last {
				span := ui.Span{Text: blame, Font: f.family, Size: f.size * .92, Color: palette.Faint}
				_, h := p.MeasureText(0, span)
				p.RichText(r.X+blameX, r.Y+8+g.top(caretLine)-d.vscroll.Y+(lineHeight-h)/2, 0, span)
			}
			if d.vimEnabled && d.vim.mode != vimInsert && d.vscroll.Focused(c) {
				at := vimCursor(d.editor, snap)
				line := snap.LineAt(at)
				start, end := snap.LineRange(line)
				if at-start < 12000 {
					font := f.font()
					row, startRow := 0, start
					if g.lines != nil {
						row = g.row(line, at-start)
						offsets := g.lines.Rows(line)
						if row < len(offsets) {
							startRow += offsets[row]
						}
					}
					x, _ := ui.ShapeText(snap.Slice(startRow, at), font, 0).Size()
					w := float32(8)
					if at < end {
						next, _ := ui.ShapeText(snap.Slice(startRow, at+1), font, 0).Size()
						w = max(next-x, 2)
					}
					p.Stroke(ui.Rect{X: r.X + gutterW + x, Y: r.Y + 8 + g.top(line) + float32(row)*lineHeight - d.vscroll.Y, W: w, H: lineHeight}, palette.Accent, 0, 1)
				}
			}
			p.Fill(ui.Rect{X: r.X + d.hscroll.X, Y: r.Y, W: gutterW, H: r.H}, palette.Editor, 0)
			for i := first; i <= last; i++ {
				y := r.Y + 8 + g.top(i) - d.vscroll.Y
				if y+lineHeight < r.Y || y > r.Y+r.H {
					continue
				}
				p.Text(r.X+d.hscroll.X+8, y, fmt.Sprintf("%4d", i+1), max(9, f.size-2), palette.Gutter)
				if d.changes.Version == snap.Version() && i < len(d.changes.Lines) {
					h := g.top(i+1) - g.top(i)
					x := r.X + d.hscroll.X + gutterW - 7
					switch d.changes.Lines[i] {
					case linediff.Added:
						p.Fill(ui.Rect{X: x, Y: y, W: 3, H: h}, palette.Added, 0)
					case linediff.Modified:
						p.Fill(ui.Rect{X: x, Y: y, W: 3, H: h}, palette.Modified, 0)
					case linediff.Deleted:
						p.Fill(ui.Rect{X: x, Y: y - 2.5, W: 7, H: 5}, palette.Removed, 2.5)
					case linediff.DeletedBelow:
						p.Fill(ui.Rect{X: x, Y: y + h - 2.5, W: 7, H: 5}, palette.Removed, 2.5)
					}
				}
			}
		})
		seen := map[int]bool{}
		for _, hint := range d.reviewHints {
			if hint.From < first || hint.From > last || seen[hint.From] {
				continue
			}
			seen[hint.From] = true
			y := 8 + g.top(hint.From) - d.vscroll.Y
			b := ui.ButtonBase(c.Key("review-hint:"+hint.ID)).Absolute().Left(gutterW-24).Top(y).Size(12, lineHeight).Label("Review comment marker " + hint.ID).Tooltip(hint.Text).Radius(3).Background(p.Accent.Alpha(.25))
			b.Children(func() { ui.Text(c, "•").TextColor(p.Accent).FontSize(12) })
			if b.Clicked() && d.onReviewHint != nil {
				d.onReviewHint(hint.ID)
			}
		}
		d.changeWidgets(c, g, first, last, gutterW, rect.W, rect.H)
	})
	if d.onViewChange != nil {
		state := d.ViewState()
		if state != d.lastLayout {
			d.lastLayout = state
			d.onViewChange()
		}
	}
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
