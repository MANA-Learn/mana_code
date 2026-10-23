// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// Whole-document edits still have the original undo/selection semantics. Only
// the buffer mutation is narrowed, so unchanged rope chunks remain shared by
// reload history instead of copying an entire file into every snapshot.
func replaceWholeText(b *ui.TextBuffer, text string) {
	old := b.String()
	start := 0
	for start < len(old) && start < len(text) && old[start] == text[start] {
		start++
	}
	for start > 0 && start < len(old) && !utf8.RuneStart(old[start]) {
		start--
	}
	// Both cuts must be at rune boundaries: two different Unicode runes can
	// share leading or trailing UTF-8 bytes. Invalid UTF-8 is retained too.
	for start > 0 && start < len(text) && !utf8.RuneStart(text[start]) {
		start--
	}
	end, newEnd := len(old), len(text)
	for end > start && newEnd > start && old[end-1] == text[newEnd-1] {
		end--
		newEnd--
	}
	for end < len(old) && newEnd < len(text) && (!utf8.RuneStart(old[end]) || !utf8.RuneStart(text[newEnd])) {
		end++
		newEnd++
	}
	b.Replace(utf8.RuneCountInString(old[:start]), utf8.RuneCountInString(old[:end]), text[start:newEnd])
}
