// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/hunks.go.
// MANA adaptation: standalone package; exact hunk guards live in workspace.
package hunks

import (
	"mana/internal/mayoi/linediff"
	"strings"
)

// overlapping returns the hunks of hs whose lines of the new side meet
// those of any of want: the same changes, found again among hunks of
// texts read afresh.
func overlapping(hs, want []linediff.Hunk) []linediff.Hunk {
	var out []linediff.Hunk
	for _, x := range hs {
		for _, h := range want {
			over := x.B < h.B+h.BLen && h.B < x.B+x.BLen
			if x.BLen == 0 || h.BLen == 0 {
				over = x.B >= h.B && x.B <= h.B+h.BLen
			}
			if over {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

// inverted returns the hunks of a against b as hunks of b against a.
func inverted(hs []linediff.Hunk) []linediff.Hunk {
	out := make([]linediff.Hunk, len(hs))
	for i, h := range hs {
		out[i] = linediff.Hunk{A: h.B, ALen: h.BLen, B: h.A, BLen: h.ALen}
	}
	return out
}

// StageText adapts internal/git/git.go StageText from the same Mayoi commit.
func StageText(run func([]byte, ...string) ([]byte, error), rel, text string) error {
	mode := "100644"
	if out, err := run(nil, "ls-files", "-s", "--", rel); err == nil {
		if f := strings.Fields(string(out)); len(f) > 0 {
			mode = f[0]
		}
	}
	sha, err := run([]byte(text), "hash-object", "-w", "--stdin", "--path", rel)
	if err != nil {
		return err
	}
	_, err = run(nil, "update-index", "--add", "--cacheinfo", mode+","+strings.TrimSpace(string(sha))+","+rel)
	return err
}
