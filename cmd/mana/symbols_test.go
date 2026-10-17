package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/find"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSymbolNavigationUsesCurrentBufferAndWorkspace(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.go")
	os.WriteFile(path, []byte("package main\nfunc First() {}\nfunc 中文() {}\n"), 0600)
	q := make(chan func(), 2048)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	f := a.fileSpace()
	defer f.close()
	tt := ui.NewTester(a.view, 1280, 860)
	pump := func(until func() bool) {
		t.Helper()
		timer := time.NewTimer(8 * time.Second)
		defer timer.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-timer.C:
				t.Fatal("symbols timed out")
			}
		}
		tt.Frame()
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	if !a.runCommand("go.symbol") {
		t.Fatal("symbol command unavailable")
	}
	tt.Frame()
	pump(func() bool { return !a.quickSymbols.running && len(a.quickSymbols.items) == 2 })
	tt.Type("中文")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	d := f.active
	start, end := d.Selection()
	if a.quickOpen || d.Snapshot().Slice(start, end) != "中文" {
		t.Fatal("did not select Unicode declaration")
	}
	if e := d.ApplyEdits([]find.Edit{{Start: start, End: end, Text: "Renamed"}}, d.Version()); e != nil {
		t.Fatal(e)
	}
	a.runCommand("go.symbol")
	tt.Frame()
	pump(func() bool { return !a.quickSymbols.running && a.quickSymbols.version == d.Version() })
	if a.quickSymbols.names[1] != "Renamed" {
		t.Fatal("symbol cache ignored unsaved buffer")
	}
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "README.md"), []byte("# Heading\n```go\n# Hidden\n```\n"), 0600)
	a.closeQuick()
	a.project = other
	g := a.fileSpace()
	defer g.close()
	a.openFile(g, filepath.Join(other, "README.md"))
	pump(func() bool { return g.active != nil })
	a.runCommand("go.symbol")
	tt.Frame()
	pump(func() bool { return !a.quickSymbols.running && a.quickSymbols.doc == g.active })
	if len(a.quickSymbols.names) != 1 || a.quickSymbols.names[0] != "Heading" {
		t.Fatal("symbol cache crossed workspace or Markdown fence")
	}
}
