package review

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCachedCompositionKeepsImportedRowsFoldsAndLayers(t *testing.T) {
	inputs := []Input{
		{Path: "same.txt", Layer: "Staged", Old: "a\nb\n", New: "a\nB\n", OldExists: true, NewExists: true},
		{Path: "same.txt", Layer: "Unstaged", Old: strings.Repeat("old\n", 80), New: strings.Repeat("old\n", 40) + "changed\n" + strings.Repeat("old\n", 39), OldExists: true, NewExists: true},
		{Path: "empty.txt", Layer: "Unstaged", NewExists: true},
		{Path: "deleted.txt", Layer: "Unstaged", Old: "gone", OldExists: true},
		{Path: "unloaded.txt", Layer: "Unstaged", Note: "Waiting for viewport"},
		{Path: "same.txt", Layer: "Unstaged", Old: "a", New: "another version", OldExists: true, NewExists: true},
	}
	var previous *Cache
	for _, full := range []bool{false, true, false} {
		for _, open := range []map[string]bool{nil, {FoldKey(inputs[1], 0): true}} {
			want := Build(inputs, full, open)
			got, next := BuildCached(inputs, full, open, previous)
			if !reflect.DeepEqual(got.Files, want.Files) || !reflect.DeepEqual(got.Split, want.Split) || !reflect.DeepEqual(got.Unified, want.Unified) {
				t.Fatal("cached composition changed imported diff semantics", full, open)
			}
			previous = next
		}
	}
}

func BenchmarkCachedViewportComposition(b *testing.B) {
	inputs := make([]Input, 1999)
	for i := range inputs {
		inputs[i] = Input{Path: fmt.Sprintf("many/f%04d.go", i), Layer: "Unstaged", Note: "Waiting for viewport…"}
	}
	for i := range 8 {
		inputs[i].Note = ""
		inputs[i].Old, inputs[i].New = "old\n", "new\n"
		inputs[i].OldExists, inputs[i].NewExists = true, true
	}
	_, cache := BuildCached(inputs, false, nil, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_, _ = BuildCached(inputs, false, nil, cache)
	}
}

func TestCachedBuildReusesUnchangedFilesAndKeepsPriorSnapshot(t *testing.T) {
	inputs := []Input{{Path: "one", Old: "a", New: "b", OldExists: true, NewExists: true}, {Path: "two", Old: "x", New: "y", OldExists: true, NewExists: true}}
	first, cache := BuildCached(inputs, false, nil, nil)
	changed := append([]Input(nil), inputs...)
	changed[1].New = "newer"
	second, next := BuildCached(changed, false, nil, cache)
	if cache.files[cacheKey{"", "one"}].model != next.files[cacheKey{"", "one"}].model {
		t.Fatal("unchanged file was recomputed")
	}
	if cache.files[cacheKey{"", "two"}].model == next.files[cacheKey{"", "two"}].model || first.Files[1].New != "y" || second.Files[1].New != "newer" || first.Key == second.Key {
		t.Fatal("updated file reused stale model or mutated prior snapshot")
	}
	third, _ := BuildCached(changed, false, nil, next)
	if third.Key != second.Key {
		t.Fatal("stable inputs changed selection identity")
	}
}
