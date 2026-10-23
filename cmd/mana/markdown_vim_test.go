package main

import (
	"context"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/editor"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMarkdownVimWorkflowWithIsolatedSessions(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if _, e := workspace.Git(root, args...); e != nil {
			t.Fatal(e)
		}
	}
	git("init")
	git("config", "user.name", "MANA test")
	git("config", "user.email", "test@mana.local")
	git("config", "core.autocrlf", "false")
	original := "# Baseline\n\nA paragraph with **bold**, *italic* and `inline code`.\n\n- [x] Review changes\n- [ ] Run tests\n\n| Feature | State |\n| --- | --- |\n| Preview | Native |\n\n```go\nfunc Greeting() string { return \"Hello\" }\n```\n"
	os.WriteFile(filepath.Join(root, "README.md"), []byte(original), 0600)
	git("add", ".")
	git("commit", "-m", "base")
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	one, e := store.Create(root, "Agent A · Markdown")
	if e != nil {
		t.Fatal(e)
	}
	two, e := store.Create(root, "Agent B")
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 1024)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &application{store: store, watchContext: ctx, dispatch: func(fn func()) { q <- fn }, showFiles: true}
	x := a.addSession(one)
	y := a.addSession(two)
	a.selected = x
	a.project = root
	defer func() {
		for _, f := range a.files {
			f.close()
		}
		for _, s := range a.sessions {
			if s.monitor != nil {
				s.monitor.Close()
			}
		}
	}()
	tt := ui.NewTester(a.view, 1660, 1150)
	frame := func() {
		for range 3 {
			tt.Frame()
		}
	}
	pump := func(until func() bool) {
		t.Helper()
		timeout := time.After(12 * time.Second)
		for !until() {
			select {
			case fn := <-q:
				fn()
				frame()
			case <-timeout:
				t.Fatalf("UI timeout: %s", a.status)
			}
		}
		frame()
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
		frame()
	}
	f := a.fileSpace()
	a.openFile(f, filepath.Join(one.Dir, "README.md"))
	pump(func() bool { return f.active != nil })
	d := f.active
	click("Markdown preview")
	m := f.previews[d]
	pump(func() bool { return m.preview != nil && !m.running })
	click("Editor actions")
	if err := tt.ChooseMenuItem("Vim mode"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.vimEnabled })
	prefs, e := loadEditorPreferences(store.Root)
	if e != nil || !prefs.Vim {
		t.Fatal("Vim setting not persisted", e)
	}
	click("Editor README.md")
	d.Select(0, 0)
	frame()
	tt.Key(0, ui.KeyI)
	frame()
	tt.Type("# Live buffer\n\n")
	frame()
	tt.Key(0, ui.KeyEscape)
	frame()
	pump(func() bool {
		return m.preview != nil && strings.Contains(m.preview.Text(), "Live buffer") && !m.running
	})
	if !d.Dirty() || !strings.Contains(d.VimLabel(), "NORMAL") {
		t.Fatal("Vim insert/Esc state incorrect")
	}
	a.prepare(false)
	if !strings.Contains(a.status, "Save or discard") {
		t.Fatal("Vim dirty buffer bypassed rollback guard")
	}
	if out := os.Getenv("MANA_MARKDOWN_SCREENSHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		png.Encode(file, tt.Image())
		file.Close()
	}
	click("Save")
	pump(func() bool { return !d.Dirty() && !d.Saving && strings.Contains(x.diff, "Live buffer") })
	a.selectSession(y)
	g := a.fileSpace()
	a.openFile(g, filepath.Join(two.Dir, "README.md"))
	pump(func() bool { return g.active != nil })
	click("Markdown preview")
	n := g.previews[g.active]
	pump(func() bool { return n.preview != nil })
	if strings.Contains(n.preview.Text(), "Live buffer") || g.active.VimLabel() == "" {
		t.Fatal("preview/session isolation or global Vim preference failed")
	}
	a.selectSession(x)
	a.showFiles = true
	frame()
	if a.fileSpace().active != d || !m.enabled {
		t.Fatal("return lost buffer/preview")
	}
	os.WriteFile(d.Path(), []byte("# External update\n"), 0600)
	pump(func() bool {
		return d.Text() == "# External update\n" && strings.Contains(m.preview.Text(), "External update") && !m.running
	})
	d.SetText("# My unsaved text\n")
	frame()
	os.WriteFile(d.Path(), []byte("# Conflicting agent\n"), 0600)
	pump(func() bool { return d.Conflict && strings.Contains(m.preview.Text(), "My unsaved text") && !m.running })
	if a.hunkAllowed(x) {
		t.Fatal("Vim buffer bypassed hunk guard")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != original {
		t.Fatal("source changed")
	}
	if b, _ := os.ReadFile(filepath.Join(two.Dir, "README.md")); string(b) != original {
		t.Fatal("second session changed")
	}
}

func TestMarkdownDropsSupersededAndClosedResults(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "README.md")
	os.WriteFile(path, []byte("# Old\n"), 0600)
	d, e := editor.Open(root, path, func() {})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	q := make(chan func(), 32)
	a := &application{dispatch: func(fn func()) { q <- fn }}
	f := &fileWorkspace{root: root, docs: []*editor.Document{d}}
	m := a.markdownState(f, d)
	m.enabled = true
	a.followMarkdown(f, d, m)
	take := func() func() {
		t.Helper()
		select {
		case fn := <-q:
			return fn
		case <-time.After(5 * time.Second):
			t.Fatal("parse timeout")
			return nil
		}
	}
	old := take()
	d.SetText("# Latest\n")
	a.followMarkdown(f, d, m)
	old()
	if m.preview != nil {
		t.Fatal("obsolete parse published")
	}
	take()()
	if m.preview == nil || !strings.Contains(m.preview.Text(), "Latest") {
		t.Fatal("latest parse missing")
	}
	d.SetText("# Closed result\n")
	a.followMarkdown(f, d, m)
	timer := take()
	timer()
	result := take()
	m.cancel()
	delete(f.previews, d)
	f.docs = nil
	result()
	if strings.Contains(m.preview.Text(), "Closed result") {
		t.Fatal("closed result published")
	}
}
