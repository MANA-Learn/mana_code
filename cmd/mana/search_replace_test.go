// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi search_test.go TestReplaceInFiles/ReplaceOneMatch/SearchViewKeys at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; expanded for MANA ownership guards.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/search"
	"mana/internal/workspace"
)

func TestWorkspaceReplaceShortcutMixedFilesUndoAndCancel(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	closed := filepath.Join(f.root, "closed.txt")
	if err := os.WriteFile(closed, []byte("needle\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d.SetText("needle needle\n")
	d.Select(0, 6)
	tt.Frame()
	mods := ui.Ctrl | ui.Shift
	if runtime.GOOS == "darwin" {
		mods = ui.Super | ui.Shift
	}
	tt.Key(mods, ui.KeyH)
	pump(func() bool {
		return a.showSearch && f.search.replacing && !f.search.running && f.search.result.Count == 3
	})
	if f.search.options.Query != "needle" {
		t.Fatal("selection was not used as query")
	}
	f.search.with = "thread"
	spans := a.searchMatchSpans(&f.search, f.search.result.Files[0].Matches[0])
	if len(spans) != 4 || !spans[1].Strikethrough || spans[2].Text != "thread" {
		t.Fatal("replacement preview missing", spans)
	}
	a.askSearchReplace(f, f.search.result.Files, -1)
	tt.Frame()
	p := f.search.replacePrompt
	if p == nil || p.count != 3 || p.closed != 1 || !tt.HasText("Replace 3 occurrences in 2 files?") {
		t.Fatal("replacement confirmation missing", p, tt.Texts())
	}
	if out := os.Getenv("MANA_TEST_SCREENSHOTS"); out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
		image, err := os.Create(filepath.Join(out, "prototype-0.37-workspace-replace.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(image, tt.Image())
		image.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := tt.Click("Cancel replacement"); err != nil {
		t.Fatal(err)
	}
	if f.search.replacePrompt != nil || d.Text() != "needle needle\n" {
		t.Fatal("cancel changed buffer")
	}
	data, _ := os.ReadFile(closed)
	if string(data) != "needle\r\n" {
		t.Fatal("cancel wrote closed file")
	}
	a.askSearchReplace(f, f.search.result.Files, -1)
	a.performSearchReplace(f, f.search.replacePrompt)
	pump(func() bool { return !a.busy && !f.search.running && f.search.result.Count == 0 })
	if d.Text() != "thread thread\n" || !d.Dirty() || d.ReadOnly() {
		t.Fatal("open buffer replacement or unlock failed", d.Text())
	}
	data, _ = os.ReadFile(closed)
	if string(data) != "thread\r\n" {
		t.Fatalf("closed replacement: %q", data)
	}
	if !strings.Contains(f.search.replaceResult, "Replaced 3 occurrences in 2 files") {
		t.Fatal(f.search.replaceResult)
	}
	if !d.Undo() || d.Text() != "needle needle\n" {
		t.Fatal("open replacement was not one undo step")
	}
	original, _ := os.ReadFile(d.Path())
	if string(original) == "thread thread\n" {
		t.Fatal("open buffer was silently saved")
	}
}

func TestWorkspaceReplaceStaleBuffersAndDiskDoNotOverwrite(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	closed := filepath.Join(f.root, "closed.txt")
	if err := os.WriteFile(closed, []byte("needle"), 0600); err != nil {
		t.Fatal(err)
	}
	d.SetText("needle")
	f.search.options = search.Options{Query: "needle", MatchCase: true}
	f.search.with = "thread"
	a.openSearch()
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	a.askSearchReplace(f, f.search.result.Files, -1)
	d.SetText("a changed needle")
	a.performSearchReplace(f, f.search.replacePrompt)
	if a.busy || d.Text() != "a changed needle" || f.search.replacePrompt != nil {
		t.Fatal("stale buffer mutated")
	}
	data, _ := os.ReadFile(closed)
	if string(data) != "needle" {
		t.Fatal("stale open plan still wrote closed files")
	}
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	var file search.File
	for _, candidate := range f.search.result.Files {
		if candidate.Path == closed {
			file = candidate
		}
	}
	a.askSearchReplace(f, []search.File{file}, 0)
	if err := os.WriteFile(closed, []byte("external needle"), 0600); err != nil {
		t.Fatal(err)
	}
	a.performSearchReplace(f, f.search.replacePrompt)
	pump(func() bool { return !a.busy })
	data, _ = os.ReadFile(closed)
	if string(data) != "external needle" || !strings.Contains(f.search.replaceResult, "1 file failed") || d.ReadOnly() {
		t.Fatal("external edit lost or error hidden", string(data), f.search.replaceResult)
	}
}

func TestWorkspaceReplaceSingleMatchKeepsSharedUndoAndForeignScopes(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	d.SetText("猫 猫")
	a.splitFileRight()
	shared := f.active
	a.openSearch()
	f.search.options = search.Options{Query: "猫", MatchCase: true}
	f.search.with = "$1犬"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	file := f.search.result.Files[0]
	a.askSearchReplace(f, []search.File{file}, 1)
	a.performSearchReplace(f, f.search.replacePrompt)
	if d.Text() != "猫 $1犬" || shared.Text() != d.Text() {
		t.Fatal("single match split buffer did not share edit", d.Text())
	}
	if !shared.Undo() || d.Text() != "猫 猫" {
		t.Fatal("shared view undo failed")
	}
	running := &sessionView{data: &workspace.Session{ID: "protect", Dir: f.root, Project: f.root}, running: true}
	a.sessions = append(a.sessions, running)
	if a.searchReplaceAllowed(f) == nil {
		t.Fatal("live terminal did not guard replacement")
	}
	running.running = false
	// Another opened root containing the same directory protects its buffers.
	foreign := &fileWorkspace{root: filepath.Dir(f.root), docs: []*editor.Document{d}}
	a.files[foreign.root] = foreign
	if a.searchReplaceAllowed(f) == nil {
		t.Fatal("overlapping workspace was not protected")
	}
	delete(a.files, foreign.root)
	if err := a.searchReplaceAllowed(f); err != nil {
		t.Fatal("removed scope kept guard", err)
	}
}

func TestReplacementPathIdentityPreservesRemoteCase(t *testing.T) {
	a := remote.Path("host", "/repo/Foo.txt")
	b := remote.Path("host", "/repo/foo.txt")
	if replacementPathKey(a) == replacementPathKey(b) {
		t.Fatal("remote case merged")
	}
	if runtime.GOOS == "windows" && replacementPathKey(`C:\repo\File.txt`) != replacementPathKey(`c:\repo\file.txt`) {
		t.Fatal("local case alias could overwrite an open buffer")
	}
}
