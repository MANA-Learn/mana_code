// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi diffrows.go clipLine and diffview.go's widest-line
// metadata. MANA retains its ellipsis/tab rendering and reserves two columns
// for non-ASCII runes, including native fallback fonts.
package review

import "strings"

// DisplayLine bounds shaping work without changing the underlying file text.
func DisplayLine(text string) string {
	cut := len(text) > 2000
	if cut {
		text = strings.ToValidUTF8(text[:2000], "")
	}
	text = strings.ReplaceAll(text, "\t", "    ")
	if len(text) > 2000 {
		text = strings.ToValidUTF8(text[:2000], "")
		cut = true
	}
	if cut {
		text += "…"
	}
	return text
}

func displayColumns(text string) int {
	n := 0
	for _, r := range DisplayLine(text) {
		n++
		if r > 127 {
			n++
		}
	}
	return n
}
