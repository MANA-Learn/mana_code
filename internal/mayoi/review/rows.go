// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/diffrows.go (lineRows and foldRows).
// MANA adaptation: standalone review model; simplified hunk headers.
package review

import (
	"mana/internal/mayoi/linediff"
)

// rowKind is what a row of a diff shows.
type rowKind uint8

const (
	rowLine    rowKind = iota // a line of each side, or of one
	rowGap                    // unchanged lines folded away
	rowHunk                   // the header of a run of changes and the lines around them
	rowSection                // the header of the changes staged, or those not
	rowFile                   // the header of a file
	rowNote                   // why the lines of a file do not show
	rowSpace                  // the room between two files
	rowCommit                 // the message of the commit a diff shows
	rowComment                // the card of a note, n of the review's
)

// diffRow is a row of a diff as it shows, of file, one of the diff's.
//
// A line row has a line of each side, -1 where a side has none, and the
// hunk it is part of, -1 for lines unchanged. In the unified layout it
// has one side when it changed, and peer is the line of the other side
// it was modified from, or into, -1 for none.
//
// gap is the key of the gap a gap row folds, or that a line row shows as
// it opened, -1 for none, and n the lines the gap folds, or for the card
// of a note, the note's number, as review.noteAt takes it. label is what a
// header or a note says, and h how many lines tall the row is, as its
// line wraps.
type diffRow struct {
	kind                      rowKind
	file                      int
	old, new, hunk, peer, gap int
	n, h                      int
	label                     string
}

// lineRow is the row of a line of each side.
func lineRow(old, new, hunk, peer int) diffRow {
	return diffRow{kind: rowLine, old: old, new: new, hunk: hunk, peer: peer, gap: -1, h: 1}
}

// between reports whether a row is one the keys pass over: the room
// between files, or a header of more than one.
func (r *diffRow) between() bool {
	return r.kind == rowSpace || r.kind == rowSection || r.kind == rowCommit
}

// changed reports whether a row is a line changed.
func (r *diffRow) changed() bool { return r.kind == rowLine && r.hunk >= 0 }

// lineRows lays out every line of two sides and the hunks between them:
// in one column, the lines of each hunk removed before those added, and
// side by side, the lines of a hunk across from each other.
func lineRows(old, new []string, hunks []linediff.Hunk) (unified, pairs []diffRow) {
	unified = make([]diffRow, 0, max(len(old), len(new)))
	pairs = make([]diffRow, 0, max(len(old), len(new)))
	i, j := 0, 0
	same := func(to int) {
		for ; i < to; i, j = i+1, j+1 {
			r := lineRow(i, j, -1, -1)
			unified, pairs = append(unified, r), append(pairs, r)
		}
	}
	for k, h := range hunks {
		same(h.A)
		m := min(h.ALen, h.BLen)
		for n := range h.ALen {
			peer := -1
			if n < m {
				peer = h.B + n
			}
			unified = append(unified, lineRow(h.A+n, -1, k, peer))
		}
		for n := range h.BLen {
			peer := -1
			if n < m {
				peer = h.A + n
			}
			unified = append(unified, lineRow(-1, h.B+n, k, peer))
		}
		for n := range max(h.ALen, h.BLen) {
			r := lineRow(-1, -1, k, -1)
			if n < h.ALen {
				r.old = h.A + n
			}
			if n < h.BLen {
				r.new = h.B + n
			}
			pairs = append(pairs, r)
		}
		i, j = h.A+h.ALen, h.B+h.BLen
	}
	same(len(old))
	return unified, pairs
}

// diffContext is how many unchanged lines show on each side of a change.
const diffContext = 3

// span is a run of rows, from up to to.
type span struct{ from, to int }

// foldRows adds the rows of file f, number file of the diff, to out, from
// all its line rows of the layout shown: the unchanged lines more than
// diffContext from a change folded into a gap, unless the gap is open,
// and a header before each run of changes and the lines around them.
// With full set, every line shows, and no header.
func foldRows(out []diffRow, f *diffFile, file int, all []diffRow, full bool) []diffRow {
	if full {
		for _, r := range all {
			r.file = file
			out = append(out, r)
		}
		return out
	}
	// How many lines of each side come before each row.
	oldAt, newAt := make([]int, len(all)+1), make([]int, len(all)+1)
	for i, r := range all {
		oldAt[i+1], newAt[i+1] = oldAt[i], newAt[i]
		if r.old >= 0 {
			oldAt[i+1]++
		}
		if r.new >= 0 {
			newAt[i+1]++
		}
	}
	// The runs of unchanged lines that fold, and those open.
	var folds, opens []span
	for i := 0; i < len(all); {
		if all[i].hunk >= 0 {
			i++
			continue
		}
		j := i
		for j < len(all) && all[j].hunk < 0 {
			j++
		}
		from, to := i, j
		if i > 0 {
			from += diffContext
		}
		if j < len(all) {
			to -= diffContext
		}
		if to-from >= 2 {
			if f.open[newAt[from]] {
				opens = append(opens, span{from, to})
			} else {
				folds = append(folds, span{from, to})
			}
		}
		i = j
	}
	section := func(from, to int) {
		if from >= to {
			return
		}
		changes := false
		for _, r := range all[from:to] {
			changes = changes || r.hunk >= 0
		}
		if changes {
			out = append(out, diffRow{kind: rowHunk, file: file, old: -1, new: -1, hunk: -1, peer: -1, gap: -1, h: 1,
				label: hunkHeader(f, oldAt[from], oldAt[to]-oldAt[from], newAt[from], newAt[to]-newAt[from])})
		}
		for i := from; i < to; i++ {
			r := all[i]
			r.file = file
			for _, o := range opens {
				if i >= o.from && i < o.to {
					r.gap = newAt[o.from]
				}
			}
			out = append(out, r)
		}
	}
	at := 0
	for _, g := range folds {
		section(at, g.from)
		out = append(out, diffRow{kind: rowGap, file: file, old: all[g.from].old, new: all[g.from].new, hunk: -1, peer: -1,
			gap: newAt[g.from], n: g.to - g.from, h: 1})
		at = g.to
	}
	section(at, len(all))
	return out
}
