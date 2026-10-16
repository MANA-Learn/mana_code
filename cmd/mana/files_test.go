package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileWorkspaceUIAndIsolation(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "src"), 0755)
	os.WriteFile(filepath.Join(root, "src", "hello.go"), []byte("package hello\n"), 0644)
	second := t.TempDir()
	os.WriteFile(filepath.Join(second, "other.go"), []byte("package other\n"), 0644)
	q := make(chan func(), 256)
	a := &application{project: root, dispatch: func(f func()) { q <- f }}
	f := a.fileSpace()
	defer f.close()
	tt := ui.NewTester(a.view, 1440, 1000)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline:
				t.Fatal("UI timed out: " + a.status)
			}
		}
		tt.Frame()
	}
	pump(func() bool { return f.tree.Loaded(root) })
	f.outline.Open.Add(filepath.Join(root, "src"))
	tt.Frame()
	pump(func() bool { return f.tree.Loaded(filepath.Join(root, "src")) })
	if e := tt.Click("hello.go"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("package edited\n")
	a.project = second
	g := a.fileSpace()
	defer g.close()
	a.openFile(g, filepath.Join(second, "other.go"))
	pump(func() bool { return g.active != nil })
	a.project = root
	tt.Frame()
	if a.fileSpace().active != d || !d.Dirty() {
		t.Fatal("switching roots lost buffer")
	}
	a.selected = &sessionView{data: &workspace.Session{Dir: root}}
	a.prepare(false)
	if !strings.Contains(a.status, "Save or discard") {
		t.Fatal("rollback ignored unsaved buffer")
	}
	a.selected = nil
	tt.Key(ui.Cmd, ui.KeyS)
	pump(func() bool { return !d.Saving && !d.Dirty() })
	if d.Dirty() {
		t.Fatal("save failed: " + a.status)
	}
	b, _ := os.ReadFile(d.Path())
	if string(b) != "package edited\n" {
		t.Fatal("wrong root saved")
	}
	os.WriteFile(d.Path(), []byte("package agent\n"), 0644)
	pump(func() bool { return d.Text() == "package agent\n" })
	d.SetText("package local\n")
	os.WriteFile(d.Path(), []byte("package external\n"), 0644)
	pump(func() bool { return d.Conflict })
	if d.Text() != "package local\n" {
		t.Fatal("external write lost unsaved edits")
	}
	a.openQuick()
	pump(func() bool { return !f.indexing })
	tt.Frame()
	tt.Type("hlgo")
	tt.Key(0, ui.KeyEnter)
	pump(func() bool { return !a.quickOpen })
	if f.active != d {
		t.Fatal("quick open failed")
	}
	a.openQuick()
	tt.Frame()
	tt.Type(":1:3")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.quickOpen {
		t.Fatal("go to line did not close quick open")
	}
	a.closeFile(f, d)
	if f.pendingClose != d || !a.anyDirty() {
		t.Fatal("dirty close not guarded")
	}
	a.discardFile(f, d)
	if a.dirtyRoot(root) {
		t.Fatal("discard did not close buffer")
	}
}

// Opt-in actual application render for the README; normal tests do not write artifacts.
func TestFileViewScreenshot(t *testing.T) {
	out := os.Getenv("MANA_SCREENSHOT")
	if out == "" {
		t.Skip("set MANA_SCREENSHOT to render the current editor")
	}
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 256)
	a := &application{project: root, status: "Mayoi baseline · file tree, editing and quick open · session review preserved", dispatch: func(f func()) { q <- f }}
	a.addProject(root)
	f := a.fileSpace()
	defer f.close()
	f.outline.Open.Add(filepath.Join(root, "cmd"))
	f.outline.Open.Add(filepath.Join(root, "cmd", "mana"))
	a.openFile(f, filepath.Join(root, "cmd", "mana", "files.go"))
	tt := ui.NewTester(a.view, 1440, 1000)
	deadline := time.After(8 * time.Second)
	for f.active == nil || !f.tree.Loaded(filepath.Join(root, "cmd", "mana")) {
		select {
		case fn := <-q:
			fn()
			tt.Frame()
		case <-deadline:
			t.Fatal("render timed out")
		}
	}
	settled := time.After(250 * time.Millisecond)
renderWait:
	for {
		select {
		case fn := <-q:
			fn()
			tt.Frame()
		case <-settled:
			break renderWait
		}
	}
	tt.Frame()
	file, e := os.Create(out)
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	if e = png.Encode(file, tt.Image()); e != nil {
		t.Fatal(e)
	}
}
