// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package linediff

import (
	"fmt"
	"slices"
	"testing"
)

func TestLargeSparseHunksKeepSelectionAndReverse(t *testing.T) {
	a := make([]string, 100_000)
	for i := range a {
		a[i] = fmt.Sprintf("line %d", i)
	}
	b := slices.Clone(a)
	b[500], b[50_000] = "x", "y"
	b = slices.Insert(b, 70_000, "new")
	want := []Hunk{{500, 1, 500, 1}, {50_000, 1, 50_000, 1}, {70_000, 0, 70_000, 1}}
	if got := Hunks(a, b); !slices.Equal(got, want) {
		t.Fatalf("hunks %v, want %v", got, want)
	}
	if got := Apply(a, b, want); !slices.Equal(got, b) {
		t.Fatal("all hunks failed to reproduce new text")
	}
	for i, h := range want {
		expected := slices.Clone(a)
		if h.ALen == 0 {
			expected = slices.Insert(expected, h.A, "new")
		} else {
			expected[h.A] = b[h.B]
		}
		if got := Apply(a, b, []Hunk{h}); !slices.Equal(got, expected) {
			t.Fatalf("selected hunk %d changed unrelated lines", i)
		}
	}
	reverse := Hunks(b, a)
	if got := Apply(b, a, reverse); !slices.Equal(got, a) {
		t.Fatal("reverse hunks did not restore original")
	}
	marks := Lines(a, b)
	if len(marks) != len(b) {
		t.Fatal("wrong mark count")
	}
	for i, mark := range marks {
		expected := Same
		if i == 500 || i == 50_000 {
			expected = Modified
		}
		if i == 70_000 {
			expected = Added
		}
		if mark != expected {
			t.Fatalf("line %d: mark %d, want %d", i, mark, expected)
		}
	}
}
