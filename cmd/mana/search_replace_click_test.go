package main

import (
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/search"
)

func TestClosedSearchMatchReplaceClickDoesNotOpenOrOverwriteBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	closed := filepath.Join(f.root, "closed.txt")
	if err := os.WriteFile(closed, []byte("needle"), 0600); err != nil {
		t.Fatal(err)
	}
	d.SetText("needle")
	a.openReplaceInFiles()
	f.search.options = search.Options{Query: "needle", MatchCase: true, Preview: true}
	f.search.with = "thread"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	if err := tt.Click("Replace match: closed.txt:1:1"); err != nil {
		t.Fatal(err)
	}
	if p := f.search.replacePrompt; p == nil || p.closed != 1 || p.only != 0 || len(f.opening) != 0 || len(f.docs) != 1 {
		t.Fatal("replace click also opened the row", p, a.status, len(f.opening), len(f.docs))
	}
	if err := tt.Click("Confirm replacement"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && !f.search.running && f.search.result.Count == 1 })
	data, _ := os.ReadFile(closed)
	if string(data) != "thread" || d.Text() != "needle" || !d.Dirty() {
		t.Fatal("single closed-file click crossed buffer ownership", string(data), d.Text())
	}
}
