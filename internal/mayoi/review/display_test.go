package review

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDisplayWidthTracksAllFilesAndCachedReplacement(t *testing.T) {
	inputs := []Input{
		{Path: "first", Old: "short\n", New: "changed\n", OldExists: true, NewExists: true},
		{Path: "later", Old: "short\n", New: strings.Repeat("中", 300) + "\tEND\n", OldExists: true, NewExists: true},
	}
	m, cache := BuildCached(inputs, false, nil, nil)
	if m.DisplayColumns < 607 {
		t.Fatal("offscreen Unicode/tab line missing from width", m.DisplayColumns)
	}
	inputs[1].New = "tiny\n"
	next, _ := BuildCached(inputs, false, nil, cache)
	if next.DisplayColumns != len("changed") || m.DisplayColumns < 607 {
		t.Fatal("replacement retained stale width or mutated old model", next.DisplayColumns, m.DisplayColumns)
	}
	for _, line := range []string{strings.Repeat("中", 2000), strings.Repeat("\t", 1<<20)} {
		shown := DisplayLine(line)
		if len(shown) > 2003 || !utf8.ValidString(shown) || !strings.HasSuffix(shown, "…") {
			t.Fatal("display exceeded shaping budget", len(shown))
		}
	}
}
