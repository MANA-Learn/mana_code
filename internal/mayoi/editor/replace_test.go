package editor

import (
	match "mana/internal/mayoi/find"
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceUndoUnicodeBoundaryAndVersion(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "text.txt")
	original := "猫🙂 cat catapult cat\r\n"
	os.WriteFile(p, []byte(original), 0600)
	d, e := Open(root, p, func() {})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	for _, tc := range []struct {
		pattern, with, want string
		regex               bool
	}{
		{"cat", "$1", "猫🙂 $1 $1apult $1\n", false},
		{`cat\B`, "dog", "猫🙂 cat dogapult cat\n", true},
		{`(cat)(apult)?`, "${1}-中文", "猫🙂 cat-中文 cat-中文 cat-中文\n", true},
	} {
		re, e := match.CompileQuery(tc.pattern, true, false, tc.regex)
		if e != nil {
			t.Fatal(e)
		}
		ranges := match.ScanMatches(re, d.Snapshot())
		version := d.Version()
		if e = d.ReplaceMatches(re, ranges, match.ReplaceTemplate(tc.with, tc.regex), version); e != nil {
			t.Fatal(e)
		}
		if d.Text() != tc.want {
			t.Fatalf("%s: %q", tc.pattern, d.Text())
		}
		if !d.Undo() || d.Text() != "猫🙂 cat catapult cat\n" {
			t.Fatal("replace all did not undo as one step")
		}
		if e = d.ReplaceMatches(re, ranges, "stale", version); e == nil {
			t.Fatal("stale version accepted")
		}
	}
	re, _ := match.CompileQuery("cat", true, false, false)
	ranges := match.ScanMatches(re, d.Snapshot())
	d.SetReadOnly(true)
	if e = d.ReplaceMatches(re, ranges, "lost", d.Version()); e == nil {
		t.Fatal("read-only hunk lock ignored")
	}
}
