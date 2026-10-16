package hunks

import (
	"mana/internal/mayoi/linediff"
	"testing"
)

func TestApplySelectedInsertDeleteAndEOF(t *testing.T) {
	for _, tc := range []struct {
		name, old, new, partial string
		h                       linediff.Hunk
	}{
		{"insert", "a\nb\nc\n", "a\nNEW\nb\nc\n", "a\nNEW\nb\nc\n", linediff.Hunk{A: 1, B: 1, BLen: 1}},
		{"delete", "a\nb\nc\n", "a\nc\n", "a\nc\n", linediff.Hunk{A: 1, ALen: 1, B: 1}},
		{"append", "a\n", "a\nb\n", "a\nb\n", linediff.Hunk{A: 1, B: 1, BLen: 1}},
		{"no EOF newline", "a\nb", "A\nb", "A\nb", linediff.Hunk{A: 0, ALen: 1, B: 0, BLen: 1}},
		{"keep other hunk", "a\nb\nc\nd\ne\n", "A\nb\nc\nd\nE\n", "A\nb\nc\nd\ne\n", linediff.Hunk{A: 0, ALen: 1, B: 0, BLen: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, e := Apply(tc.old, tc.new, tc.h, false)
			if e != nil || got != tc.partial {
				t.Fatalf("forward %q, %v", got, e)
			}
			got, e = Apply(tc.old, tc.partial, tc.h, true)
			if e != nil || got != tc.old {
				t.Fatalf("reverse %q, %v", got, e)
			}
		})
	}
	if _, e := Apply("a\nb\n", "A\nb\n", linediff.Hunk{A: 0, ALen: 2, B: 0, BLen: 2}, false); e == nil {
		t.Fatal("changed overlapping hunk accepted")
	}
}
