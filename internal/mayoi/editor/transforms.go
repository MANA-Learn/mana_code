// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/keymap.go transform helpers.
package editor

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// toCamelCase joins the words of s, apart by spaces, underscores and
// dashes, in camel case, leaving the first as it is, as VS Code does.
func toCamelCase(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == '-' || unicode.IsSpace(r) })
	if len(words) == 0 {
		return s
	}
	var b strings.Builder
	b.WriteString(words[0])
	for _, w := range words[1:] {
		r, n := utf8.DecodeRuneInString(w)
		b.WriteRune(unicode.ToUpper(r))
		b.WriteString(w[n:])
	}
	return b.String()
}

// camelCase writes the selection in camel case, or the word of the caret
// when nothing is selected.
func camelCase(d *editor) {
	snap := d.buf.Snapshot()
	lo, hi := min(d.sel[0], d.sel[1]), max(d.sel[0], d.sel[1])
	lo, hi = min(lo, snap.Len()), min(hi, snap.Len())
	if lo == hi {
		line := snap.LineAt(lo)
		s, e := snap.LineRange(line)
		text := []rune(snap.Slice(s, e))
		word := func(r rune) bool { return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r) }
		for lo > s && word(text[lo-1-s]) {
			lo--
		}
		for hi < e && word(text[hi-s]) {
			hi++
		}
	}
	text := snap.Slice(lo, hi)
	out := toCamelCase(text)
	if out == text {
		return
	}
	end := lo + utf8.RuneCountInString(out)
	d.edit([2]int{lo, end}, textEdit{lo, hi, out})
}

// sortLines sorts the lines of the selection, or of the document when
// nothing is selected, and selects them.
func sortLines(d *editor, descending bool) {
	snap := d.buf.Snapshot()
	first, last := 0, snap.LineCount()-1
	if d.sel[0] != d.sel[1] {
		first, last = lineSpan(snap, d.sel)
	}
	if last <= first {
		return
	}
	s, _ := snap.LineRange(first)
	_, e := snap.LineRange(last)
	lines := strings.Split(snap.Slice(s, e), "\n")
	sorted := slices.Clone(lines)
	slices.Sort(sorted)
	if descending {
		slices.Reverse(sorted)
	}
	if slices.Equal(sorted, lines) {
		return
	}
	d.edit([2]int{s, e}, textEdit{s, e, strings.Join(sorted, "\n")})
}
