// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi review.go excerpt at
// 119343b4458453c0a52f9bce8238fc5903cd9eff using MANA's shared diff rows.
package reviewnote

import (
	"errors"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/settings"
	"slices"
)

func Excerpt(f review.File, rows []review.Row) (*Note, error) {
	olds, news := map[int]bool{}, map[int]bool{}
	for _, r := range rows {
		if r.Kind != "line" {
			continue
		}
		if r.Old >= len(f.OldLines) || r.New >= len(f.NewLines) {
			return nil, errors.New("selected diff versions changed; rebuild the review")
		}
		if r.Old >= 0 {
			olds[r.Old] = true
		}
		if r.New >= 0 {
			news[r.New] = true
		}
	}
	if len(olds)+len(news) == 0 {
		return nil, errors.New("choose code lines to comment on")
	}
	n := &Note{ReviewNote: settings.ReviewNote{Path: f.Path, Layer: f.Layer, Diff: true}}
	last := -1
	total := 0
	for k, r := range review.UnifiedLines(f) {
		if r.Old >= len(f.OldLines) || r.New >= len(f.NewLines) {
			return nil, errors.New("diff versions changed; rebuild the review")
		}
		if !(r.Old >= 0 && olds[r.Old] || r.New >= 0 && news[r.New]) {
			continue
		}
		if last >= 0 && k > last+1 {
			n.Snippet = append(n.Snippet, "…")
		}
		last = k
		var text string
		switch {
		case r.Old >= 0 && r.New >= 0:
			text = " " + f.NewLines[r.New]
		case r.New >= 0:
			text = "+" + f.NewLines[r.New]
		default:
			text = "-" + f.OldLines[r.Old]
		}
		total += len(text)
		if total > 1<<20 {
			return nil, errors.New("review excerpt exceeds 1 MiB")
		}
		n.Snippet = append(n.Snippet, text)
	}
	lines, set := f.NewLines, news
	if len(news) == 0 {
		lines, set, n.OldSide = f.OldLines, olds, true
	}
	n.From, n.To = len(lines), 0
	for line := range set {
		n.From, n.To = min(n.From, line), max(n.To, line+1)
	}
	if n.From >= n.To || n.To > len(lines) {
		return nil, errors.New("selected lines are no longer in the file")
	}
	if n.To-n.From > 20000 {
		return nil, errors.New("review selection exceeds 20,000 lines")
	}
	for _, line := range lines[n.From:n.To] {
		total += len(line)
		if total > 2<<20 {
			return nil, errors.New("review anchor exceeds size limit")
		}
	}
	n.Lines = slices.Clone(lines[n.From:n.To])
	return n, nil
}
