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

func TestHunkUIStageUnstageConfirmationAndGuards(t *testing.T) {
	testReviewOperations(t, "hunk")
}
func TestWholeFileUIStageUnstageConfirmationAndGuards(t *testing.T) {
	testReviewOperations(t, "file")
}
func TestWholeFileUIStageAllUnstageAllAndRevert(t *testing.T) {
	testReviewOperations(t, "all")
}
func testReviewOperations(t *testing.T, stageUnit string) {
	unit := stageUnit
	if unit == "all" {
		unit = "file"
	}
	root := t.TempDir()
	git := func(dir string, args ...string) string {
		t.Helper()
		b, e := workspace.Git(dir, args...)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	git(root, "init")
	git(root, "config", "user.name", "MANA test")
	git(root, "config", "user.email", "test@mana.local")
	git(root, "config", "core.autocrlf", "false")
	old := "package demo\n\nfunc Value() string {\n\treturn \"original\"\n}\n"
	os.WriteFile(filepath.Join(root, "hello.go"), []byte(old), 0644)
	git(root, "add", ".")
	git(root, "commit", "-m", "base")
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	v, e := store.Create(root, "Agent A")
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 1024)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &application{store: store, watchContext: ctx, dispatch: func(fn func()) { q <- fn }}
	s := a.addSession(v)
	a.selected = s
	a.project = root
	s.reviewSplit = true
	defer func() {
		if s.monitor != nil {
			s.monitor.Close()
		}
		for _, f := range a.files {
			f.close()
		}
	}()
	tt := ui.NewTester(a.view, 1600, 1100)
	pump := func(until func() bool) {
		t.Helper()
		timeout := time.After(10 * time.Second)
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-timeout:
				t.Fatalf("UI timeout: %s", a.status)
			}
		}
		tt.Frame()
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	changed := strings.ReplaceAll(old, "original", "agent output")
	os.WriteFile(filepath.Join(v.Dir, "hello.go"), []byte(changed), 0644)
	pump(func() bool { return s.reviewLayers != nil && strings.Contains(s.diff, "agent output") })
	click("Unstaged changes")
	pump(func() bool { return s.reviewModel != nil && !s.reviewLoading })
	if !tt.HasText("Stage "+stageUnit) || !tt.HasText("Revert "+unit) {
		t.Fatal("missing hunk controls")
	}
	if out := os.Getenv("MANA_HUNK_SCREENSHOT"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
	s.running = true
	tt.Frame()
	if a.hunkAllowed(s) {
		t.Fatal("running agent allowed")
	}
	s.running = false
	d, e := editor.Open(v.Dir, filepath.Join(v.Dir, "hello.go"), nil)
	if e != nil {
		t.Fatal(e)
	}
	space := a.fileSpace()
	space.docs = append(space.docs, d)
	space.active = d
	d.SetText("unsaved")
	if a.hunkAllowed(s) {
		t.Fatal("dirty document allowed")
	}
	d.Undo()
	if !a.hunkAllowed(s) {
		t.Fatal("clean document blocked")
	}
	tt.Frame()
	click("Stage " + stageUnit)
	if a.hunkBusyRoot != v.Dir {
		t.Fatal("buffers not locked during mutation")
	}
	pump(func() bool {
		return !a.busy && len(s.reviewLayers[workspace.StagedView]) == 1 && len(s.reviewLayers[workspace.UnstagedView]) == 0
	})
	if got := git(v.Dir, "show", ":hello.go"); got != changed {
		t.Fatal("UI did not stage")
	}
	click("Staged changes")
	pump(func() bool { return s.reviewModel != nil && !s.reviewLoading })
	click("Review layout")
	if err := tt.ChooseMenuItem("Unified diff"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	click("Unstage " + stageUnit)
	pump(func() bool {
		return !a.busy && len(s.reviewLayers[workspace.StagedView]) == 0 && len(s.reviewLayers[workspace.UnstagedView]) == 1
	})
	if got := git(v.Dir, "show", ":hello.go"); got != old {
		t.Fatal("UI did not unstage")
	}
	click("Unstaged changes")
	pump(func() bool { return s.reviewModel != nil && !s.reviewLoading })
	click("Revert " + unit)
	pump(func() bool { return !a.busy && a.hunkPreview != nil })
	click("Cancel " + unit + " revert")
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.go")); string(b) != changed {
		t.Fatal("cancel wrote disk")
	}
	click("Revert " + unit)
	pump(func() bool { return !a.busy && a.hunkPreview != nil })
	click("Confirm " + unit + " revert")
	pump(func() bool {
		return !a.busy && len(s.reviewLayers[workspace.UnstagedView]) == 0 && d.Text() == old && !d.Conflict
	})
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.go")); string(b) != old {
		t.Fatal("confirm did not revert")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "hello.go")); string(b) != old {
		t.Fatal("source changed")
	}
	if !s.hasBackup || a.hunkBusyRoot != "" {
		t.Fatal("checkpoint/lock state incorrect")
	}
}
