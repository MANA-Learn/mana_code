// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/review_test.go TestRelocate/TestFormatReview
// at 119343b4458453c0a52f9bce8238fc5903cd9eff.
package reviewnote

import (
	"mana/internal/mayoi/settings"
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestRelocate(t *testing.T) {
	text := []string{"a", "b", "c", "d", "b", "c"}
	for _, c := range []struct {
		lines    []string
		from, at int
		ok       bool
	}{
		{[]string{"b", "c"}, 1, 1, true}, {[]string{"b", "c"}, 3, 4, true}, {[]string{"b", "c"}, 0, 1, true}, {[]string{"c", "d"}, 5, 2, true}, {[]string{"x"}, 2, 2, false}, {[]string{"c", "d", "b", "c", "e"}, 2, 2, false},
	} {
		if at, ok := Relocate(c.lines, text, c.from); at != c.at || ok != c.ok {
			t.Errorf("relocate(%v,%d)=%d,%v; want %d,%v", c.lines, c.from, at, ok, c.at, c.ok)
		}
	}
}
func TestFormatReview(t *testing.T) {
	rel := func(p string) string { return strings.TrimPrefix(p, "/repo/") }
	one := &Note{ReviewNote: settings.ReviewNote{Path: "/repo/a.go", From: 11, To: 13, Diff: true, Snippet: []string{"-x := 1", "+x := 2"}, Text: " Not here, the previous section. \n"}}
	if got, want := Format([]*Note{one}, rel), "a.go:12-13\n```diff\n-x := 1\n+x := 2\n```\nNot here, the previous section."; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
	two := &Note{ReviewNote: settings.ReviewNote{Path: "/repo/README.md", From: 0, To: 1, Snippet: []string{"```go"}, Text: "Fix the fence"}, Outdated: true}
	removed := &Note{ReviewNote: settings.ReviewNote{Path: "/elsewhere/b.go", Commit: "0123456789abcdef", OldSide: true, From: 4, To: 5, Diff: true, Snippet: []string{"-y"}}}
	got := Format([]*Note{one, two, removed}, rel)
	for _, want := range []string{"1. a.go:12-13\n", "\n\n2. README.md:1 (outdated: the lines have changed since)\n````md\n```go\n````\nFix the fence\n", "\n3. /elsewhere/b.go:5 (removed lines, numbered as before the change; in commit 0123456)\n```diff\n-y\n```"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	staged := &Note{ReviewNote: settings.ReviewNote{Path: "/repo/a.go", Staged: true, From: 2, To: 3, Snippet: []string{"z"}}}
	if got := staged.Ref(rel); got != "a.go:3 (staged)" {
		t.Fatal(got)
	}
}

func TestRelocateOutOfRangePersistedAnchorIsBounded(t *testing.T) {
	text := []string{"one", "two", "three"}
	if at, ok := Relocate([]string{"two"}, text, math.MaxInt); !ok || at != 1 {
		t.Fatal(at, ok)
	}
	if at, ok := Relocate([]string{"missing"}, text, math.MaxInt); ok || at != math.MaxInt {
		t.Fatal(at, ok)
	}
}

func BenchmarkRelocateRepeatedContext(b *testing.B) {
	text := make([]string, 30000)
	for i := range text {
		text[i] = "repeated generated line"
	}
	lines := make([]string, 1000)
	for i := range lines {
		lines[i] = "repeated generated line"
	}
	lines[len(lines)-1] = "changed last line"
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		Relocate(lines, text, 15000)
	}
}

func TestRelocateNearestMatchesBoundedReference(t *testing.T) {
	rng := rand.New(rand.NewSource(17))
	for range 3000 {
		text := make([]string, rng.Intn(40))
		for i := range text {
			text[i] = string(rune('a' + rng.Intn(3)))
		}
		lines := make([]string, 1+rng.Intn(8))
		for i := range lines {
			lines[i] = string(rune('a' + rng.Intn(3)))
		}
		from := rng.Intn(60) - 10
		best, dist := from, math.MaxInt
		found := false
		for at := 0; at+len(lines) <= len(text); at++ {
			match := true
			for j := range lines {
				if text[at+j] != lines[j] {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			d := at - from
			if d < 0 {
				d = -d
			}
			if d < dist {
				best, dist, found = at, d, true
			}
		}
		if at, ok := Relocate(lines, text, from); at != best || ok != found {
			t.Fatalf("from=%d, text=%q lines=%q: %d/%v, want %d/%v", from, text, lines, at, ok, best, found)
		}
	}
}
