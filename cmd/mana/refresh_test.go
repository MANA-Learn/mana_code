package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/changes"
	"mana/internal/workspace"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEditorSaveRequestsBackgroundDiffWithoutFileWatchEvent(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	results := make(chan changes.Result, 8)
	// Deliberately watch a different directory. Saving this document cannot
	// produce an event there, so only an explicit Request updates the diff.
	watchDir := t.TempDir()
	if _, e := workspace.Git(watchDir, "init"); e != nil {
		t.Fatal(e)
	}
	m, e := changes.StartDetailed(context.Background(), watchDir, func() changes.Result {
		data, err := os.ReadFile(d.Path())
		return changes.Result{Diff: string(data), Err: err}
	}, func(r changes.Result) { results <- r })
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	select {
	case first := <-results:
		if first.Err != nil || first.Diff != "disk\n" {
			t.Fatal("initial monitor read failed", first)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("initial monitor read missing")
	}
	s := &sessionView{data: &workspace.Session{ID: "background-save", Dir: f.root, Project: f.root}, monitor: m}
	a.sessions = append(a.sessions, s)
	// This session is intentionally not selected.
	d.SetText("saved without a filesystem event\n")
	a.saveFile(f, d)
	pump(func() bool { return !d.Saving && !d.Dirty() })
	select {
	case r := <-results:
		if r.Err != nil || r.Diff != d.Text() {
			t.Fatal("wrong requested diff", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("save relied on watcher delivery")
	}
}

func TestRefreshRoutesResultsAndRejectsOldWatcher(t *testing.T) {
	a := &application{}
	x := a.addSession(&workspace.Session{ID: "a", Name: "A", Project: "p"})
	y := a.addSession(&workspace.Session{ID: "b", Name: "B", Project: "p"})
	x.watchGeneration = 3
	y.watchGeneration = 1
	a.selected = y
	a.preview = &workspace.Preview{SessionID: "b"}
	a.receiveDiff(x, 3, changes.Result{Diff: "A changed", Revision: 2})
	if x.diff != "A changed" || y.diff == "A changed" || a.preview == nil {
		t.Fatal("background result affected selected session")
	}
	a.receiveDiff(x, 3, changes.Result{Diff: "older", Revision: 1})
	a.receiveDiff(x, 2, changes.Result{Diff: "from stopped watcher", Revision: 90})
	if x.diff != "A changed" {
		t.Fatal("stale result overwrote latest diff")
	}
	a.receiveDiff(y, 1, changes.Result{Diff: "B changed", Revision: 1})
	if a.preview != nil {
		t.Fatal("changed content kept stale rollback preview")
	}
	a.receiveDiff(y, 1, changes.Result{Err: errors.New("watch error"), Revision: 2})
	if y.diff != "B changed" || y.diffError == "" {
		t.Fatal("error destroyed last good diff or was not exposed")
	}
	a.receiveDiff(y, 1, changes.Result{Diff: "B changed", Revision: 3})
	if y.diffError != "" {
		t.Fatal("successful retry did not clear error")
	}
}
func TestRefreshPreservesReadingAnchor(t *testing.T) {
	a := &application{status: "Ready"}
	s := a.addSession(&workspace.Session{ID: "a", Name: "Reading", Project: "project"})
	s.watchGeneration = 1
	var lines []string
	for i := 0; i < 150; i++ {
		lines = append(lines, fmt.Sprintf(" code line %03d", i))
	}
	a.receiveDiff(s, 1, changes.Result{Diff: strings.Join(lines, "\n"), Revision: 1})
	tt := ui.NewTester(a.view, 1280, 860)
	s.list.ScrollTo(70, ui.Start)
	tt.Frame()
	first, _ := s.list.Visible()
	anchor := s.lines[first]
	prefix := []string{"+++ new lines above", "+1", "+2", "+3", "+4"}
	updated := append(prefix, lines...)
	a.receiveDiff(s, 1, changes.Result{Diff: strings.Join(updated, "\n"), Revision: 2})
	tt.Frame()
	now, _ := s.list.Visible()
	if s.lines[now] != anchor {
		t.Fatalf("reading anchor moved: %q -> %q", anchor, s.lines[now])
	}
}
func TestBlankCustomCommandOpensConfiguration(t *testing.T) {
	a := &application{}
	s := a.addSession(&workspace.Session{ID: "a", Name: "Task", Project: "p"})
	s.agentID = "custom"
	a.launchAgent(s)
	if s.running || !a.editingAgent || a.editProfile != "custom" {
		t.Fatal("empty command should open configuration without starting a process")
	}
}
