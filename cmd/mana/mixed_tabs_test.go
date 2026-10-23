// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Drag/reorder/restore extends pinned Mayoi columns_test.go and tabs.go.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestMixedTabsNativeDragCycleCloseReopenAndRestore(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep unsaved mixed tabs\n")
	col := f.currentColumn()
	s := a.shellPlaceholder(f)
	a.terminalToColumn(f, s, col)
	diff := a.addDiffTab(f, col, scmChoice{all: true, key: "all"}, settings.Tab{})
	a.showDiffTab(f, col, diff)
	tt.Frame()
	pump(func() bool { return diff.state.review != nil && !diff.state.reviewRunning })
	order := []columnTab{{doc: d}, {term: s}, {diff: diff}}
	if !slices.Equal(col.orderedTabs(), order) {
		t.Fatal("initial mixed order", col.orderedTabs())
	}
	// Drag the actual rendered Changes tab before the text tab.
	from, ok := tt.Find("▸ Changes")
	if !ok {
		t.Fatal("diff tab not rendered")
	}
	to, ok := tt.Find("● code.txt")
	if !ok {
		t.Fatal("text tab not rendered")
	}
	sx, sy := from.X+from.W/2, from.Y+from.H/2
	tx, ty := to.X+to.W/2, to.Y+to.H/2
	tt.Press(sx, sy)
	tt.Move(sx+12, sy)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
	pump(func() bool { return col.orderedTabs()[0].diff == diff })
	order = []columnTab{{diff: diff}, {doc: d}, {term: s}}
	if !slices.Equal(col.orderedTabs(), order) {
		t.Fatal("rendered drag lost mixed order", col.orderedTabs())
	}
	if path := os.Getenv("MANA_MIXED_TABS_SHOT"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	a.cycleFile(1)
	if _, active := a.activeDocument(); active != d {
		t.Fatal("cycle did not follow visual order")
	}
	a.cycleFile(1)
	if a.activeTerminalTab() != s {
		t.Fatal("cycle skipped terminal")
	}
	a.closeDiffTab(f, diff)
	a.reopenClosed()
	reopened := a.activeDiffTab()
	if reopened == nil || col.orderedTabs()[0].diff != reopened {
		t.Fatal("reopen lost mixed position")
	}
	if !d.Dirty() || d.Text() != "keep unsaved mixed tabs\n" {
		t.Fatal("tab drag wrote dirty buffer")
	}
	cols, active, _ := a.snapshotFileLayout(f)
	if cols[0].Tabs[0].Diff != "mana:all" || cols[0].Tabs[1].File != "code.txt" || !cols[0].Tabs[2].Terminal {
		t.Fatal("saved order differs from visible order", cols)
	}
	// Restoration only opens the saved shell as Ready; no process is launched.
	a.settings.Sessions[f.root] = &settings.Session{Columns: cols, Column: active}
	fresh := &fileWorkspace{root: f.root, layout: &fileLayout{}}
	b := &application{project: f.root, showFiles: true, settings: a.settings, files: map[string]*fileWorkspace{f.root: fresh}}
	b.applyFileLayout(fresh, *a.settings.Sessions[f.root], nil, nil, 0)
	defer func() {
		for _, t := range fresh.diffTabs {
			t.close()
		}
	}()
	if tabs := fresh.columns[0].orderedTabs(); len(tabs) != 2 || tabs[0].diff == nil || tabs[1].term == nil || tabs[1].term.term != nil || tabs[1].term.running {
		t.Fatal("restored mixed order/process changed", tabs)
	}
}

func TestMixedTabsLegacyImageCycleDoesNotCloseHiddenTerminal(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep image/terminal buffer\n")
	s := a.shellPlaceholder(f)
	a.terminalToColumn(f, s, f.currentColumn())
	path := filepath.Join(f.root, "mixed-image.png")
	writeImageFixture(t, path, 32, 16)
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && f.activeImage.image != nil })
	image := f.activeImage
	a.cycleFile(-1)
	tt.Frame()
	if f.activeImage != nil || a.activeTerminalTab() != s {
		t.Fatal("image cycle skipped owning terminal")
	}
	a.cycleFile(1)
	tt.Frame()
	if f.activeImage != image || a.activeTerminalTab() != nil {
		t.Fatal("image exposed hidden terminal commands")
	}
	if !a.runCommand("file.close") || f.activeImage != nil || terminalColumn(f, s) == nil || !d.Dirty() {
		t.Fatal("closing image closed terminal or buffer")
	}
}

func TestMixedTabsStableOrderDoesNotAllocate(t *testing.T) {
	col := &fileColumn{}
	for range 10 {
		col.tabs = append(col.tabs, &editor.Document{})
		col.terminals = append(col.terminals, &sessionView{})
		col.diffs = append(col.diffs, &diffTab{})
	}
	col.orderedTabs()
	if allocations := testing.AllocsPerRun(100, func() { col.orderedTabs() }); allocations != 0 {
		t.Fatal("stable tab order allocated per frame", allocations)
	}
	extra := &editor.Document{}
	col.tabs = append(col.tabs, extra)
	if tabs := col.orderedTabs(); len(tabs) != 31 || tabs[30].doc != extra {
		t.Fatal("new ownership was omitted")
	}
	col.tabs = slices.Delete(col.tabs, 0, 1)
	if len(col.orderedTabs()) != 30 {
		t.Fatal("closed ownership remained in order")
	}
}

func TestMixedTabsNilOpenTargetDoesNotReplaceExistingColumns(t *testing.T) {
	a, f, d, _, _ := keyEditor(t)
	a.splitFileRight()
	left, right := f.columns[0], f.columns[1]
	a.showDocumentIn(f, nil, d, false)
	if len(f.columns) != 2 || f.columns[0] != left || f.columns[1] != right {
		t.Fatal("late nil-target open replaced existing columns")
	}
}

func TestMixedTabsNativeTerminalDragSplitsAndReturnsWithoutReplacingVT(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep terminal drag buffer\n")
	left := f.currentColumn()
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "mixed-drag-vt", Name: "Live", Dir: f.root, Project: f.root}, term: term, running: true, generation: 9}
	f.terminals = append(f.terminals, s)
	a.terminalToColumn(f, s, left)
	a.showDocumentIn(f, left, d, true)
	tt.Frame()
	drag := func(source, target string) {
		t.Helper()
		from, ok := tt.Find(source)
		if !ok {
			t.Fatal("drag source absent", source)
		}
		x, y := from.X+from.W/2, from.Y+from.H/2
		tt.Press(x, y)
		tt.Move(x+12, y)
		tt.Frame() // editor-edge zones appear on the next drag frame
		to, ok := tt.Find(target)
		if !ok {
			t.Fatal("drag zone absent", target)
		}
		x, y = to.X+to.W/2, to.Y+to.H/2
		tt.Move(x, y)
		tt.Release(x, y)
	}
	drag("Terminal · Live", "Drop tab in new right column")
	pump(func() bool { return len(f.columns) == 2 && terminalColumn(f, s) != left })
	check := func(text string) {
		t.Helper()
		if s.term != term || !s.running || s.generation != 9 || !d.Dirty() || d.Text() != "keep terminal drag buffer\n" {
			t.Fatal("drag replaced terminal or dirty buffer")
		}
		tt.Type(text)
		select {
		case input := <-wire.input:
			if string(input) != text {
				t.Fatal("wrong terminal input", string(input))
			}
		case <-time.After(time.Second):
			t.Fatal("moved terminal lost input focus")
		}
	}
	check("x")
	drag("▸ Terminal · Live", "Drop tab into column")
	pump(func() bool { return terminalColumn(f, s) == left && len(f.columns) == 1 })
	check("y")
}

func TestMixedTabsRejectStaleAndForeignDrops(t *testing.T) {
	a, f, d, _, _ := keyEditor(t)
	col := f.currentColumn()
	before := slices.Clone(col.orderedTabs())
	a.dropMixedTab(f, &fileColumn{}, columnTab{doc: d}, 0)
	other := &fileWorkspace{root: t.TempDir()}
	a.dropMixedTab(other, col, columnTab{doc: d}, 0)
	if !slices.Equal(before, col.orderedTabs()) {
		t.Fatal("foreign/stale drop modified source")
	}
	// An already-queued drop after closing the workspace is ignored.
	f.closed = true
	a.dropMixedTab(f, col, columnTab{doc: d}, 0)
	f.closed = false
	if !slices.Equal(before, col.orderedTabs()) {
		t.Fatal("closed workspace accepted drop")
	}
}

func TestMixedTabsMovingDuplicateKeepsUnsavedBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "clean before shared buffer"}} {
		if _, err := workspace.Git(f.root, args...); err != nil {
			t.Fatal(err)
		}
	}
	d.SetText("shared dirty buffer\n")
	a.splitFileRight()
	left, right := f.columns[0], f.columns[1]
	copy := right.active
	a.dropMixedTab(f, right, columnTab{doc: d}, 0)
	tt.Frame()
	if len(right.tabs) != 1 || right.active != copy || !copy.Dirty() || copy.Text() != "shared dirty buffer\n" || f.currentColumn() != right {
		t.Fatal("duplicate move lost shared dirty buffer")
	}
	if slices.Contains(f.columns, left) && len(left.orderedTabs()) != 0 {
		t.Fatal("duplicate source tab remained")
	}
	if !a.runCommand("git.openChanges") {
		t.Fatal("shared buffer diff unavailable")
	}
	g := requireChangesTab(t, a)
	tt.Frame()
	pump(func() bool {
		if g.review == nil || g.review.reviewModel == nil || g.reviewRunning {
			return false
		}
		for _, file := range g.review.reviewModel.Files {
			if file.Path == "code.txt" && file.New == copy.Text() {
				return true
			}
		}
		return false
	})
}
