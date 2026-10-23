// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package ui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func assertLineMemoCoordinates(t *testing.T, b *buffer, want string) {
	t.Helper()
	lines := strings.Split(want, "\n")
	// Repeat out of cache order, with more lines than the bounded memo can
	// retain. Expectations come from the source string, not rope queries.
	for _, reverse := range []bool{false, true, false} {
		order := make([]int, len(lines))
		for p := range order {
			order[p] = p
		}
		if reverse {
			for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
				order[i], order[j] = order[j], order[i]
			}
		}
		for _, p := range order {
			prefix := ""
			if p > 0 {
				prefix = strings.Join(lines[:p], "\n") + "\n"
			}
			if got := b.start(p); got != utf8.RuneCountInString(prefix) {
				t.Fatalf("line %d start %d, want %d", p, got, utf8.RuneCountInString(prefix))
			}
			next := prefix + lines[p]
			if p+1 < len(lines) {
				next += "\n"
			}
			r, off := b.next(p)
			if r != utf8.RuneCountInString(next) || off != len(next) {
				t.Fatalf("line %d next=(%d,%d), want=(%d,%d)", p, r, off, utf8.RuneCountInString(next), len(next))
			}
			if got := b.text(p); got != lines[p] {
				t.Fatalf("line %d text %q, want %q", p, got, lines[p])
			}
		}
	}
}

func TestManaIndexedLineCoordinatesSurviveEditsSnapshotsAndCopies(t *testing.T) {
	text := strings.Repeat("\t中文 🙂 abc مرحبا\r\n", 145) + "tail"
	var b buffer
	b.setSnapshot(NewTextBuffer(text).Snapshot())
	assertLineMemoCoordinates(t, &b, text)
	b.replace(0, 0, "prefix 中文🙂\n")
	text = "prefix 中文🙂\n" + text
	assertLineMemoCoordinates(t, &b, text)
	copy := b
	copy.replace(0, 0, "other 🙂\n")
	for range 3 {
		assertLineMemoCoordinates(t, &b, text)
		assertLineMemoCoordinates(t, &copy, "other 🙂\n"+text)
	}
	b.setSnapshot(NewTextBuffer("replacement\n中文🙂\n").Snapshot())
	assertLineMemoCoordinates(t, &b, "replacement\n中文🙂\n")
	assertLineMemoCoordinates(t, &copy, "other 🙂\n"+text)
	b.set("plain\n😀 text")
	assertLineMemoCoordinates(t, &b, "plain\n😀 text")
	b.setSnapshot(NewTextBuffer("").Snapshot())
	assertLineMemoCoordinates(t, &b, "")
	if r, off := b.next(0); r != 0 || off != 0 {
		t.Fatal("empty snapshot coordinates", r, off)
	}
}
