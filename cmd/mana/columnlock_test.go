// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from pinned Mayoi columnlock_test.go and wrap_test.go.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestLockedColumnRoutesOpensKeepsEmptyAndRestores(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.splitFileRight()
	left, right := f.columns[0], f.columns[1]
	a.toggleColumnLock(f, right)
	if !right.locked || f.currentColumn() != right || a.fileOpenColumn(f) != left {
		t.Fatal("locking stole focus or working column")
	}
	path := filepath.Join(f.root, "other.txt")
	if e := os.WriteFile(path, []byte("other\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	if f.currentColumn() != left || right.active.Text() != "disk\n" || len(right.tabs) != 1 {
		t.Fatal("implicit open replaced reference column")
	}
	if outDir := os.Getenv("MANA_TEST_SCREENSHOTS"); outDir != "" {
		if e := os.MkdirAll(outDir, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(outDir, "prototype-0.29-locked-column.png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	a.activateColumn(f, right, true)
	a.closeFile(f, right.active)
	tt.Frame()
	if len(f.columns) != 2 || len(right.tabs) != 0 || !right.locked {
		t.Fatal("empty locked column disappeared")
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	if !saved.Sessions[f.root].Columns[1].Locked || saved.Sessions[f.root].FileColumn != 0 {
		t.Fatal("lock/working target not saved")
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.columns) != 2 || !restored.columns[1].locked || len(restored.columns[1].tabs) != 0 || restored.currentColumn() != restored.columns[1] {
		t.Fatal("empty lock/focus did not restore")
	}
	tt.Key(ui.Alt|ui.Cmd, ui.KeyLeft)
	pump(func() bool { return restored.currentColumn() == restored.columns[0] })
	tt.Key(ui.Alt|ui.Cmd, ui.KeyRight)
	pump(func() bool { return restored.currentColumn() == restored.columns[1] })
	a.toggleColumnLock(restored, restored.columns[1])
	if len(restored.columns) != 1 || restored.active == nil {
		t.Fatal("unlock empty column did not return to file workspace")
	}
}

func TestLockLastColumnCreatesWorkingColumnWithoutMovingFocus(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.toggleActiveColumnLock()
	if len(f.columns) != 2 || f.columns[0].locked || !f.columns[1].locked || f.currentColumn() != f.columns[1] || f.fileColumn != f.columns[0] {
		t.Fatal("locking last column lost working area or focus")
	}
	a.activateColumn(f, f.columns[0], false)
	a.toggleColumnLock(f, f.columns[0])
	if len(f.columns) != 3 || f.columns[0].locked || !f.columns[1].locked || !f.columns[2].locked {
		t.Fatal("all locked columns have no working area")
	}
}

func TestTabWrapIsPerViewResetsOnGlobalChangeAndPersists(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.splitFileRight()
	copy := f.active
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyZ)
	pump(func() bool { return copy.WordWrap() })
	if d.WordWrap() || copy.WrapOverride(a.settings.WrapGen) == nil {
		t.Fatal("tab wrap changed both views")
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path()).Sessions[f.root]
	if saved.Columns[0].Tabs[0].Wrap != nil || saved.Columns[1].Tabs[0].Wrap == nil || !*saved.Columns[1].Tabs[0].Wrap {
		t.Fatal("independent wrap not persisted")
	}
	a.changePreference(func(p *settings.Prefs) { p.WordWrap = true })
	tt.Frame()
	if !d.WordWrap() || !copy.WordWrap() || copy.WrapOverride(a.settings.WrapGen) != nil {
		t.Fatal("global change did not clear tab override")
	}
	a.changePreference(func(p *settings.Prefs) { p.WordWrap = false })
	tt.Frame()
	if d.WordWrap() || copy.WordWrap() {
		t.Fatal("cleared override returned after global change")
	}
	tt.Key(ui.Alt, ui.KeyZ)
	pump(func() bool { return copy.WordWrap() })
	a.persistFileLayout(f)
	a.settings = settings.Load(a.settings.Path())
	f.close()
	delete(a.files, f.root)
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if restored.columns[0].active.WordWrap() || !restored.columns[1].active.WordWrap() {
		t.Fatal("tab wrap did not survive restart")
	}
}

func TestColumnLockKeepsWorkingSpaceAtLimit(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	for range 7 {
		a.splitFileRight()
	}
	for _, c := range f.columns[:7] {
		a.toggleColumnLock(f, c)
	}
	last := f.columns[7]
	a.toggleColumnLock(f, last)
	if len(f.columns) != 8 || last.locked {
		t.Fatal("locking exceeded limit or removed working space")
	}
	for _, c := range f.columns {
		c.locked = true
	}
	a.fileOpenColumn(f)
	if len(f.columns) != 8 || f.columns[0].locked {
		t.Fatal("all-locked saved state has no bounded working space")
	}
}

func TestPreferencesKeepUnloadedBackgroundFileLayout(t *testing.T) {
	a, _, _, _, _ := keyEditor(t)
	root := t.TempDir()
	background := &fileWorkspace{root: root}
	a.files[root] = background
	if a.settings.Sessions == nil {
		a.settings.Sessions = map[string]*settings.Session{}
	}
	a.settings.Sessions[root] = &settings.Session{Columns: []settings.Column{{Weight: 1, Tabs: []settings.Tab{{File: "saved.txt"}}}}}
	a.applyPreferences()
	if background.layout != nil {
		t.Fatal("preferences scheduled an empty unloaded layout")
	}
	if a.settings.Sessions[root].Columns[0].Tabs[0].File != "saved.txt" {
		t.Fatal("background layout lost")
	}
	delete(a.files, root)
}
