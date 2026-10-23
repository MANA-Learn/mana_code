package main

import (
	"context"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/changes"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/search"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReviewRejectsOldComparisonAfterLayoutSwitch(t *testing.T) {
	q := make(chan func(), 8)
	a := &application{dispatch: func(fn func()) { q <- fn }}
	s := a.addSession(&workspace.Session{ID: "a", Dir: "root"})
	s.reviewSplit = true
	s.watchGeneration = 1
	s.reviewInputs = []review.Input{{Path: "x", Old: "old\n", New: "obsolete\n", OldExists: true, NewExists: true}}
	a.buildReview(s)
	s.reviewSplit = false
	a.receiveDiff(s, 1, changes.Result{Diff: "new diff", Key: "new", Revision: 1, Review: []review.Input{{Path: "x", Old: "old\n", New: "latest\n", OldExists: true, NewExists: true}}})
	select {
	case fn := <-q:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("old comparison timed out")
	}
	if s.reviewModel != nil || s.reviewLoading {
		t.Fatal("old comparison survived or left loading stuck")
	}
	s.reviewSplit = true
	a.buildReview(s)
	select {
	case fn := <-q:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("new comparison timed out")
	}
	if s.reviewModel == nil || s.reviewModel.Files[0].New != "latest\n" {
		t.Fatal("latest comparison missing")
	}
}

func TestSearchAndSplitUIKeepSessionsAndLiveDiff(t *testing.T) {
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
	original := "package demo\n\nfunc Greeting() string {\n\treturn \"Hello from the original code\"\n}\n"
	os.WriteFile(filepath.Join(root, "hello.go"), []byte(original), 0644)
	git("add", ".")
	git("commit", "-m", "baseline")
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	one, e := store.Create(root, "Agent A · review")
	if e != nil {
		t.Fatal(e)
	}
	two, e := store.Create(root, "Agent B · independent")
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 1024)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &application{store: store, watchContext: ctx, dispatch: func(fn func()) { q <- fn }, status: "Automatic session diff · search includes unsaved buffers"}
	x := a.addSession(one)
	y := a.addSession(two)
	a.selected = x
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
	tt := ui.NewTester(a.view, 1560, 1100)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.After(8 * time.Second)
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline:
				t.Fatalf("UI timeout: %s", a.status)
			}
		}
		tt.Frame()
	}
	modified := strings.Replace(original, "Hello from the original code", "Hello from agent A", 1)
	os.WriteFile(filepath.Join(one.Dir, "hello.go"), []byte(modified), 0644)
	pump(func() bool { return strings.Contains(x.diff, "Hello from agent A") && y.watchRevision > 0 })
	if e = tt.Click("Review layout"); e != nil {
		t.Fatal(e)
	}
	if e = tt.ChooseMenuItem("Side by side"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return x.reviewModel != nil && !x.reviewLoading })
	if len(x.reviewModel.Files) != 1 || x.reviewModel.Files[0].Old != original || x.reviewModel.Files[0].New != modified {
		t.Fatal("split baseline incorrect")
	}
	if !tt.HasText("Session start  ←  →  Working tree · saved files") {
		t.Fatal("split UI absent")
	}
	if out := os.Getenv("MANA_DIFF_SCREENSHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		png.Encode(file, tt.Image())
		file.Close()
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Frame()
	f := a.fileSpace()
	if !a.showSearch {
		t.Fatal("global search shortcut failed")
	}
	if e = tt.Click("Search workspace"); e != nil {
		t.Fatal(e)
	}
	tt.Type("agent A")
	pump(func() bool { return !f.search.running && f.search.result.Count == 1 })
	row := -1
	for i, r := range f.search.rows {
		if r.match >= 0 {
			row = i
			break
		}
	}
	if row < 0 {
		t.Fatal("no match rows")
	}
	a.openSearchRow(f, row)
	pump(func() bool { return f.active != nil })
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "agent A" {
		t.Fatalf("result selection %q", tt.Clipboard())
	}
	pump(func() bool { return !f.search.running && f.search.result.Count == 1 })
	f.active.SetText(strings.Replace(modified, "package demo", "package Demo", 1))
	a.openSearchRow(f, row)
	if !strings.Contains(a.status, "Search result changed") {
		t.Fatal("result with an obsolete document fingerprint was accepted")
	}
	f.active.SetText(strings.Replace(modified, "agent A", "unsaved buffer", 1))
	tt.Frame()
	f.search.options.Query = "unsaved buffer"
	tt.Frame()
	pump(func() bool { return !f.search.running && f.search.result.Count == 1 })
	if out := os.Getenv("MANA_SEARCH_SCREENSHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		png.Encode(file, tt.Image())
		file.Close()
	}
	oldGen := f.search.generation
	a.scheduleSearch(f)
	a.takeSearch(f, oldGen, search.Result{Count: 999}, nil)
	if f.search.result.Count == 999 {
		t.Fatal("stale search accepted")
	}
	a.selected = y
	other := a.fileSpace()
	other.search.options.Query = "unsaved buffer"
	a.scheduleSearch(other)
	pump(func() bool { return !other.search.running })
	if other.search.result.Count != 0 {
		t.Fatal("search leaked across sessions")
	}
	a.selected = x
	a.saveFile(f, f.active)
	pump(func() bool {
		return !f.active.Dirty() && !f.active.Saving && x.reviewModel != nil && strings.Contains(x.reviewModel.Files[0].New, "unsaved buffer")
	})
	if strings.Contains(y.diff, "unsaved buffer") {
		t.Fatal("diff leaked across sessions")
	}
	p, e := store.Preview(one, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(one, p); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return x.reviewModel != nil && len(x.reviewModel.Files) == 0 })
	if data, _ := os.ReadFile(filepath.Join(root, "hello.go")); string(data) != original {
		t.Fatal("source repository changed")
	}
}
