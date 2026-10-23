// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Menu/reveal/close scenarios adapt fixed Mayoi tabs.go and columns.go,
// extending them with asynchronous saves, moved views and workspace guards.
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

func openMenuTestFile(t *testing.T, a *application, f *fileWorkspace, name string, pump func(func() bool)) *editor.Document {
	t.Helper()
	path := filepath.Join(f.root, name)
	if err := os.WriteFile(path, []byte("disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	return f.active
}
func chooseTabMenu(t *testing.T, tt *ui.Tester, tab, item string) {
	t.Helper()
	if err := tt.RightClick(tab); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(item); err != nil {
		t.Fatal(err)
	}
}

func TestTabMenuCopyAndCloseOthersKeepDirtyBuffer(t *testing.T) {
	a, f, dirty, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	dirty.SetText("private dirty buffer\n")
	keep := openMenuTestFile(t, a, f, "keep.txt", pump)
	last := openMenuTestFile(t, a, f, "last.txt", pump)
	chooseTabMenu(t, tt, "keep.txt", "Copy Path")
	pump(func() bool { return tt.Clipboard() == keep.Path() })
	if f.active != last {
		t.Fatal("copy activated background tab")
	}
	chooseTabMenu(t, tt, "keep.txt", "Close Others")
	pump(func() bool { return f.tabClose == nil && len(f.docs) == 2 })
	if f.active != keep || !dirty.Dirty() || dirty.ViewClosed() || !last.ViewClosed() || f.pendingClose != nil {
		t.Fatal("close others discarded dirty buffer or lost target")
	}
	chooseTabMenu(t, tt, "▸ keep.txt", "Lock Column")
	pump(func() bool { return f.currentColumn().locked })
	if !dirty.Dirty() {
		t.Fatal("column lock changed dirty buffer")
	}
}

func TestTabMenuCloseAllSaveDiscardAndCancel(t *testing.T) {
	a, f, first, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	first.SetText("first unsaved\n")
	second := openMenuTestFile(t, a, f, "second.txt", pump)
	second.SetText("second saved\n")
	tt.Frame()
	chooseTabMenu(t, tt, "▸ ● second.txt", "Close All")
	pump(func() bool { return f.pendingClose == second })
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.tabClose != nil || f.pendingClose != nil || len(f.docs) != 2 || !first.Dirty() || !second.Dirty() {
		t.Fatal("cancel did not stop close queue")
	}
	chooseTabMenu(t, tt, "▸ ● second.txt", "Close All")
	pump(func() bool { return f.pendingClose == second })
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.pendingClose == first && second.ViewClosed() })
	if data, err := os.ReadFile(second.Path()); err != nil || string(data) != "second saved\n" {
		t.Fatal("close did not save exact buffer", err)
	}
	if err := tt.Click("Discard buffer"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return len(f.docs) == 0 && f.tabClose == nil })
	if data, err := os.ReadFile(first.Path()); err != nil || string(data) != "disk\n" {
		t.Fatal("discard wrote private text", err)
	}
}

func TestTabMenuCloseOthersAutoSavesAndCloseAllSkipsMovedView(t *testing.T) {
	a, f, dirty, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	dirty.SetText("autosaved on close\n")
	keep := openMenuTestFile(t, a, f, "keeper.txt", pump)
	a.settings.AutoSave = true
	chooseTabMenu(t, tt, "▸ keeper.txt", "Close Others")
	pump(func() bool { return f.tabClose == nil && len(f.docs) == 1 })
	if data, err := os.ReadFile(dirty.Path()); err != nil || string(data) != "autosaved on close\n" {
		t.Fatal("auto close lost buffer", err)
	}
	a.settings.AutoSave = false
	keep.SetText("keep moved view\n")
	closing := openMenuTestFile(t, a, f, "closing.txt", pump)
	closing.SetText("discard only closing\n")
	tt.Frame()
	chooseTabMenu(t, tt, "▸ ● closing.txt", "Close All")
	pump(func() bool { return f.pendingClose == closing })
	f.nextColumn++
	to := &fileColumn{id: f.nextColumn, weight: 1}
	f.columns = append(f.columns, to)
	a.dropMixedTab(f, to, columnTab{doc: keep}, 0)
	tt.Frame()
	if err := tt.Click("Discard buffer"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.tabClose == nil })
	if len(f.docs) != 1 || !keep.Dirty() || keep.ViewClosed() || f.currentColumn() != to || closing.Primary() == keep.Primary() {
		t.Fatal("close queue followed moved view")
	}
}

func TestTabsRevealChosenWithoutUndoingManualScroll(t *testing.T) {
	a, f, first, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	var last *editor.Document
	for i := range 14 {
		last = openMenuTestFile(t, a, f, fmt.Sprintf("wide-tab-%02d-for-scroll.txt", i), pump)
	}
	assertVisible := func(label string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find(label)
		body, bok := tt.Find(fmt.Sprintf("Editor column %d", f.currentColumn().id))
		if !ok || !bok || r.X < body.X-1 || r.X+r.W > body.X+body.W+1 {
			t.Fatal("chosen tab not visible", label, r, body)
		}
	}
	assertVisible("▸ " + filepath.Base(last.Path()))
	a.showDocument(f, first)
	assertVisible("▸ code.txt")
	strip, ok := tt.Find("Editor tabs")
	if !ok {
		t.Fatal("strip missing")
	}
	before, _ := tt.Find("▸ code.txt")
	tt.Scroll(strip.X+100, strip.Y+15, 600, 0)
	tt.Frame()
	after, _ := tt.Find("▸ code.txt")
	tt.Frame()
	stable, _ := tt.Find("▸ code.txt")
	if after.X >= before.X || stable.X != after.X {
		t.Fatal("manual horizontal scroll changed or snapped back", before, after, stable)
	}
	a.showDocument(f, last)
	assertVisible("▸ " + filepath.Base(last.Path()))
}

func TestTabMenuRevealNestedFileOpensExplorerWithoutEditing(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	dir := filepath.Join(f.root, "nested", "deep")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	d := openMenuTestFile(t, a, f, filepath.Join("nested", "deep", "reveal.txt"), pump)
	a.fileSidebarLayout(f).SidebarClosed = true
	a.showSearch = true
	tt.Frame()
	chooseTabMenu(t, tt, "▸ reveal.txt", "Reveal in Explorer")
	pump(func() bool {
		return f.revealPath == "" && f.treeRow >= 0 && f.treeRow < f.outline.Rows() && f.outline.Item(f.treeRow) == d.Path()
	})
	if a.showSearch || a.fileSidebarLayout(f).SidebarClosed || !f.outline.Open.Has(dir) || !f.outline.Open.Has(filepath.Dir(dir)) || f.active != d || d.Dirty() {
		t.Fatal("reveal lost context or edited file")
	}
}

func TestTabMenuCloseAllSaveConflictPreservesBufferAndDisk(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private conflicted save\n")
	tt.Frame()
	chooseTabMenu(t, tt, "▸ ● code.txt", "Close All")
	pump(func() bool { return f.pendingClose == d })
	if err := os.WriteFile(d.Path(), []byte("external write\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before := a.failures
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !d.Saving && a.failures > before })
	if d.ViewClosed() || !d.Dirty() || f.pendingClose != d || len(f.docs) != 1 {
		t.Fatal("failed save closed or discarded buffer")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "external write\n" {
		t.Fatal("failed save overwrote external change", err)
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.tabClose != nil || d.Text() != "private conflicted save\n" {
		t.Fatal("cancel lost conflicted private text")
	}
}

func TestTabMenuAutoCloseDoesNotDiscardEditDuringSave(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.settings.AutoSave = true
	d.SetText("snapshot being saved\n")
	a.startTabClose(f, f.currentColumn())
	if !d.Saving {
		t.Fatal("auto close did not start save")
	}
	// Keep this assertion about the in-flight close save, not a later
	// independent debounce save of the newly typed text.
	a.settings.AutoSave = false
	d.SetText("newer private edit\n")
	pump(func() bool { return !d.Saving && f.tabClose == nil })
	if d.ViewClosed() || !d.Dirty() || d.Text() != "newer private edit\n" || len(f.docs) != 1 {
		t.Fatal("save completion discarded newer edit")
	}
}

func TestTabMenuSingleCloseSaveCompletesOriginalIntent(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("saved single close\n")
	tt.Frame()
	chooseTabMenu(t, tt, "▸ ● code.txt", "Close")
	pump(func() bool { return f.pendingClose == d })
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.ViewClosed() && f.pendingClose == nil })
	if len(f.docs) != 0 {
		t.Fatal("successful save did not finish single close")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "saved single close\n" {
		t.Fatal("single close saved wrong bytes", err)
	}
}

func TestTabMenuCloseAllKeepsWaitingViewMovedBeforeSave(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("saved moved view\n")
	a.startTabClose(f, f.currentColumn())
	tt.Frame()
	if f.pendingClose != d {
		t.Fatal("missing close prompt")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	f.nextColumn++
	to := &fileColumn{id: f.nextColumn, weight: 1}
	f.columns = append(f.columns, to)
	a.dropMixedTab(f, to, columnTab{doc: d}, 0)
	pump(func() bool { return !d.Saving && f.tabClose == nil })
	if d.ViewClosed() || len(f.docs) != 1 || f.pendingClose != nil || f.currentColumn() != to {
		t.Fatal("save completion closed a view moved out of batch")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "saved moved view\n" {
		t.Fatalf("moved close bytes=%q err=%v status=%q dirty=%v conflict=%v missing=%v path=%q physical=%q", data, err, a.status, d.Dirty(), d.Conflict, d.Missing, d.Path(), d.DiskPath())
	}
}

func TestTabMenuDelayedActionRejectsWorkspaceSwitch(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	ran, drained := false, false
	a.postTabAction(f, columnTab{doc: d}, false, func(col *fileColumn) { ran = true; a.closeMixedTab(f, col, columnTab{doc: d}) })
	other := t.TempDir()
	a.project = other
	a.selected = nil
	t.Cleanup(func() {
		if bg := a.files[other]; bg != nil {
			bg.close()
		}
	})
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if ran || d.ViewClosed() || len(f.docs) != 1 {
		t.Fatal("delayed menu changed original workspace")
	}
	a.project = f.root
	tt.Frame()
}

func TestTabMenuPreviewSplitMoveAndTerminalPanel(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	markdown := openMenuTestFile(t, a, f, "notes.md", pump)
	if err := tt.RightClick("▸ notes.md"); err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("MANA_TEST_SCREENSHOTS"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		out, err := os.Create(filepath.Join(dir, "tab-menu.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(out, tt.Image())
		closeErr := out.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
	if err := tt.ChooseMenuItem("Show Preview"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.previews[markdown] != nil && f.previews[markdown].enabled })
	chooseTabMenu(t, tt, "▸ notes.md", "Show Source")
	pump(func() bool { return !f.previews[markdown].enabled })
	markdown.SetText("private shared markdown\n")
	tt.Frame()
	chooseTabMenu(t, tt, "▸ ● notes.md", "Split Right")
	pump(func() bool { return len(f.columns) == 2 })
	copy := f.columns[1].active
	if copy == markdown || !copy.SameBuffer(markdown) {
		t.Fatal("menu split lost shared view")
	}
	chooseTabMenu(t, tt, "▸ ● notes.md", "Move to Next Column")
	pump(func() bool { return f.viewCount(markdown) == 1 })
	if f.active != copy || !copy.Dirty() || !markdown.ViewClosed() || !f.containsDocument(d) {
		t.Fatal("menu move lost destination or unrelated document")
	}
	term, _ := reviewNativeTerminal(t)
	s := a.shellPlaceholder(f)
	s.term, s.running, s.generation = term, true, 6
	a.terminalToColumn(f, s, f.currentColumn())
	tt.Frame()
	chooseTabMenu(t, tt, "▸ Terminal · "+s.data.Name, "Move to Panel")
	pump(func() bool { return terminalColumn(f, s) == nil })
	if s.term != term || s.generation != 6 || !s.running || !copy.Dirty() {
		t.Fatal("menu panel move replaced terminal/buffer")
	}
}
