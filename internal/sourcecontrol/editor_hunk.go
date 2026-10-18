// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi cmd/mayoi/hunks.go stageHunk/overlapping at the UPSTREAM.md pin,
// adapted to MANA's alternate-index validation and durable undo record.
package sourcecontrol

import (
	"errors"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/linediff"
	"slices"
	"strings"
)

func (m *Manager) PreviewEditorHunk(r *git.Repo, scope, path, text string, crlf bool, base []string, h linediff.Hunk) (Plan, error) {
	var out Plan
	if r == nil {
		return out, errors.New("no Git repository")
	}
	if err := r.EnsureIdle(); err != nil {
		return out, err
	}
	if len(text) > 64<<20 {
		return out, errors.New("editor text exceeds 64 MiB")
	}
	p, err := inspect(r, Request{Scope: scope, Paths: []string{path}})
	if err != nil {
		return out, err
	}
	if err = r.CheckRegularIndexFile(path, 64<<20); err != nil {
		return out, err
	}
	head, ok, err := r.ReadBlob("HEAD", path, 64<<20)
	if err != nil {
		return out, err
	}
	if !ok {
		return out, errors.New("file has no HEAD version")
	}
	normal := func(s string) []string { return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") }
	if !slices.Equal(base, normal(string(head))) {
		return out, errors.New("HEAD changed since editor comparison")
	}
	work := normal(text)
	if !slices.Contains(linediff.Hunks(base, work), h) {
		return out, errors.New("editor hunk changed")
	}
	index, ok, err := r.ReadBlob("", path, 64<<20)
	if err != nil {
		return out, err
	}
	if !ok {
		return out, errors.New("file is not in the index")
	}
	lines := normal(string(index))
	// Project the selected HEAD range into the current index. Taking an entire
	// index-to-buffer hunk can silently erase an adjacent staged-only edit.
	indexed := linediff.Hunks(base, lines)
	position := func(pos int, end bool) (int, error) {
		delta := 0
		for _, x := range indexed {
			if x.ALen == 0 && x.A == pos {
				if h.ALen != 0 {
					return 0, errors.New("a staged insertion touches the selected hunk boundary; review the staged file first")
				}
				if end {
					return x.B + x.BLen, nil
				}
				return x.B, nil
			}
			if pos <= x.A {
				return pos + delta, nil
			}
			if pos >= x.A+x.ALen {
				delta += x.BLen - x.ALen
				continue
			}
			if x.ALen != x.BLen {
				return 0, errors.New("a staged replacement crosses the selected hunk boundary; review the staged file first")
			}
			return x.B + pos - x.A, nil
		}
		return pos + delta, nil
	}
	start, startErr := position(h.A, false)
	end, endErr := position(h.A+h.ALen, true)
	var selected []linediff.Hunk
	if startErr == nil && endErr == nil {
		if start < 0 || end < start || end > len(lines) {
			return out, errors.New("index hunk projection is invalid")
		}
		selected = []linediff.Hunk{{A: start, ALen: end - start, B: h.B, BLen: h.BLen}}
	} else {
		// Preserve Mayoi's combined-hunk action when boundaries cannot be split,
		// but require review of the entire proposed index change before writing.
		for _, x := range linediff.Hunks(lines, work) {
			over := x.B < h.B+h.BLen && h.B < x.B+x.BLen
			if x.BLen == 0 {
				over = x.B >= h.B && x.B <= h.B+h.BLen
			} else if h.BLen == 0 {
				over = h.B >= x.B && h.B <= x.B+x.BLen
			}
			if over {
				selected = append(selected, x)
			}
		}
		if len(selected) == 0 {
			return out, ErrNoMatchingChanges
		}
		p.editorExpanded = true
		p.editorBefore = strings.Join(lines, "\n")
	}
	merged := linediff.Apply(lines, work, selected)
	if slices.Equal(merged, lines) {
		return out, ErrNoMatchingChanges
	}
	sep := "\n"
	if crlf {
		sep = "\r\n"
	}
	target := strings.Join(merged, sep)
	if len(target) > 64<<20 {
		return out, errors.New("staged text exceeds 64 MiB")
	}
	p.text = &target
	return p, nil
}
