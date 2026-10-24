// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/hunks.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Views share changes and undo;
// only the application may publish an index.
package editor

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/theme"
	"strings"
)

func (d *Document) RefreshChanges(post func(func())) {
	if !d.ViewClosed() && !d.Untitled() {
		d.changes.Refresh(d.path, d.Snapshot(), post)
	}
}
func (d *Document) InvalidateChanges()       { d.changes.HeadMoved() }
func (d *Document) ChangeRepository() string { return d.changes.Root }
func (d *Document) ChangeGitDir() string     { return d.changes.Dir }
func (d *Document) CloseChange()             { d.peekChange = nil }
func (d *Document) Changes() ([]string, []linediff.Hunk, uint64) {
	if d.ViewClosed() || d.changes.Version != d.Version() {
		return nil, nil, d.Version()
	}
	return d.changes.Base(), d.changes.Hunks, d.changes.Version
}
func (d *Document) SetStageChangeAction(run func(*Document, linediff.Hunk), allowed func(*Document) bool) {
	d.onStageChange, d.stageChangeAllowed = run, allowed
}

func hunkAt(hunks []linediff.Hunk, line, n int) int {
	for i, h := range hunks {
		if h.BLen > 0 && line >= h.B && line < h.B+h.BLen || h.BLen == 0 && (line == h.B || h.B >= n && line == n-1) {
			return i
		}
	}
	return -1
}
func (d *Document) CaretChange() (linediff.Hunk, bool) {
	_, hs, _ := d.Changes()
	s := d.Snapshot()
	line := s.LineAt(min(d.sel[1], s.Len()))
	if k := hunkAt(hs, line, s.LineCount()); k >= 0 {
		return hs[k], true
	}
	return linediff.Hunk{}, false
}
func (d *Document) StepChange(step int) bool {
	_, hs, _ := d.Changes()
	if len(hs) == 0 {
		return false
	}
	s := d.Snapshot()
	line := s.LineAt(min(d.sel[1], s.Len()))
	k := -1
	if step > 0 {
		for i, h := range hs {
			if h.B > line {
				k = i
				break
			}
		}
		if k < 0 {
			k = 0
		}
	} else {
		for i := len(hs) - 1; i >= 0; i-- {
			h := hs[i]
			if h.B+max(h.BLen, 1) <= line {
				k = i
				break
			}
		}
		if k < 0 {
			k = len(hs) - 1
		}
	}
	at, _ := s.LineRange(min(hs[k].B, s.LineCount()-1))
	d.Select(at, at)
	if d.peekChange != nil {
		p := hs[k].B
		d.peekChange = &p
	}
	return true
}
func (d *Document) PeekChange() bool {
	h, ok := d.CaretChange()
	if !ok {
		return false
	}
	return d.peekLine(h.B)
}
func (d *Document) peekLine(line int) bool {
	_, hs, _ := d.Changes()
	if hunkAt(hs, line, d.Snapshot().LineCount()) < 0 {
		return false
	}
	if d.peekChange != nil && *d.peekChange == line {
		d.peekChange = nil
	} else {
		p := line
		d.peekChange = &p
	}
	return true
}
func (d *Document) RevertChange(h linediff.Hunk) bool {
	if d.locked() {
		return false
	}
	base, hs, _ := d.Changes()
	valid := false
	for _, have := range hs {
		if h == have {
			valid = true
			break
		}
	}
	if !valid || base == nil || h.A+h.ALen > len(base) {
		return false
	}
	snap := d.Snapshot()
	n := snap.LineCount()
	old := strings.Join(base[h.A:h.A+h.ALen], "\n")
	var e textEdit
	switch {
	case h.BLen > 0 && h.ALen > 0:
		s, _ := snap.LineRange(h.B)
		_, end := snap.LineRange(h.B + h.BLen - 1)
		e = textEdit{s, end, old}
	case h.BLen > 0:
		s, _ := snap.LineRange(h.B)
		end := snap.Len()
		if h.B+h.BLen < n {
			end, _ = snap.LineRange(h.B + h.BLen)
		} else if h.B > 0 {
			_, s = snap.LineRange(h.B - 1)
		}
		e = textEdit{s, end, ""}
	case h.B < n:
		s, _ := snap.LineRange(h.B)
		e = textEdit{s, s, old + "\n"}
	default:
		e = textEdit{snap.Len(), snap.Len(), "\n" + old}
	}
	d.peekChange = nil
	d.edit([2]int{e.start, e.start}, e)
	d.Focus()
	return true
}

func (d *Document) changeWidgets(c *ui.Context, g geometry, first, last int, gutterW, viewW, viewH float32) {
	manaLocale := c.Locale()

	revision, version := d.changes.Revision, d.Version()
	current := func() bool { return d.Version() == version && d.changes.Revision == revision }
	base, hs, _ := d.Changes()
	if len(hs) == 0 {
		return
	}
	p := d.pal
	if p == nil {
		p = theme.For("", c.Theme().Dark)
	}
	snap := d.Snapshot()
	n := snap.LineCount()
	for _, h := range hs {
		line := min(h.B, n-1)
		end := min(max(h.B+max(h.BLen, 1), line+1), n)
		if line > last || end < first {
			continue
		}
		top := max(float32(len(d.sticky))*d.font.lineH, 8+g.top(line)-d.vscroll.Y)
		bottom := min(viewH, 8+g.top(end)-d.vscroll.Y)
		if bottom <= top {
			continue
		}
		b := ui.ButtonBase(c.Key(fmt.Sprintf("git-mark:%d", h.B))).Absolute().Left(gutterW-9).Top(top).Size(11, bottom-top).Label(fmt.Sprintf(localization.Label(manaLocale, "Git change line %d"), line+1)).Tooltip(localization.Label(manaLocale, "Show Change"))
		if b.Clicked() && current() {
			d.peekLine(h.B)
		}
	}
	if d.peekChange == nil {
		return
	}
	k := -1
	for i, h := range hs {
		if h.B == *d.peekChange {
			k = i
			break
		}
	}
	if k < 0 {
		d.peekChange = nil
		return
	}
	h := hs[k]
	if min(h.B, n-1) > last || h.B+max(h.BLen, 1) < first {
		return
	}
	y := 8 + g.top(min(h.B+h.BLen, n)) - d.vscroll.Y
	y = min(max(float32(0), y), max(float32(0), viewH-100-float32(min(h.ALen, 12))*d.font.lineH))
	ui.Column(c.Key("hunk-peek")).Absolute().Top(y+1).Left(gutterW-4).Width(max(float32(120), viewW-gutterW-16)).MaxHeight(max(float32(80), viewH-8)).Radius(6).Clip().Background(p.Chrome).Border(1, p.Border).Role(ui.RoleToolbar).Label(localization.Label(manaLocale, "Change")).Children(func() {
		ui.Row(c).Wrap().Gap(5).Padding(5).Children(func() {
			ui.Text(c, fmt.Sprintf(localization.Label(manaLocale, "Change %d of %d since HEAD"), k+1, len(hs))).FontSize(11).TextColor(p.Muted)
			if d.onStageChange != nil {
				ui.Button(c, localization.Label(manaLocale, "Stage Change")).Disabled(d.stageChangeAllowed != nil && !d.stageChangeAllowed(d)).OnClick(func() {
					if current() {
						d.onStageChange(d, h)
					}
				})
			}
			ui.Button(c, localization.Label(manaLocale, "Revert Change (buffer)")).Disabled(d.locked()).OnClick(func() {
				if current() {
					d.RevertChange(h)
				}
			})
			ui.Button(c, localization.Label(manaLocale, "Previous Change")).OnClick(func() { d.StepChange(-1) })
			ui.Button(c, localization.Label(manaLocale, "Next Change")).OnClick(func() { d.StepChange(1) })
			ui.Button(c, localization.Label(manaLocale, "Close Change")).OnClick(func() { d.peekChange = nil; d.Focus() })
		})
		if h.ALen > 0 && base != nil {
			ui.Scroll(c).MaxHeight(max(float32(24), viewH/2)).Children(func() {
				ui.Column(c).Padding(4, 10).Background(p.Removed.Alpha(.1)).Children(func() {
					for _, line := range base[h.A : h.A+min(h.ALen, 12)] {
						count := 0
						for at := range line {
							if count == 400 {
								line = line[:at] + "…"
								break
							}
							count++
						}
						ui.Text(c, line).Font(d.font.family).FontSize(d.font.size).FontWeight(d.font.weight).FontFeatures(d.font.featureList()...).SingleLine().TextColor(p.Text)
					}
					if h.ALen > 12 {
						ui.Text(c, fmt.Sprintf(localization.Label(manaLocale, "… %d more lines"), h.ALen-12)).FontSize(11).TextColor(p.Faint)
					}
				})
			})
		}
	})
}
