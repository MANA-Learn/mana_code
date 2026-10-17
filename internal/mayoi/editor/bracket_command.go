// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/editing.go goToBracket.
package editor

// goToBracket moves the caret to the bracket paired with the one beside
// it.
func goToBracket(d *editor) {
	snap := d.buf.Snapshot()
	caret := min(d.sel[1], snap.Len())
	at, pair, ok := matchBracket(snap, caret)
	if !ok {
		return
	}
	// To the same side of the pair as the caret is of the bracket.
	to := pair
	if caret > at {
		to = pair + 1
	}
	d.selectRange(to, to, false)
}
