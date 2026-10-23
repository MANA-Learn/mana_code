package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestNativeListRestoresFractionalAnchorAndClamps(t *testing.T) {
	var state ui.ListState
	n := 500
	tt := ui.NewTester(func(c *ui.Context) {
		ui.List(c, &state, n, func(i int) { ui.Text(c, fmt.Sprint(i)).Height(24) }).Fill()
	}, 400, 240)
	tt.Frame()
	state.RestorePosition(200, 7.5)
	tt.Frame()
	if row, inset, ok := state.ViewPosition(); !ok || row != 200 || math.Abs(inset-7.5) > .01 {
		t.Fatal("fractional anchor not restored", row, inset, ok)
	}
	state.RestorePosition(200, math.NaN())
	tt.Frame()
	if row, inset, _ := state.ViewPosition(); row != 200 || math.Abs(inset-7.5) > .01 {
		t.Fatal("invalid inset changed position", row, inset)
	}
	n = 10
	state.RestorePosition(200, 7.5)
	tt.Frame()
	if row, _, _ := state.ViewPosition(); row < 0 || row >= n {
		t.Fatal("shorter list did not clamp anchor", row)
	}
	n = 500
	state.ScrollTo(150, ui.Start)
	tt.Frame()
	if row, inset, _ := state.ViewPosition(); row != 150 || math.Abs(inset) > .01 {
		t.Fatal("existing ScrollTo request changed", row, inset)
	}
	state.ScrollIntoView(140)
	tt.Frame()
	if first, last := state.Visible(); first > 140 || last < 140 {
		t.Fatal("existing near request changed", first, last)
	}
	state.ScrollToEnd()
	tt.Frame()
	if !state.AtEnd() {
		t.Fatal("existing end request changed")
	}
}

func TestDiffPositionCloseReopenSplitAndRestart(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	body := strings.Repeat("private source text\n", 100)
	for i := range 12 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("position-%02d.txt", i)), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, root)
	path := filepath.Join(root, "position-08.txt")
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	if !a.runCommand("git.openChanges") {
		t.Fatal("Open Changes unavailable")
	}
	tab := a.activeDiffTab()
	tt.Frame()
	pump(func() bool {
		g := tab.state
		return g.review != nil && !g.reviewRunning && g.revealPath == "" && g.review.reviewRevealPath == ""
	})
	view := tab.state.review
	at := -1
	for i, row := range view.reviewRows() {
		if view.reviewModel.Files[row.File].Path == "position-08.txt" && row.Kind == "line" && row.New == 40 {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatal("target line not loaded")
	}
	view.reviewCursor = at + 2
	view.reviewList.RestorePosition(at, 7.5)
	tt.Frame()
	tt.Frame()
	check := func(tab *diffTab) {
		t.Helper()
		v := tab.state.review
		row, inset, ok := v.reviewList.ViewPosition()
		p := captureDiffPosition(v, row, inset)
		if !ok || p == nil || p.Path != "position-08.txt" || p.New != 40 || math.Abs(p.Inset-7.5) > .01 {
			t.Fatal("diff lost file/line/pixel anchor", p, ok)
		}
		if p := captureDiffPosition(v, v.reviewCursor, 0); p == nil || p.Path != "position-08.txt" || p.New != 42 {
			t.Fatal("diff lost caret", p)
		}
	}
	check(tab)
	state := tab.viewState(f)
	encoded, err := json.Marshal(state)
	if err != nil || state.DiffScroll == nil || state.DiffCaret == nil || strings.Contains(string(encoded), "private source text") {
		t.Fatal("position state missing or contains source", err, string(encoded))
	}
	a.closeDiffTab(f, tab)
	a.reopenClosed()
	tab = a.activeDiffTab()
	tt.Frame()
	pump(func() bool { return tab.positionRestored && tab.state.review != nil && !tab.state.reviewRunning })
	check(tab)
	tab.state.review.reviewFull = true
	if !a.runCommand("view.splitRight") {
		t.Fatal("diff split unavailable")
	}
	copy := a.activeDiffTab()
	if copy == tab || len(f.columns) != 2 {
		t.Fatal("split did not create an independent diff")
	}
	tt.Frame()
	pump(func() bool { return copy.positionRestored && copy.state.review != nil && !copy.state.reviewRunning })
	check(copy)
	if copy.state.live == tab.state.live || copy.state.review == tab.state.review || !copy.state.review.reviewFull {
		t.Fatal("split shared mutable review state")
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	a.settings = settings.Load(a.settings.Path())
	f.close()
	delete(a.files, root)
	f = a.fileSpace()
	defer f.close()
	a.beginFileLayout(f)
	pump(func() bool {
		if !f.layout.loaded || len(f.diffTabs) != 2 {
			return false
		}
		for _, t := range f.diffTabs {
			if !t.positionRestored || t.state.review == nil || t.state.reviewRunning {
				return false
			}
		}
		return true
	})
	for _, tab := range f.diffTabs {
		check(tab)
	}
	// Explicit Open Changes is a new navigation request, not a request to
	// restore the prior scrolled position of the reused tab.
	a.openFile(f, path)
	pump(func() bool { return a.activeDiffTab() == nil && f.active != nil })
	if !a.runCommand("git.openChanges") {
		t.Fatal("explicit reveal unavailable")
	}
	target := a.activeDiffTab()
	tt.Frame()
	pump(func() bool {
		g := target.state
		return !g.reviewRunning && g.revealPath == "" && g.review.reviewRevealPath == ""
	})
	v := target.state.review
	row := v.reviewRows()[v.reviewCursor]
	if row.Kind != "file" || v.reviewModel.Files[row.File].Path != "position-08.txt" {
		t.Fatal("saved scroll overrode explicit reveal", row)
	}
}

func TestDiffPositionRejectsEscapedAndInvalidOffsets(t *testing.T) {
	f := &fileWorkspace{root: t.TempDir()}
	for _, p := range []*settings.DiffPosition{nil, {Path: "../outside"}, {Path: ".git/HEAD"}, {Path: "file.txt", Inset: math.NaN()}, {Path: "file.txt", Inset: math.Inf(1)}, {Path: "file.txt", Inset: 2_000_000}} {
		if validDiffPosition(f, p) {
			t.Fatal("invalid saved anchor accepted", p)
		}
	}
}
