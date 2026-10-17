package main

import (
	"fmt"
	"mana/internal/mayoi/review"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDiffWordsCacheSharesSidesAndBoundsMemory(t *testing.T) {
	file := review.File{Input: review.Input{Path: "code.go"}, OldLines: []string{"\t中文 old"}, NewLines: []string{"\t中文 new"}}
	var cache diffWordCache
	value := cache.pair(file, 0, 0)
	if value.oldText != "    中文 old" || value.newText != "    中文 new" || len(value.oldSpans) == 0 || len(value.newSpans) == 0 {
		t.Fatal("word spans lost tab/Unicode alignment", value)
	}
	if allocs := testing.AllocsPerRun(100, func() { cache.pair(file, 0, 0) }); allocs != 0 {
		t.Fatal("cached word diff allocates every frame", allocs)
	}
	file.Layer = "Unstaged"
	file.OldLines = []string{"different old"}
	file.NewLines = []string{"different new"}
	other := cache.pair(file, 0, 0)
	if other.oldText == value.oldText || len(cache.values) != 2 {
		t.Fatal("same file in another Git layer reused wrong word spans")
	}
	for i := range maxDiffWordPairs + 10 {
		file.Path = fmt.Sprint(i)
		cache.pair(file, 0, 0)
	}
	if len(cache.values) > maxDiffWordPairs {
		t.Fatal("word cache grows without bound")
	}
	line := shownDiffLine(strings.Repeat("\t", 1<<20) + "中文")
	if len(line) > 2003 || !utf8.ValidString(line) || !strings.HasSuffix(line, "…") {
		t.Fatal("long-line decoration exceeds bounded shaping input", len(line))
	}
}

func BenchmarkCachedDiffWords(b *testing.B) {
	file := review.File{Input: review.Input{Path: "code.go"}, OldLines: []string{strings.Repeat("old word ", 200)}, NewLines: []string{strings.Repeat("new word ", 200)}}
	var cache diffWordCache
	cache.pair(file, 0, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		cache.pair(file, 0, 0)
	}
}
