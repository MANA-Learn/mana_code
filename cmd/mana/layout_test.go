// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi columns.go rememberTabs/restoreTabs cases adapted for MANA guards.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/settings"
)

func TestFileLayoutRestartSharesBuffersAndKeepsOtherState(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "readme.md")
	if e := os.WriteFile(path, []byte("# disk\n"), 0600); e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(f.root, "src")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	a.settings.Sessions = map[string]*settings.Session{f.root: {Review: []settings.ReviewNote{{ID: "keep", Text: "comment"}}, TerminalPanel: &settings.TerminalPanel{Height: 333, Hidden: true}}}
	a.splitFileRight()
	f.columns[0].weight, f.columns[1].weight = 0.3, 0.7
	d.RestoreViewState(settings.Tab{Sel: [2]int{1, 2}})
	copy := f.columns[1].active
	copy.RestoreViewState(settings.Tab{Sel: [2]int{3, 4}})
	a.openFile(f, path)
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	a.markdownState(f, f.active).enabled = true
	f.active.SetText("PRIVATE UNSAVED TEXT")
	f.outline.Open.Add(dir)
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	statePath := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	data, e := os.ReadFile(statePath)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(data, []byte("PRIVATE UNSAVED")) {
		t.Fatal("layout serialized buffer text")
	}
	saved := settings.Load(a.settings.Path())
	s := saved.Sessions[f.root]
	if s == nil || len(s.Columns) != 2 || s.Column != 1 || len(s.Review) != 1 || s.TerminalPanel.Height != 333 || len(s.Expanded) != 1 {
		t.Fatalf("state was lost: %+v", s)
	}
	if s.Columns[0].Tabs[0].Sel != [2]int{1, 2} || s.Columns[1].Tabs[0].Sel != [2]int{3, 4} {
		t.Fatal("independent selection lost", s.Columns)
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.docs) != 2 || len(restored.columns) != 2 || restored.column != 1 {
		t.Fatal("layout not restored", len(restored.docs), len(restored.columns), restored.column)
	}
	l, r := restored.columns[0].tabs[0], restored.columns[1].tabs[0]
	if l == r || !l.SameBuffer(r) || l.ViewState().Sel != [2]int{1, 2} || r.ViewState().Sel != [2]int{3, 4} {
		t.Fatal("shared views not restored independently", l.ViewState(), r.ViewState())
	}
	if restored.active.Text() != "# disk\n" || !restored.previews[restored.active].enabled || !restored.outline.Open.Has(dir) {
		t.Fatal("preview or disk buffer not restored")
	}
	l.SetText("shared\n")
	if r.Text() != "shared\n" || !a.dirtyRoot(f.root) {
		t.Fatal("restored shared buffer bypassed guards")
	}
	tt.Frame()
	if _, ok := tt.Find("Editor column 1"); !ok {
		t.Fatal("restored columns not rendered")
	}
}

func TestFileLayoutUnavailableCancelAndBadStatePreserveSavedTabs(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.discardFile(f, d)
	missing := settings.Session{Columns: []settings.Column{{Weight: 1, Active: 0, Tabs: []settings.Tab{{File: "missing.txt"}}}}}
	a.settings.Sessions = map[string]*settings.Session{f.root: &missing}
	if e := a.settings.PersistState(); e != nil {
		t.Fatal(e)
	}
	f.layout.loaded = false
	a.beginFileLayout(f)
	pump(func() bool { return f.layout.loaded && !f.layout.restoring })
	if !f.layout.failed || len(f.docs) != 0 {
		t.Fatal("missing restore not reported")
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	if got := settings.Load(a.settings.Path()).Sessions[f.root]; len(got.Columns[0].Tabs) != 1 {
		t.Fatal("failed restore erased tabs")
	}
	f.layout.loaded, f.layout.failed = false, false
	a.beginFileLayout(f)
	a.cancelLayoutRestore(f)
	pump(func() bool { return f.layout.loaded && !f.layout.restoring })
	if !f.layout.failed {
		t.Fatal("cancel did not preserve previous layout")
	}
	a.openFile(f, filepath.Join(f.root, "code.txt"))
	pump(func() bool { return f.active != nil })
	if f.layout.failed {
		t.Fatal("successful explicit open did not release saved layout")
	}
	statePath := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	bad := []byte(`{"broken":`)
	if e := os.WriteFile(statePath, bad, 0600); e != nil {
		t.Fatal(e)
	}
	previous := a.settings.Sessions[f.root]
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	if a.settings.Sessions[f.root] != previous {
		t.Fatal("failed write changed state")
	}
	if data, _ := os.ReadFile(statePath); !bytes.Equal(data, bad) {
		t.Fatal("overwrote malformed state")
	}
}

func TestFileLayoutPathsAndImageRestore(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.discardFile(f, d)
	img := filepath.Join(f.root, "image.png")
	writeImageFixture(t, img, 16, 12)
	saved := &settings.Session{Columns: []settings.Column{{Weight: -2, Active: 1, Tabs: []settings.Tab{{File: "../outside.txt"}, {File: "image.png"}, {File: ".git/config"}, {File: "code.txt", Terminal: true}, {File: "code.txt", Diff: "head"}}}}}
	a.settings.Sessions = map[string]*settings.Session{f.root: saved}
	f.layout.loaded = false
	a.beginFileLayout(f)
	pump(func() bool { return f.layout.loaded && !f.layout.restoring })
	if len(f.docs) != 0 || len(f.images) != 1 || f.activeImage != f.images[0] || f.activeImage.image.Width != 16 {
		t.Fatal("image restore or forbidden tab handling failed")
	}
	for _, path := range []string{"../outside", ".git/config", "folder/.GIT/config", filepath.Join(t.TempDir(), "outside")} {
		if layoutPath(f.root, path) != "" {
			t.Fatal("accepted outside/meta path", path)
		}
	}
	if layoutPath(f.root, "code.txt") != filepath.Join(f.root, "code.txt") {
		t.Fatal("safe relative path rejected")
	}
	a.clearRecent()
	if a.settings.Sessions[f.root] == nil || len(a.settings.Sessions[f.root].Columns) != 1 {
		t.Fatal("clear recent erased open layout")
	}
}
