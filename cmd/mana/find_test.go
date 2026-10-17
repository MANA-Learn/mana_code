package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Adapts Mayoi app_test.go TestFindAndReplace and editing_test.go
// TestReplaceAllUndoes to MANA's per-workspace documents and async worker.
func TestDocumentFindReplaceUndoAndScope(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.go")
	original := "package main\n// main main\nfunc main() {}\n"
	os.WriteFile(path, []byte(original), 0600)
	q := make(chan func(), 2048)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	f := a.fileSpace()
	defer f.close()
	// Keep all actions usable with both sidebars visible in a narrow window.
	tt := ui.NewTester(a.view, 960, 800)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(5 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("find timed out: " + a.status)
			}
		}
		tt.Frame()
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if !f.finder(d).open {
		t.Fatal("find shortcut did not reach editor pane")
	}
	tt.Type("main")
	s := f.finder(d)
	pump(func() bool { return !s.running && len(s.matches) == 4 })
	before := s.cur
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if s.cur != (before+1)%4 {
		t.Fatal("Enter did not advance match")
	}
	if e := tt.Click("Replace"); e != nil {
		t.Fatal(e)
	}
	if out := os.Getenv("MANA_FIND_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		file.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	s.with = "entry"
	if e := tt.Click("Replace all in document"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.busy && strings.Count(d.Text(), "entry") == 4 })
	if strings.Contains(d.Text(), "main") {
		t.Fatal("replace all missed matches")
	}
	if !d.Undo() || d.Text() != original {
		t.Fatal("replace all does not undo as one edit")
	}
	// A different root gets a different query and buffer.
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "main.go"), []byte("other main\n"), 0600)
	a.project = other
	g := a.fileSpace()
	defer g.close()
	a.openFile(g, filepath.Join(other, "main.go"))
	pump(func() bool { return g.active != nil })
	if g.finder(g.active).query != "" || g.active.Text() != "other main\n" {
		t.Fatal("find state crossed workspace boundary")
	}
	a.project = root
	s.regex, s.query, s.stale = true, "(", true
	tt.Frame()
	if s.err == "" || len(s.matches) != 0 {
		t.Fatal("invalid regex retained stale matches")
	}
	if data, _ := os.ReadFile(path); string(data) != original {
		t.Fatal("replace unexpectedly wrote to disk")
	}
}
