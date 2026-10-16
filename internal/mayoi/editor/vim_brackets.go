// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/decorations.go.
// MANA adaptation: bracket helpers used by the extracted Vim engine.
package editor

import (
	"github.com/egoist/mygo/ui"
	"unicode/utf8"
)

const maxBracketScan = 40_000

var closers = map[rune]rune{'(': ')', '[': ']', '{': '}'}
var openers = map[rune]rune{')': '(', ']': '[', '}': '{'}

// matchBracket finds the bracket beside the caret, before it first, and its
// pair: the offsets of both.
func matchBracket(snap ui.TextSnapshot, caret int) (at, pair int, ok bool) {
	n := snap.Len()
	for _, i := range []int{caret - 1, caret} {
		if i < 0 || i >= n {
			continue
		}
		r, _ := utf8.DecodeRuneInString(snap.Slice(i, i+1))
		if c, open := closers[r]; open {
			end := min(n, i+1+maxBracketScan)
			text := snap.Slice(i+1, end)
			depth, off := 0, i+1
			for _, x := range text {
				switch x {
				case r:
					depth++
				case c:
					if depth == 0 {
						return i, off, true
					}
					depth--
				}
				off++
			}
			return 0, 0, false
		}
		if o, close := openers[r]; close {
			start := max(0, i-maxBracketScan)
			runes := []rune(snap.Slice(start, i))
			depth := 0
			for k := len(runes) - 1; k >= 0; k-- {
				switch runes[k] {
				case r:
					depth++
				case o:
					if depth == 0 {
						return i, start + k, true
					}
					depth--
				}
			}
			return 0, 0, false
		}
	}
	return 0, 0, false
}
