// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/editing_test.go.
// MANA adaptation: standalone 800x600 harness, per-view font and viewport.
package editor

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/linediff"
	"os"
	"strings"
	"testing"
	"time"
)

func longGo(n int) string {
	var b strings.Builder
	b.WriteString("package p\n")
	for i := range n {
		fmt.Fprintf(&b, "\nfunc f%d() {\n\tif x {\n\t\tfor {\n", i)
		for k := range 12 {
			fmt.Fprintf(&b, "\t\t\ty%d()\n", k)
		}
		b.WriteString("\t\t}\n\t}\n}\n")
	}
	return b.String()
}

func viewTop(hs *harness, d *editor) int {
	return int((d.vscroll.Y-8)/d.font.lineH + 0.5)
}

// Moving the caret within the view leaves the view where it is, and
// moving it past the bottom scrolls a line at a time.
func TestCaretMovesKeepTheView(t *testing.T) {
	hs, d := editHarness(t, "long.go", longGo(40))
	d.vscroll.Focus()
	hs.settle()
	lineH := d.font.lineH
	r, ok := hs.tt.TextCaret()
	if !ok {
		t.Fatal("no caret")
	}
	// The caret is on the first line: the view is from there to the
	// status bar.
	rows := int((600 - r.Y) / lineH)
	for i := range rows - 2 {
		hs.key(0, ui.KeyDown)
		if top := viewTop(hs, d); top != 0 {
			t.Fatalf("down %d: scrolled to line %d", i+1, top)
		}
	}
	for _, k := range []int{3, 10, 1, 20} {
		hs.tt.ClickAt(r.X+40, r.Y+float32(k)*lineH+lineH/2)
		hs.settle()
		if top, line := viewTop(hs, d), lineOf(d); top != 0 || line != k {
			t.Fatalf("click on row %d: caret on line %d, scrolled to line %d", k, line, top)
		}
	}
	for range rows {
		hs.key(0, ui.KeyDown)
	}
	for i := range 3 {
		was := viewTop(hs, d)
		hs.key(0, ui.KeyDown)
		if top := viewTop(hs, d); top != was+1 {
			t.Fatalf("down %d past the bottom: scrolled from line %d to %d", i+1, was, top)
		}
	}
}

// Moving the caret up past the lines that stick scrolls it out from
// under them.
func TestCaretStaysBelowStickyLines(t *testing.T) {
	hs, d := editHarness(t, "long.go", longGo(40))
	d.vscroll.Focus()
	lineH := d.font.lineH
	// The view starts deep in a function, the caret further down.
	s := d.buf.Snapshot()
	at, _ := s.LineRange(19*5 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*lineH
	hs.settle()
	for i := range 12 {
		hs.key(0, ui.KeyUp)
		if len(d.sticky) == 0 {
			continue
		}
		y := 8 + float32(lineOf(d))*lineH - d.vscroll.Y
		if y < float32(len(d.sticky))*lineH {
			t.Fatalf("up %d: caret on line %d under %d lines that stick, view at line %d", i+1, lineOf(d), len(d.sticky), viewTop(hs, d))
		}
	}
}

func lineOf(d *editor) int {
	s := d.buf.Snapshot()
	return s.LineAt(min(d.sel[1], s.Len()))
}

func TestStickyRowsClickScopeAndKeepPlainTextUnstuck(t *testing.T) {
	hs, d := editHarness(t, "long.go", longGo(40))
	at, _ := d.buf.Snapshot().LineRange(19*5 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*d.font.lineH
	hs.settle()
	if len(d.sticky) == 0 {
		t.Fatal("no sticky rows")
	}
	line := d.sticky[0]
	if path := os.Getenv("MANA_STICKY_SHOT"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, hs.tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
	hs.doc.SetReadOnly(true)
	r, ok := hs.tt.Find("Editor long.go")
	if !ok {
		t.Fatal("editor missing")
	}
	hs.tt.ClickAt(r.X+150, r.Y+d.font.lineH/2)
	hs.settle()
	if lineOf(d) != line {
		t.Fatalf("sticky click: line %d, want %d", lineOf(d), line)
	}
	if d.buf.String() != longGo(40) || d.dirty() {
		t.Fatal("navigation changed text")
	}
	plain, p := editHarness(t, "plain.txt", longGo(40))
	p.vscroll.Y = 300
	plain.settle()
	if len(p.sticky) != 0 {
		t.Fatal("plain text stuck")
	}
}

func TestGoToCaretUsesThirdOfViewport(t *testing.T) {
	hs, d := editHarness(t, "long.go", longGo(40))
	s := d.buf.Snapshot()
	at, _ := s.LineRange(250)
	hs.place(d, at, at)
	r, ok := hs.tt.Find("Editor long.go")
	if !ok {
		t.Fatal("editor missing")
	}
	y := 8 + float32(250)*d.font.lineH - d.vscroll.Y
	if delta := y - r.H/3; delta < -d.font.lineH || delta > d.font.lineH {
		t.Fatalf("jump caret y=%v, viewport=%v", y, r.H)
	}
}

func TestWrappedCaretRevealsEndAndDistantLine(t *testing.T) {
	var b strings.Builder
	for i := range 300 {
		fmt.Fprintf(&b, "// %d %s\n", i, strings.Repeat("wrap me please ", 30))
	}
	b.WriteString("last")
	hs, d := editHarness(t, "w.txt", b.String())
	hs.doc.ToggleWrap()
	settleViewport(hs)
	s := d.buf.Snapshot()
	for _, at := range []int{s.Len(), 0, func() int { at, _ := s.LineRange(199); return at }()} {
		hs.place(d, at, at)
		settleViewport(hs)
		g := geometry{lines: &d.lines, lineH: d.font.lineH, n: s.LineCount()}
		line := s.LineAt(at)
		start, _ := s.LineRange(line)
		y := 8 + g.top(line) + float32(g.row(line, at-start))*d.font.lineH - d.vscroll.Y
		r, ok := hs.tt.Find("Editor w.txt")
		if !ok {
			t.Fatal("wrapped editor missing")
		}
		if y < 0 || y+d.font.lineH > r.H {
			caret, seen := hs.tt.TextCaret()
			t.Fatalf("caret %d not visible: %v in %v, scroll=%v/%v lineH=%v top=%v height=%v actual=%v/%v", at, y, r, d.vscroll.Y, d.vscroll.MaxY, d.font.lineH, g.top(line), g.height(), caret, seen)
		}
	}
}

// Same settling budget as pinned app_test.go: wrapped row estimates converge
// as the destination becomes visible. The lightweight editing harness is 3 frames.
func settleViewport(hs *harness) {
	for range 30 {
		hs.tt.Advance(16 * time.Millisecond)
		hs.tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	hs.tt.Frame()
}

// MANA extension: a pending explicit reveal must not undo a manual scroll.
func TestWrappedRevealYieldsToUserScrollAndParking(t *testing.T) {
	hs, d := editHarness(t, "wrap.go", strings.Repeat("// "+strings.Repeat("word ", 100)+"\n", 300))
	hs.doc.ToggleWrap()
	settleViewport(hs)
	at, _ := d.buf.Snapshot().LineRange(200)
	d.selectRange(at, at, false)
	hs.tt.Advance(16 * time.Millisecond)
	hs.tt.Frame()
	if d.revealFrame == 0 {
		t.Fatal("wrapped jump did not schedule next-layout reveal")
	}
	before := d.vscroll.Y
	hs.tt.Scroll(300, 200, 0, -250)
	if d.revealFrame != 0 {
		t.Fatal("user scroll retained deferred reveal")
	}
	hs.tt.Advance(16 * time.Millisecond)
	hs.tt.Frame()
	if d.vscroll.Y >= before {
		t.Fatal("user scroll was forced back to caret")
	}
	d.selectRange(at, at, false)
	hs.tt.Advance(16 * time.Millisecond)
	hs.tt.Frame()
	hs.doc.Park()
	if d.revealFrame != 0 {
		t.Fatal("hidden view retained deferred reveal")
	}
}

func TestStickyRowsRefreshAfterSharedBufferEdit(t *testing.T) {
	hs, d := editHarness(t, "cached.go", longGo(40))
	at, _ := d.buf.Snapshot().LineRange(19*5 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*d.font.lineH
	hs.settle()
	if len(d.sticky) == 0 {
		t.Fatal("no sticky rows")
	}
	line := d.sticky[0]
	snap := d.buf.Snapshot()
	start, end := snap.LineRange(line)
	old := snap.Slice(start, end)
	fork := hs.doc.Fork()
	defer fork.CloseView()
	fork.SetText(strings.Replace(hs.doc.Text(), old, strings.Replace(old, "func ", "func changed_", 1), 1))
	hs.settle()
	var painted strings.Builder
	for _, row := range d.stuck.out {
		for _, span := range row.spans {
			painted.WriteString(span.Text)
		}
	}
	if !strings.Contains(painted.String(), "changed_") {
		t.Fatalf("stale sticky text after sibling edit: %q", painted.String())
	}
}

func TestStickyRowsKeepCoveredReviewAndGitMarkersOutOfClickTarget(t *testing.T) {
	hs, d := editHarness(t, "marks.go", longGo(40))
	at, _ := d.buf.Snapshot().LineRange(19*5 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*d.font.lineH
	hs.settle()
	if len(d.sticky) == 0 {
		t.Fatal("no sticky rows")
	}
	line := int((d.vscroll.Y - 8) / d.font.lineH)
	hs.doc.SetReviewHints([]ReviewHint{{ID: "covered", Text: "covered review", From: line, To: line}}, nil, nil)
	hs.doc.changes.Version = d.buf.Version()
	hs.doc.changes.Hunks = []linediff.Hunk{{B: line, BLen: 8}}
	hs.settle()
	if _, ok := hs.tt.Find("Review comment marker covered"); ok {
		t.Fatal("covered review marker intercepts sticky click")
	}
	r, ok := hs.tt.Find(fmt.Sprintf("Git change line %d", line+1))
	if !ok || r.Y < float32(len(d.sticky))*d.font.lineH {
		t.Fatalf("Git click target covers sticky rows: %+v", r)
	}
}

func TestStickyRowsFollowSystemThemeWithoutPinningFallbackPalette(t *testing.T) {
	hs, d := editHarness(t, "theme.go", longGo(40))
	at, _ := d.buf.Snapshot().LineRange(19*5 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*d.font.lineH
	hs.settle()
	if len(d.sticky) == 0 || d.stuck.pal == nil || d.stuck.pal.Dark || d.pal != nil {
		t.Fatal("light fallback fixture")
	}
	hs.tt.SetDark(true)
	hs.settle()
	if d.stuck.pal == nil || !d.stuck.pal.Dark || d.pal != nil {
		t.Fatal("sticky cache pinned old system palette")
	}
}
