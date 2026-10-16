package review

import (
	"fmt"
	"strings"
	"testing"
)

func TestAlignmentAndFoldExpansion(t *testing.T) {
	var b strings.Builder
	b.WriteString("package main\n\nfunc long() {\n")
	for i := range 100 {
		fmt.Fprintf(&b, "\tprintln(%d)\n", i)
	}
	b.WriteString("}\n")
	old := b.String()
	in := []Input{{Path: "long.go", Old: old, New: strings.Replace(old, "println(50)", "println(\"fifty\")", 1), OldExists: true, NewExists: true}}
	m := Build(in, false, nil)
	gaps := 0
	found := false
	for _, r := range m.Split {
		if r.Kind == "gap" {
			gaps++
		}
		if r.Changed {
			if r.Old != 53 || r.New != 53 {
				t.Fatalf("misaligned %+v", r)
			}
			found = true
		}
	}
	if gaps != 2 || !found || m.Split[1].N != 50 {
		t.Fatalf("folds %+v", m.Split)
	}
	expanded := Build(in, false, map[string]bool{"long.go\x000": true})
	if len(expanded.Split) <= len(m.Split) {
		t.Fatal("gap did not open")
	}
	full := Build(in, true, nil)
	if len(full.Split) != 105 {
		t.Fatalf("full rows %d", len(full.Split))
	}
}
func TestAddedDeletedUnequalAndNewline(t *testing.T) {
	in := []Input{{Path: "edit", Old: "a\nb\nc\n", New: "a\nB\nextra\nc", OldExists: true, NewExists: true}, {Path: "new", New: "new\n", NewExists: true}, {Path: "gone", Old: "old\n", OldExists: true}, {Path: "image", Note: "binary"}}
	m := Build(in, true, nil)
	if !m.Files[0].TrailingNewlineChanged {
		t.Fatal("newline difference lost")
	}
	seenAdd, seenDel := false, false
	for _, r := range m.Split {
		if r.Kind != "line" {
			continue
		}
		if r.File == 1 && r.Old == -1 && r.New == 0 {
			seenAdd = true
		}
		if r.File == 2 && r.Old == 0 && r.New == -1 {
			seenDel = true
		}
	}
	if !seenAdd || !seenDel {
		t.Fatal("added/deleted sides lost")
	}
}
