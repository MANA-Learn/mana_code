// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi columns.go previewIn/keepEdited scenarios to async IO.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestTransientPreviewReplaceKeepDirtyAndFailedRead(t *testing.T) {
	a, f, original, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	paths := []string{}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		path := filepath.Join(f.root, name)
		if err := os.WriteFile(path, []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	preview := func(path string) {
		t.Helper()
		a.openFileRoot(f, path, "", true)
		pump(func() bool { return !f.opening[path] })
	}
	col := f.currentColumn()
	preview(paths[0])
	first := col.active
	if col.transient.doc != first || len(col.tabs) != 2 {
		t.Fatal("first preview did not coexist with retained document")
	}
	preview(paths[1])
	if col.transient.doc != col.active || col.active.Path() != paths[1] || len(col.tabs) != 2 || !first.ViewClosed() || len(f.closedTabs) != 0 {
		t.Fatal("preview replacement kept old view or polluted closed history")
	}
	second := col.active
	second.SetText("private edit\n")
	preview(paths[2]) // before another frame, as upstream's dirty recheck
	if !slices.Contains(col.tabs, second) || !second.Dirty() || len(col.tabs) != 3 {
		t.Fatal("edited preview was replaced")
	}
	third := col.active
	a.openFile(f, paths[2])
	if col.transient == (columnTab{doc: third}) {
		t.Fatal("explicit open did not keep existing preview")
	}
	preview(paths[0])
	old := col.transient
	bad := filepath.Join(f.root, "binary.bin")
	os.WriteFile(bad, []byte{0, 1, 2}, 0600)
	preview(bad)
	if col.transient != old || !slices.Contains(col.orderedTabs(), old) || original.ViewClosed() || second.Text() != "private edit\n" {
		t.Fatal("failed read removed preview or another buffer")
	}
	badImage := filepath.Join(f.root, "broken.png")
	os.WriteFile(badImage, []byte("invalid image"), 0600)
	a.openFileRoot(f, badImage, "", true)
	pump(func() bool { return len(f.images) == 0 })
	if col.transient != old || col.activeTab() != old {
		t.Fatal("failed image decode replaced the previous preview")
	}
	// The actual tab menu pins it; a later preview leaves it open.
	tt.Frame()
	if path := os.Getenv("MANA_TRANSIENT_TABS_SHOT"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	if err := tt.RightClick("▸ a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Keep Open"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return col.transient == (columnTab{}) })
}

func TestTransientSearchClickKeepsResultsFocusAndEnterKeepsTab(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(f.root, name), []byte("needle\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.openSearch()
	f.search.options.Query = "needle"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	for _, name := range []string{"a.txt", "b.txt"} {
		pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
		if err := tt.Click("Drag search match " + name + ":1:1"); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(f.root, name)
		pump(func() bool { return f.active != nil && f.active.Path() == path })
		tt.Frame()
		col := f.currentColumn()
		if col.transient.doc != f.active || len(col.tabs) != 2 || !tt.Focused("Search results") {
			t.Fatal("search click did not replace preview while keeping result focus", tt.Focused("Search results"))
		}
		lo, hi := f.active.Selection()
		if got := f.active.Snapshot().Slice(lo, hi); got != "needle" {
			t.Fatal("preview lost search match selection", got)
		}
	}
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 2 })
	row := f.search.rows[f.search.selected]
	if f.search.result.Files[row.file].Path != filepath.Join(f.root, "b.txt") || row.match < 0 {
		t.Fatal("background search refresh lost the last selected match")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.currentColumn().transient != (columnTab{}) || tt.Focused("Search results") {
		t.Fatal("Enter did not keep the preview and focus its editor", f.search.selected, f.currentColumn().transient, tt.Focused("Search results"))
	}
}

func TestTransientPreviewRestartAndSharedDirtyView(t *testing.T) {
	a, f, _, _, pump := keyEditor(t)
	path := filepath.Join(f.root, "preview.txt")
	os.WriteFile(path, []byte("disk preview\n"), 0600)
	a.openFileRoot(f, path, "", true)
	pump(func() bool { return !f.opening[path] })
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	col := restored.currentColumn()
	if col.transient.doc != col.active || col.active.Path() != path {
		t.Fatal("restart did not restore the text preview")
	}
	a.splitFileRight()
	copy := restored.currentColumn().active
	copy.SetText("private shared change\n")
	a.keepEditedPreviews(restored)
	if col.transient != (columnTab{}) || col.active.Text() != copy.Text() || !copy.Dirty() {
		t.Fatal("editing a split did not keep the shared preview")
	}
}

func TestTransientPreviewRapidRequestsDoubleOpenAndImage(t *testing.T) {
	a, f, _, _, pump := keyEditor(t)
	aPath, bPath := filepath.Join(f.root, "a.txt"), filepath.Join(f.root, "b.txt")
	os.WriteFile(aPath, []byte("a\n"), 0600)
	os.WriteFile(bPath, []byte("b\n"), 0600)
	a.openFileRoot(f, aPath, "", true)
	a.openFileRoot(f, bPath, "", true)
	a.openFileRoot(f, bPath, "") // double-click while the read is pending
	pump(func() bool { return len(f.opening) == 0 })
	col := f.currentColumn()
	if col.active.Path() != bPath || col.transient != (columnTab{}) || len(f.docs) != 2 {
		t.Fatal("late preview won or double-open was lost")
	}
	a.openFileRoot(f, aPath, "", true)
	pump(func() bool { return !f.opening[aPath] })
	old := col.active
	path := filepath.Join(f.root, "picture.png")
	writeImageFixture(t, path, 40, 30)
	a.openFileRoot(f, path, "", true)
	pump(func() bool { return len(f.images) == 1 && !f.images[0].loading })
	if col.transient.image != f.images[0] || !old.ViewClosed() || len(col.orderedTabs()) != 3 {
		t.Fatal("image did not replace the text preview")
	}
	cols, active, _ := a.snapshotFileLayout(f)
	if !cols[active].Tabs[cols[active].Active].Transient {
		t.Fatal("preview marker was not serialized")
	}
	// Lazy diff restoration shares the same column-wide preview slot.
	b := &application{project: f.root, showFiles: true, settings: a.settings}
	fresh := &fileWorkspace{root: f.root, layout: &fileLayout{}}
	b.files = map[string]*fileWorkspace{f.root: fresh}
	b.applyFileLayout(fresh, settings.Session{Columns: []settings.Column{{Tabs: []settings.Tab{{Diff: "mana:all", Transient: true}}}}}, nil, nil, 0)
	if fresh.currentColumn().transient.diff == nil {
		t.Fatal("restored diff lost preview slot")
	}
	for _, tab := range fresh.diffTabs {
		tab.close()
	}
}
