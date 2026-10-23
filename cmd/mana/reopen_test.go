// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Text/image/shared-column cases adapted from Mayoi reopen.go/app_test.go.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestReopenClosedShortcutRestoresTextAndSharedDirtyColumn(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.RestoreViewState(settings.Tab{Sel: [2]int{1, 3}})
	a.closeFile(f, d)
	tt.Frame()
	if len(f.closedTabs) != 1 || len(f.docs) != 0 {
		t.Fatal("clean close not remembered")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	pump(func() bool { return f.active != nil && f.reopening == nil })
	d = f.active
	if d.Text() != "disk\n" || d.ViewState().Sel != [2]int{1, 3} {
		t.Fatal("reopen lost text/selection", d.ViewState())
	}
	d.SetText("unsaved shared\n")
	a.splitFileRight()
	tt.Frame()
	copy := f.active
	a.closeFile(f, d)
	tt.Frame()
	if !d.ViewClosed() || !copy.Dirty() || len(f.columns) != 1 {
		t.Fatal("shared close lost buffer")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	pump(func() bool { return len(f.columns) == 2 })
	if f.active == d || !f.active.SameBuffer(copy) || f.active.Text() != "unsaved shared\n" || len(f.docs) != 1 || a.sourceIndexAllowed(f) {
		t.Fatal("reopen duplicated shared file or lost dirty guard")
	}
	if !f.active.Undo() || copy.Text() != "disk\n" {
		t.Fatal("reopen lost shared history")
	}
}

func TestReopenDirtyCancelAndDiscardDoNotKeepText(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("discard this draft")
	a.closeFile(f, d)
	tt.Frame()
	if len(f.closedTabs) != 0 || f.pendingClose != d {
		t.Fatal("unconfirmed close entered history")
	}
	if e := tt.Click("Cancel"); e != nil {
		t.Fatal(e)
	}
	if len(f.closedTabs) != 0 || d.Text() != "discard this draft" {
		t.Fatal("cancel changed history/buffer")
	}
	a.closeFile(f, d)
	tt.Frame()
	if e := tt.Click("Discard buffer"); e != nil {
		t.Fatal(e)
	}
	if len(f.closedTabs) != 1 {
		t.Fatal("confirmed close not remembered")
	}
	a.reopenClosed()
	pump(func() bool { return f.active != nil && f.reopening == nil })
	if f.active.Dirty() || f.active.Text() != "disk\n" {
		t.Fatal("discarded draft resurrected")
	}
}

func TestReopenSkipsMissingFileAndPreservesImageAndPreview(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.closeFile(f, d)
	missing := filepath.Join(f.root, "gone.txt")
	if e := os.WriteFile(missing, []byte("gone"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, missing)
	pump(func() bool { return f.active != nil && f.active.Path() == missing })
	a.closeFile(f, f.active)
	if e := os.Remove(missing); e != nil {
		t.Fatal(e)
	}
	a.reopenClosed()
	pump(func() bool { return f.active != nil && f.reopening == nil })
	if f.active.Path() != d.Path() || len(f.columns) != 1 || len(f.columns[0].tabs) != 1 || f.columns[0].active != f.active {
		t.Fatal("missing-file skip created empty column")
	}
	path := filepath.Join(f.root, "readme.md")
	if e := os.WriteFile(path, []byte("# Preview\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active.Path() == path })
	a.markdownState(f, f.active).enabled = true
	a.closeFile(f, f.active)
	tt.Frame()
	a.reopenClosed()
	pump(func() bool { return f.active != nil && f.active.Path() == path && f.reopening == nil })
	if !f.previews[f.active].enabled {
		t.Fatal("Markdown preview not restored")
	}
	imagePath := filepath.Join(f.root, "picture.png")
	writeImageFixture(t, imagePath, 24, 16)
	a.openFile(f, imagePath)
	pump(func() bool { return f.activeImage != nil && f.activeImage.image != nil })
	a.closeImageTab(f, f.activeImage)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	pump(func() bool { return f.activeImage != nil && f.reopening == nil })
	if f.activeImage.path != imagePath || f.activeImage.image.Width != 24 {
		t.Fatal("image not reopened")
	}
}

func TestReopenHistoryScopeBoundsAndCancel(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.closeFile(f, d)
	a.reopenClosed()
	a.cancelReopen(f)
	if f.reopening != nil || len(f.closedTabs) != 1 {
		t.Fatal("canceled read lost descriptor")
	}
	a.openFile(f, filepath.Join(f.root, "code.txt"))
	pump(func() bool { return f.active != nil && len(f.opening) == 0 })
	if len(f.docs) != 1 || len(f.closedTabs) != 1 {
		t.Fatal("late reopen changed explicit open")
	}
	for range 40 {
		keepClosed(f, closedFile{tab: settings.Tab{File: "bounded"}})
	}
	if len(f.closedTabs) != maxClosedTabs {
		t.Fatal("closed history unbounded")
	}
	other := &fileWorkspace{root: t.TempDir()}
	if len(other.closedTabs) != 0 {
		t.Fatal("history leaked across workspaces")
	}
	// An invalid history path still goes through the regular path validator.
	f.closedTabs = []closedFile{{tab: settings.Tab{File: filepath.Join(f.root, ".git", "config")}}}
	failures := a.failures
	a.reopenClosed()
	pump(func() bool { return f.reopening == nil })
	if a.failures == failures || len(f.docs) != 1 {
		t.Fatal("Git metadata reopened")
	}
}

func TestReopenMacroWaitsForReadAndRecreatedColumn(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.splitFileRight()
	tt.Frame()
	for len(f.columns) > 0 {
		a.closeFile(f, f.columns[0].active)
	}
	a.startCommandMacro(json.RawMessage(`{"commands":["file.reopenClosed","file.reopenClosed",{"command":"type","args":{"text":"macro"}},"file.save"]}`), placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && !a.anySaving() && f.reopening == nil })
	if len(f.columns) != 2 || f.active == nil || f.active.Dirty() || !strings.Contains(f.active.Text(), "macro") {
		t.Fatal("macro did not restore column", a.status)
	}
	if data, e := os.ReadFile(f.active.Path()); e != nil || string(data) != f.active.Text() {
		t.Fatal("macro did not finish save", e)
	}
}
