// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Toggle/resize/right-side cases adapted from Mayoi view.go and app tests.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestFileSidebarHideResizeMoveAndPersistKeepsBuffers(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("unsaved sidebar\n")
	a.splitFileRight()
	tt.Frame()
	copy := f.active
	before, ok := tt.Find("Editor column 1")
	if !ok {
		t.Fatal("editor not laid out")
	}
	tt.Key(ui.Cmd, ui.KeyB)
	pump(func() bool { return a.fileSidebarLayout(f).SidebarClosed })
	if _, ok := tt.Find("Files sidebar"); ok {
		t.Fatal("hidden sidebar still mounted")
	}
	after, _ := tt.Find("Editor column 1")
	if after.W <= before.W || len(f.docs) != 1 || f.active != copy || d.Text() != "unsaved sidebar\n" || !copy.Dirty() {
		t.Fatal("hiding sidebar changed buffer or did not give editors room")
	}
	if e := tt.Click("Show sidebar"); e != nil {
		t.Fatal(e)
	}
	p := a.fileSidebarLayout(f)
	width := p.SidebarWidth
	grip, ok := tt.Find("Resize files sidebar")
	if !ok {
		t.Fatal("resize handle missing")
	}
	tt.Press(grip.X+2, grip.Y+grip.H/2)
	tt.Move(grip.X+62, grip.Y+grip.H/2)
	tt.Release(grip.X+62, grip.Y+grip.H/2)
	tt.Frame()
	if p.SidebarWidth <= width {
		t.Fatal("sidebar did not resize", p.SidebarWidth, width)
	}
	if e := tt.Click("Resize files sidebar"); e != nil {
		t.Fatal(e)
	}
	width = p.SidebarWidth
	tt.Key(0, ui.KeyLeft)
	if p.SidebarWidth != width-10 {
		t.Fatal("keyboard resize failed")
	}
	a.changePreference(func(p *settings.Prefs) { p.SidebarRight = true })
	tt.Frame()
	side, ok := tt.Find("Files sidebar")
	if !ok {
		t.Fatal("moved sidebar disappeared")
	}
	editor, _ := tt.Find("Editor column 1")
	if side.X <= editor.X || f.active != copy || copy.Text() != "unsaved sidebar\n" {
		t.Fatal("right sidebar moved or changed buffer incorrectly", side, editor)
	}
	if outDir := os.Getenv("MANA_TEST_SCREENSHOTS"); outDir != "" {
		if e := os.MkdirAll(outDir, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(outDir, "prototype-0.31-sidebar-right.png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	a.settings.Sessions = map[string]*settings.Session{f.root: {Review: []settings.ReviewNote{{ID: "keep", Text: "review"}}, TerminalPanel: &settings.TerminalPanel{Height: 345}}}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path()).Sessions[f.root]
	if saved.SidebarWidth != p.SidebarWidth || len(saved.Review) != 1 || saved.TerminalPanel.Height != 345 {
		t.Fatal("sidebar persistence lost other state")
	}
	a.toggleFileSidebar()
	tt.Frame()
	a.openSearch()
	tt.Frame()
	if p.SidebarClosed || !tt.HasText("SEARCH") {
		t.Fatal("search did not reopen sidebar")
	}
}

func TestFileSidebarScopeBoundsAndKeyOverrides(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	p := a.fileSidebarLayout(f)
	other := &fileWorkspace{root: t.TempDir()}
	a.fileSidebarLayout(other).SidebarClosed = true
	if p.SidebarClosed || a.fileSidebarLayout(other).SidebarWidth != 248 {
		t.Fatal("sidebar state leaked")
	}
	withKeys(t, a, `[{"key":"ctrl+b","command":"type","args":{"text":"override"},"when":"editorTextFocus"}]`)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyB)
	pump(func() bool { return d.Text() != "disk\n" })
	if p.SidebarClosed {
		t.Fatal("default sidebar key ignored explicit binding")
	}
	if a.settings.Sessions == nil {
		a.settings.Sessions = map[string]*settings.Session{}
	}
	a.settings.Sessions[other.root] = &settings.Session{Layout: settings.Layout{SidebarWidth: 900, SidebarClosed: true}}
	other.sidebar = nil
	if got := a.fileSidebarLayout(other); got.SidebarWidth != 600 || !got.SidebarClosed {
		t.Fatal("invalid saved width not clamped")
	}
	a.settings.Sessions[other.root] = &settings.Session{Layout: settings.Layout{SidebarWidth: 0, SidebarClosed: true}}
	other.sidebar = nil
	if !a.fileSidebarLayout(other).SidebarClosed {
		t.Fatal("missing width lost closed flag")
	}
}

func TestFileSidebarPersistsWithoutDroppingUnavailableTabsOrBadState(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	f.layout.failed = true
	a.settings.Sessions = map[string]*settings.Session{f.root: {Columns: []settings.Column{{Weight: 1, Tabs: []settings.Tab{{File: "unavailable.txt"}}}}}}
	a.toggleFileSidebar()
	loaded := settings.Load(a.settings.Path()).Sessions[f.root]
	if !loaded.SidebarClosed || loaded.Columns[0].Tabs[0].File != "unavailable.txt" {
		t.Fatal("sidebar edit dropped unavailable file layout")
	}
	statePath := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	bad := []byte(`{"broken":`)
	if e := os.WriteFile(statePath, bad, 0600); e != nil {
		t.Fatal(e)
	}
	old, failures := a.settings.Sessions[f.root], a.failures
	a.toggleFileSidebar()
	if a.settings.Sessions[f.root] != old || a.failures == failures {
		t.Fatal("bad state was replaced")
	}
	if data, _ := os.ReadFile(statePath); string(data) != string(bad) {
		t.Fatal("corrupted state overwritten")
	}
}

func TestFileSidebarControlKeyYieldsToVim(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText(strings.Repeat("line\n", 150))
	a.changePreference(func(p *settings.Prefs) { p.Vim = true; p.VimCtrlKeys = true })
	d.GoTo(100, 1)
	tt.Frame()
	before := d.ViewState().Sel
	tt.Key(ui.Ctrl, ui.KeyB)
	tt.Frame()
	if a.fileSidebarLayout(f).SidebarClosed || d.ViewState().Sel == before {
		t.Fatal("Ctrl B did not remain a Vim navigation key")
	}
	a.openSearch()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyB)
	pump(func() bool { return a.fileSidebarLayout(f).SidebarClosed })
}
