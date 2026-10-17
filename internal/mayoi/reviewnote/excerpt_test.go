package reviewnote

import (
	"mana/internal/mayoi/review"
	"slices"
	"strings"
	"testing"
)

func TestExcerptMixedRowsRemovedSideAndFoldedContext(t *testing.T) {
	m := review.Build([]review.Input{{Path: "a.go", Old: "first\nold one\nold two\nlast\n", New: "first\nnew one\nnew two\nlast\n", OldExists: true, NewExists: true}}, true, nil)
	rows := []review.Row{}
	for _, r := range m.Split {
		if r.Kind == "line" && r.Changed {
			rows = append(rows, r)
		}
	}
	n, e := Excerpt(m.Files[0], rows)
	if e != nil {
		t.Fatal(e)
	}
	if n.OldSide || n.From != 1 || n.To != 3 || !slices.Equal(n.Lines, []string{"new one", "new two"}) {
		t.Fatal("wrong new-side anchor", n)
	}
	for _, want := range []string{"-old one", "-old two", "+new one", "+new two"} {
		if !slices.Contains(n.Snippet, want) {
			t.Fatal("missing diff line", want, n.Snippet)
		}
	}
	m = review.Build([]review.Input{{Path: "a.go", Old: "first\nremove\nlast\n", New: "first\nlast\n", OldExists: true, NewExists: true}}, true, nil)
	rows = nil
	for _, r := range m.Unified {
		if r.Kind == "line" && r.New < 0 {
			rows = append(rows, r)
		}
	}
	n, e = Excerpt(m.Files[0], rows)
	if e != nil || !n.OldSide || n.From != 1 || n.To != 2 || !slices.Equal(n.Snippet, []string{"-remove"}) {
		t.Fatal("removed-only range", n, e)
	}
	m = review.Build([]review.Input{{Path: "a.go", Old: "a\nb\nc\nd\ne\nf\n", New: "a\nb\nc\nd\ne\nf\n", OldExists: true, NewExists: true}}, true, nil)
	n, e = Excerpt(m.Files[0], []review.Row{{Kind: "line", Old: 0, New: 0}, {Kind: "line", Old: 5, New: 5}})
	if e != nil || n.From != 0 || n.To != 6 || !slices.Equal(n.Snippet, []string{" a", "…", " f"}) {
		t.Fatal("folded excerpt lost omitted context", n, e)
	}
}

func TestExcerptRejectsLargeOrMissingSelection(t *testing.T) {
	m := review.Build([]review.Input{{Path: "a", Old: strings.Repeat("x", (1<<20)+1), OldExists: true}}, true, nil)
	f := m.Files[0]
	if _, e := Excerpt(f, nil); e == nil {
		t.Fatal("empty selection accepted")
	}
	if _, e := Excerpt(f, []review.Row{{Kind: "line", Old: 0, New: -1}}); e == nil {
		t.Fatal("large excerpt accepted")
	}
}
