// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/find.go replaceOne/replaceAll. MANA validates version and ranges.
package editor

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/find"
	"regexp"
	"unicode/utf8"
)

func (d *Document) Snapshot() ui.TextSnapshot { return d.buf.Snapshot() }
func (d *Document) Selection() (int, int)     { return min(d.sel[0], d.sel[1]), max(d.sel[0], d.sel[1]) }
func (d *Document) VimOwnsControlKeys() bool  { return d.vimEnabled && d.vim.mode != vimInsert }

func (d *Document) SelectKeepFocus(start, end int) {
	d.observe()
	d.hist.typing = false
	d.selectRange(start, end, true)
	d.sel = [2]int{start, end}
}
func (d *Document) SetFindMatches(matches [][2]int, current int, version uint64) {
	d.findMatches, d.findCurrent, d.findVersion = matches, current, version
}

func (d *Document) ReplaceMatches(re *regexp.Regexp, matches [][2]int, template string, version uint64) error {
	if d.Version() != version {
		return errors.New("document changed; refresh matches before replacing")
	}
	if re == nil || len(matches) == 0 {
		return nil
	}
	edits, e := find.Replacements(d.Snapshot(), re, matches, template)
	if e != nil {
		return e
	}
	return d.ApplyEdits(edits, version)
}
func (d *Document) ApplyEdits(edits []find.Edit, version uint64) error {
	if d.locked() {
		return errors.New("document is locked for a Git operation")
	}
	if d.Version() != version {
		return errors.New("document changed; refresh matches before replacing")
	}
	if len(edits) == 0 {
		return nil
	}
	n := d.buf.Len()
	previous := 0
	batch := make([]textEdit, 0, len(edits))
	for _, e := range edits {
		if e.Start < previous || e.End <= e.Start || e.End > n {
			return errors.New("invalid or overlapping replacement range")
		}
		batch = append(batch, textEdit{e.Start, e.End, e.Text})
		previous = e.End
	}
	selection := d.sel
	if len(batch) == 1 {
		at := batch[0].start + utf8.RuneCountInString(batch[0].text)
		selection = [2]int{at, at}
	}
	d.edit(selection, batch...)
	return nil
}
