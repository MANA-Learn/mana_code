// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi git_test.go's wrapped-diff/keepTopRow flow to MANA's
// original-row model and MyGo native rich-text layout.
package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/settings"
)

func TestDiffWrapNativeLayoutKeepsAlignedRowsAndOriginalExcerpt(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.settings.WordWrap = false
	text := strings.Repeat("中文 😀 long-word ", 18) + "END_OF_LONG_LINE"
	in := []review.Input{{Path: "code.txt", Layer: "Unstaged", Old: "short old\nnext old\n", New: text + "\nnext new\n", OldExists: true, NewExists: true}}
	s := newSCMReview(f.root)
	setReviewLayout(s, "split")
	s.reviewInputs, s.reviewModel = in, review.Build(in, true, nil)
	s.reviewKeys, s.reviewInlineKeys = reviewRowKeys(s.reviewModel, s.reviewModel.Split), reviewRowKeys(s.reviewModel, s.reviewModel.Unified)
	f.sourceControl().review, a.scmVisible = s, true
	tt := ui.NewTester(func(c *ui.Context) {
		a.services = c.Services()
		ui.Column(c).Fill().TextColor(a.pal.Text).Children(func() { a.splitDiffView(c, s) })
	}, 720, 1000)
	tt.Frame()
	before, ok := tt.Find(text)
	if !ok {
		t.Fatal("new diff line missing")
	}
	model := s.reviewModel
	if !a.runCommand("view.wordWrapTab") {
		t.Fatal("diff wrap command unavailable")
	}
	for range 4 {
		tt.Frame()
	}
	after, ok := tt.Find(text)
	if !ok || after.H <= before.H*2 || after.W > 292 {
		t.Fatal("native diff text did not wrap", before, after)
	}
	left, leftOK := tt.Find("Diff old cell code.txt:1")
	right, rightOK := tt.Find("Diff new cell code.txt:1")
	if !leftOK || !rightOK || left.Y != right.Y || left.H != right.H {
		t.Fatal("split sides lost logical row alignment", left, right)
	}
	if model != s.reviewModel {
		t.Fatal("wrapping rebuilt the underlying diff")
	}
	if out := os.Getenv("MANA_DIFF_WRAP_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	row := -1
	for i, r := range s.reviewRows() {
		if r.Kind == "line" && r.New == 0 {
			row = i
			break
		}
	}
	selectReviewLine(s, row, 0)
	a.copyReviewExcerpt()
	if !strings.Contains(tt.Clipboard(), text) {
		t.Fatal("wrapped excerpt inserted visual line breaks or clipped text")
	}
	setReviewLayout(s, "inline")
	for range 3 {
		tt.Frame()
	}
	inline, ok := tt.Find(text)
	if !ok || inline.H <= before.H {
		t.Fatal("inline diff did not retain word wrap", inline)
	}
	if err := tt.RightClick(text); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Add Review Comment"); err != nil {
		t.Fatal(err)
	}
	draft := a.reviewSpace(f.root).draft
	if draft == nil || draft.Path != "code.txt" || draft.From != 0 || draft.To != 1 || draft.OldSide {
		t.Fatal("wrapped line comment lost its original logical range", draft)
	}
}

func TestDiffWrapTabOverridePersistsAndGlobalChangeClearsLazyOverride(t *testing.T) {
	a, f, _, tt, _ := keyEditor(t)
	a.settings.WordWrap = false
	col := f.currentColumn()
	first := a.addDiffTab(f, col, scmChoice{all: true, key: "wrap-first"}, settings.Tab{Diff: "mana:all"})
	first.state.review = newSCMReview(f.root)
	a.showDiffTab(f, col, first)
	if !a.runCommand("view.wordWrapTab") || !a.reviewWraps(first.state.review) {
		t.Fatal("diff tab did not get an independent override")
	}
	saved := first.viewState(f)
	if saved.Wrap == nil || !*saved.Wrap || a.settings.WordWrap {
		t.Fatal("diff override changed settings or was not saved")
	}
	second := a.addDiffTab(f, col, scmChoice{all: true, key: "wrap-second"}, saved)
	if second.saved.Wrap == nil || !*second.saved.Wrap {
		t.Fatal("saved diff override lost before lazy content load")
	}
	a.showDiffTab(f, col, first)
	a.closeDiffTab(f, first)
	a.reopenClosed()
	first = a.activeDiffTab()
	if first == nil || first.saved.Wrap == nil || !*first.saved.Wrap {
		t.Fatal("close/reopen lost diff wrap override")
	}
	// The global setting advances WrapGen and supersedes even a lazy tab.
	a.changePreference(func(p *settings.Prefs) { p.WordWrap = true })
	tt.Frame()
	if first.viewState(f).Wrap != nil || second.viewState(f).Wrap != nil {
		t.Fatal("global wrap change did not clear live/lazy overrides")
	}
	if !a.reviewWraps(first.state.review) {
		t.Fatal("diff stopped following global word wrap")
	}
}

func TestDiffWrapKeepsLogicalScrollAnchorAcrossResizeAndLayout(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.settings.WordWrap = false
	var oldText, newText strings.Builder
	for i := range 200 {
		fmt.Fprintf(&oldText, "line %03d %s old\n", i, strings.Repeat("word ", 24))
		fmt.Fprintf(&newText, "line %03d %s new\n", i, strings.Repeat("word ", 24))
	}
	s := newSCMReview(f.root)
	setReviewLayout(s, "split")
	in := []review.Input{{Path: "code.txt", Old: oldText.String(), New: newText.String(), OldExists: true, NewExists: true}}
	s.reviewInputs, s.reviewModel = in, review.Build(in, true, nil)
	tt := ui.NewTester(func(c *ui.Context) { a.splitDiffView(c, s) }, 720, 500)
	tt.Frame()
	target := -1
	for i, row := range s.reviewRows() {
		if row.Kind == "line" && row.New == 60 {
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatal("fixture line missing")
	}
	s.reviewList.RestorePosition(target, 4)
	for range 3 {
		tt.Frame()
	}
	want := 60
	check := func() {
		t.Helper()
		row, _, ok := s.reviewList.ViewPosition()
		rows := s.reviewRows()
		if !ok || row < 0 || row >= len(rows) || rows[row].New != want {
			t.Fatal("reflow moved logical top line", row)
		}
	}
	check()
	a.toggleReviewWrap(s)
	for range 6 {
		tt.Frame()
	}
	check()
	tt.SetSize(480, 500)
	for range 6 {
		tt.Frame()
	}
	check()
	for i, row := range s.reviewRows() {
		if row.Kind == "line" && row.New == 90 {
			s.reviewList.ScrollTo(i, ui.Start)
			break
		}
	}
	want = 90
	tt.SetSize(640, 500)
	for range 6 {
		tt.Frame()
	}
	check()
	setReviewLayout(s, "inline")
	for range 6 {
		tt.Frame()
	}
	check()
	a.toggleReviewWrap(s)
	for range 6 {
		tt.Frame()
	}
	check()
}

func TestDiffHorizontalRangeAndWrapReset(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.settings.WordWrap = false
	text := strings.Repeat("W中😀\t", 90) + "END_OF_LONG_LINE"
	s := newSCMReview(f.root)
	setReviewLayout(s, "split")
	in := []review.Input{{Path: "code.txt", Old: "short\n", New: text + "\n", OldExists: true, NewExists: true}}
	s.reviewInputs, s.reviewModel = in, review.Build(in, true, nil)
	var needed float32
	tt := ui.NewTester(func(c *ui.Context) {
		font, size, _, weight, features := a.reviewStyle()
		needed, _ = c.MeasureText(0, ui.Span{Text: shownDiffLine(text), Font: font, Size: size, Weight: max(weight, 700), Features: strings.Join(features, ",")})
		ui.Column(c).Fill().TextColor(a.pal.Text).Children(func() { a.splitDiffView(c, s) })
	}, 720, 1000)
	for range 3 {
		tt.Frame()
	}
	cell, ok := tt.Find("Diff new cell code.txt:1")
	if !ok || cell.X < 350 || cell.X > 375 || cell.W > 360 || s.reviewHorizontal.MaxX < needed-(cell.W-68) {
		t.Fatal("bounded long line exceeds its horizontal scroll range or moved the divider", cell, needed, s.reviewHorizontal.MaxX)
	}
	if _, ok := tt.Find(shownDiffLine(text)); !ok {
		t.Fatal("long line is not available for text actions")
	}
	before := tt.Image()
	tt.Scroll(600, 200, needed-(cell.W-68), 0)
	for range 3 {
		tt.Frame()
	}
	scrolled, ok := tt.Find("Diff new cell code.txt:1")
	if !ok || scrolled.X != cell.X || s.reviewHorizontal.X < needed-(cell.W-68) {
		t.Fatal("horizontal wheel moved the divider or did not reach long-line content", cell, scrolled, s.reviewHorizontal.X)
	}
	after, ok := tt.Find(shownDiffLine(text))
	if !ok || after.W <= 0 {
		t.Fatal("long-line tail is outside the viewport", after)
	}
	changed := 0
	painted := tt.Image()
	for y := int(cell.Y); y < int(cell.Y+cell.H); y++ {
		for x := int(cell.X + 68); x < int(cell.X+cell.W); x++ {
			if before.At(x, y) != painted.At(x, y) {
				changed++
			}
		}
	}
	if changed < 10 {
		t.Fatal("scrollbar changed without repainting native text", changed)
	}
	if out := os.Getenv("MANA_DIFF_HORIZONTAL_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	a.toggleReviewWrap(s)
	for range 6 {
		tt.Frame()
	}
	wrapped, ok := tt.Find("Diff new cell code.txt:1")
	if !ok || wrapped.X < 0 || wrapped.W > 360 || wrapped.H <= cell.H || s.reviewHorizontal.X != 0 || s.reviewHorizontal.MaxX != 0 {
		t.Fatal("wrap retained stale horizontal extent or offset", wrapped)
	}
}
