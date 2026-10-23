package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/find"
)

func TestFileOperationsPreserveBuffersAndProtectWorkspace(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, "draft.txt")
	if e := os.WriteFile(old, []byte("original\n"), 0600); e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 2048)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	f := a.fileSpace()
	defer f.close()
	tt := ui.NewTester(a.view, 1280, 860)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(8 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("file operation timed out: " + a.status)
			}
		}
		tt.Frame()
	}
	a.openFile(f, old)
	pump(func() bool { return f.active != nil })
	d := f.active
	if e := d.ApplyEdits([]find.Edit{{Start: 0, End: 8, Text: "unsaved"}}, d.Version()); e != nil {
		t.Fatal(e)
	}
	edited := d.Text()
	run := func(action, path, value string) *filePrompt {
		t.Helper()
		p := &filePrompt{workspace: f, action: action, path: path, value: value, doc: d}
		a.filePrompt = p
		a.runFileAction(p)
		pump(func() bool { return !a.busy })
		return p
	}
	p := run("Rename", old, "nested/renamed.txt")
	// Rename follows the upstream behavior: destination parent must exist.
	if p.err == "" {
		t.Fatal("rename unexpectedly created missing parents")
	}
	p = run("New folder", "", "nested")
	if p.err != "" {
		t.Fatal(p.err)
	}
	p = run("Rename", old, "nested/renamed.txt")
	if p.err != "" {
		t.Fatal(p.err)
	}
	renamed := filepath.Join(root, "nested", "renamed.txt")
	if d.Path() != renamed || d.Text() != edited || !d.Dirty() {
		t.Fatal("rename lost dirty buffer or path")
	}
	if data, _ := os.ReadFile(renamed); string(data) != "original\n" {
		t.Fatal("rename wrote dirty contents")
	}
	if !d.Undo() || d.Text() != "original\n" {
		t.Fatal("rename lost undo history")
	}
	if !d.Redo() || d.Text() != edited {
		t.Fatal("rename lost redo history")
	}
	p = run("Delete", renamed, "")
	if !strings.Contains(p.err, "buffers") {
		t.Fatal("delete accepted dirty document", p.err)
	}
	p = run("Save as", renamed, "copy.txt")
	if p.err != "" {
		t.Fatal(p.err)
	}
	if d.Dirty() || d.Path() != filepath.Join(root, "copy.txt") {
		t.Fatal("Save as did not relocate and mark saved")
	}
	if data, _ := os.ReadFile(d.Path()); string(data) != edited {
		t.Fatal("Save as lost content")
	}
	if data, _ := os.ReadFile(renamed); string(data) != "original\n" {
		t.Fatal("Save as modified source")
	}
	p = run("Save as", d.Path(), "nested/renamed.txt")
	if p.err != "" || p.overwrite == nil {
		t.Fatal("Save as did not require replacement confirmation", p.err)
	}
	if data, _ := os.ReadFile(renamed); string(data) != "original\n" {
		t.Fatal("Save as wrote before replacement confirmation")
	}
	for _, name := range []string{"../escape.txt", ".git/config"} {
		p = run("New file", "", name)
		if p.err == "" {
			t.Fatal("unsafe path accepted", name)
		}
	}
	trash := filepath.Join(t.TempDir(), "trashed.txt")
	a.trashFile = func(path string) error { return os.Rename(path, trash) }
	p = run("Delete", d.Path(), "")
	if p.err != "" {
		t.Fatal(p.err)
	}
	if len(f.docs) != 0 {
		t.Fatal("deleted clean document stayed open")
	}
	if data, _ := os.ReadFile(trash); string(data) != edited {
		t.Fatal("trash lost file contents")
	}
}
