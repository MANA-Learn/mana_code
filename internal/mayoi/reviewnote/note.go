// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extracted from Mayoi cmd/mayoi/review.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff: note identity, relocation,
// reference/fence/message formatting. MANA keeps persisted fields in settings.
package reviewnote

import (
	"cmp"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/settings"
	"path/filepath"
	"slices"
	"strings"
)

// ByPlace/StepIn come from Mayoi review.go's path/line navigation. Compare
// avoids subtracting potentially persisted extreme line numbers.
func ByPlace(x, y *Note) int {
	if c := strings.Compare(x.Path, y.Path); c != 0 {
		return c
	}
	return cmp.Compare(x.From, y.From)
}
func StepIn[T any](sorted []T, at T, step int, compare func(T, T) int) int {
	if len(sorted) == 0 {
		return -1
	}
	if step > 0 {
		for i, x := range sorted {
			if compare(x, at) > 0 {
				return i
			}
		}
		return 0
	}
	for i := len(sorted) - 1; i >= 0; i-- {
		if compare(sorted[i], at) < 0 {
			return i
		}
	}
	return len(sorted) - 1
}

type Note struct {
	settings.ReviewNote
	Outdated bool
	Version  uint64
}

func Restore(kept []settings.ReviewNote) []*Note {
	var out []*Note
	for _, k := range kept {
		if k.Path == "" || k.From < 0 || k.To <= k.From || k.To-k.From != len(k.Lines) || len(k.Lines) == 0 || strings.TrimSpace(k.Text) == "" {
			continue
		}
		k.Lines, k.Snippet = slices.Clone(k.Lines), slices.Clone(k.Snippet)
		out = append(out, &Note{ReviewNote: k, Version: ^uint64(0)})
	}
	return out
}
func (n *Note) Clone() *Note {
	c := *n
	c.Lines, c.Snippet = slices.Clone(n.Lines), slices.Clone(n.Snippet)
	return &c
}
func (n *Note) Same(o *Note) bool {
	return n.Path == o.Path && n.Commit == o.Commit && n.Staged == o.Staged && n.Layer == o.Layer && n.OldSide == o.OldSide && n.From == o.From && n.To == o.To
}

func Relocate(lines, text []string, from int) (int, bool) {
	return RelocateIn(lines, len(text), func(i int) string { return text[i] }, from)
}
func RelocateIn(lines []string, count int, line func(int) string, from int) (int, bool) {
	n := len(lines)
	if count < 0 {
		return from, false
	}
	at := func(i int) bool {
		if i < 0 || n > count || i > count-n {
			return false
		}
		for k, l := range lines {
			if line(i+k) != l {
				return false
			}
		}
		return true
	}
	if n == 0 || at(from) {
		return from, n > 0
	}
	hint := min(max(from, 0), count)
	if hint != from && at(hint) {
		return hint, true
	}
	if n > count {
		return from, false
	}
	// Keep Mayoi's nearest-match/tie order, but avoid checking the same long
	// repeated prefix at every line of generated code.
	prefix := make([]int, n)
	for i, j := 1, 0; i < n; i++ {
		for j > 0 && lines[i] != lines[j] {
			j = prefix[j-1]
		}
		if lines[i] == lines[j] {
			j++
		}
		prefix[i] = j
	}
	best := -1
	distance := func(i int) int {
		if i > hint {
			return i - hint
		}
		return hint - i
	}
	for i, j := 0, 0; i < count; i++ {
		value := line(i)
		for j > 0 && value != lines[j] {
			j = prefix[j-1]
		}
		if value == lines[j] {
			j++
		}
		if j == n {
			candidate := i + 1 - n
			if best < 0 || distance(candidate) < distance(best) || (distance(candidate) == distance(best) && candidate < best) {
				best = candidate
			}
			j = prefix[j-1]
		}
	}
	if best >= 0 {
		return best, true
	}
	return from, false
}
func (n *Note) Found(at int, ok bool) {
	n.Outdated = !ok
	if ok {
		n.From, n.To = at, at+len(n.Lines)
	}
}
func (n *Note) Follow(text []string) { n.Found(Relocate(n.Lines, text, n.From)) }
func (n *Note) Where() string {
	s := fmt.Sprintf("Line %d", n.From+1)
	if n.To-n.From > 1 {
		s = fmt.Sprintf("Lines %d–%d", n.From+1, n.To)
	}
	if n.OldSide {
		s += " (removed)"
	}
	return s
}
func (n *Note) Ref(rel func(string) string) string {
	at := fmt.Sprint(n.From + 1)
	if n.To-n.From > 1 {
		at += fmt.Sprintf("-%d", n.To)
	}
	s := rel(n.Path) + ":" + at
	var tags []string
	if n.OldSide {
		tags = append(tags, "removed lines, numbered as before the change")
	}
	switch {
	case n.Commit != "":
		tags = append(tags, "in commit "+git.ShortHash(n.Commit))
	case n.Staged:
		tags = append(tags, "staged")
	}
	if n.Outdated {
		tags = append(tags, "outdated: the lines have changed since")
	}
	if len(tags) > 0 {
		s += " (" + strings.Join(tags, "; ") + ")"
	}
	return s
}
func Fence(lines []string) string {
	most := 2
	for _, l := range lines {
		run := 0
		for _, r := range l {
			if r != '`' {
				run = 0
				continue
			}
			run++
			most = max(most, run)
		}
	}
	return strings.Repeat("`", most+1)
}
func Format(notes []*Note, rel func(string) string) string {
	var b strings.Builder
	for i, n := range notes {
		if i > 0 {
			b.WriteString("\n")
		}
		if len(notes) > 1 {
			fmt.Fprintf(&b, "%d. ", i+1)
		}
		b.WriteString(n.Ref(rel) + "\n")
		f := Fence(n.Snippet)
		lang := "diff"
		if !n.Diff {
			lang = strings.TrimPrefix(filepath.Ext(n.Path), ".")
		}
		b.WriteString(f + lang + "\n")
		for _, l := range n.Snippet {
			b.WriteString(l + "\n")
		}
		b.WriteString(f + "\n")
		if t := strings.TrimSpace(n.Text); t != "" {
			b.WriteString(t + "\n")
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}
