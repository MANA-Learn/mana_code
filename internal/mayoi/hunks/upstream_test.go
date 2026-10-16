// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/scm_unit_test.go.
// MANA adaptation: standalone package and local hunk constructor.
package hunks

import (
	"mana/internal/mayoi/linediff"
	"slices"
	"strings"
	"testing"
)

func hunk(a, n, b, m int) linediff.Hunk { return linediff.Hunk{A: a, ALen: n, B: b, BLen: m} }
func TestOverlappingAndInverted(t *testing.T) {
	hs := []linediff.Hunk{hunk(2, 1, 2, 1), hunk(10, 0, 10, 2), hunk(20, 3, 22, 0)}
	cases := []struct {
		want []linediff.Hunk
		got  []linediff.Hunk
	}{
		{[]linediff.Hunk{hunk(2, 1, 2, 1)}, []linediff.Hunk{hunk(2, 1, 2, 1)}},
		{[]linediff.Hunk{hunk(10, 0, 11, 1)}, []linediff.Hunk{hunk(10, 0, 10, 2)}}, // a line of an addition
		{[]linediff.Hunk{hunk(20, 3, 22, 0)}, []linediff.Hunk{hunk(20, 3, 22, 0)}}, // a removal
		{[]linediff.Hunk{hunk(5, 1, 5, 1)}, nil},
		{[]linediff.Hunk{hunk(2, 1, 2, 1), hunk(20, 3, 22, 0)}, []linediff.Hunk{hunk(2, 1, 2, 1), hunk(20, 3, 22, 0)}},
	}
	for _, c := range cases {
		if got := overlapping(hs, c.want); !slices.Equal(got, c.got) {
			t.Errorf("overlapping %v: %v, want %v", c.want, got, c.got)
		}
	}
	a := strings.Split("one\ntwo\nthree\nfour", "\n")
	b := strings.Split("one\n2\nthree\nfour\nfive", "\n")
	fwd := linediff.Hunks(a, b)
	if got := linediff.Apply(b, a, inverted(fwd)); !slices.Equal(got, a) {
		t.Errorf("inverted hunks give %q, want %q", got, a)
	}
}
