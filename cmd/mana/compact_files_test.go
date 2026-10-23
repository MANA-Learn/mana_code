// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends fixed Mayoi sidebar/status and narrow-window scenarios through
// MANA's real nativeFrame UI fixture. Does not launch a model request.
package main

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"testing"
)

func TestCompactFilesNativeViewportAndActions(t *testing.T) {
	_, _, owners, tt, pump := railFixtureShape(t, 1, func(int) string { root := t.TempDir(); scmFixture(t, root); return root }, 1200, 760)
	a := owners[0]
	f := a.fileSpace()
	a.openFile(f, filepath.Join(f.root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("private\n中文 😀\n")
	d.GoTo(2, 2)
	tt.Frame()
	r, ok := tt.Find("Editor code.txt")
	if !ok || r.H < 637 || r.W < 950 {
		t.Fatal("editor still loses space to duplicate chrome", r)
	}
	for _, label := range []string{"Files", "Search", "New file", "New folder", "Refresh files", "Files actions", "Hide sidebar"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatal("missing moved action", label)
		}
	}
	sel := d.ViewState().Sel
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.showSearch {
		t.Fatal("search action lost")
	}
	if err := tt.Click("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.showSearch || f.active != d || !d.Dirty() || d.ViewState().Sel != sel {
		t.Fatal("sidebar switch changed private document")
	}
	for _, label := range []string{"New file", "New folder"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.filePrompt == nil || a.filePrompt.action != label {
			t.Fatal("moved creation action lost", label)
		}
		if err := tt.Click("Cancel file operation"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if err := tt.Click("Files actions"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	found := false
	for _, item := range tt.Menu() {
		if item == "Open files…" {
			found = true
		}
	}
	if !found {
		t.Fatal("open-files menu item missing", tt.Menu())
	}
	tt.CloseMenu()
	tt.Frame()
	status, ok := tt.Find(d.StatusDetails().Position)
	if !ok || status.Y < r.Y+r.H || !tt.HasText(d.StatusDetails().Position) {
		t.Fatal("active status not in global footer", status, "editor", r, "expected", d.Status(), "texts", tt.Texts())
	}
	if err := tt.Click("Hide sidebar"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Files sidebar"); ok {
		t.Fatal("sidebar did not hide")
	}
	if err := tt.Click("Show sidebar"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Files sidebar"); !ok {
		t.Fatal("sidebar cannot be restored")
	}
	if f.active != d || d.Text() != "private\n中文 😀\n" {
		t.Fatal("compact chrome replaced buffer")
	}
}

func TestCompactFilesNarrowHeaderKeepsSidebarControl(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	d.SetText("private narrow text\n")
	a.vimEnabled = true
	for _, width := range []int{720, 360} {
		tt.SetSize(width, 520)
		tt.Frame()
		if d.VimLabel() == "" {
			t.Fatal("Vim status not configured")
		}
		mode, ok := tt.Find(d.VimLabel())
		if !ok || mode.X < 0 || mode.X+mode.W > float32(width) {
			t.Fatal("Vim status clipped", width, mode)
		}
		for _, label := range []string{"Application menu", "Quick open", "Hide sidebar"} {
			r, ok := tt.Find(label)
			if !ok || r.X < 0 || r.X+r.W > float32(width) {
				t.Fatal("header action outside window", width, label, r)
			}
		}
		if err := tt.Click("Hide sidebar"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !a.fileSidebarLayout(f).SidebarClosed {
			t.Fatal("sidebar control not reachable")
		}
		if err := tt.Click("Show sidebar"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 72})
	tt.Frame()
	for _, label := range []string{"Application menu", "Quick open", "Hide sidebar"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 72 || r.X+r.W > 360 {
			t.Fatal("title-bar inset covers a header action", label, r)
		}
	}
	if f.active != d || !d.Dirty() {
		t.Fatal("narrow header lost private editor")
	}
}
