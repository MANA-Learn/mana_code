package editor

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func TestViewWrapOverrideForkAndRestoredChoice(t *testing.T) {
	d := fixture(t, "long line\n")
	prefs := settings.Default().Prefs
	d.Configure(prefs, nil)
	d.ToggleWrap()
	copy := d.Fork()
	copy.Configure(prefs, nil)
	if !d.WordWrap() || !copy.WordWrap() {
		t.Fatal("fork did not inherit wrap")
	}
	copy.ToggleWrap()
	if !d.WordWrap() || copy.WordWrap() {
		t.Fatal("fork wrap not independent")
	}
	state := d.ViewState()
	restored := d.Fork()
	restored.SetWrapGeneration(2)
	restored.RestoreViewState(state)
	restored.Configure(prefs, nil)
	if !restored.WordWrap() {
		t.Fatal("restored wrap not applied")
	}
	*state.Wrap = false
	if !restored.WordWrap() || !*restored.WrapOverride(2) {
		t.Fatal("restored view aliases stored wrap pointer")
	}
	restored.SetWrapGeneration(3)
	restored.Configure(prefs, nil)
	if restored.WordWrap() || restored.WrapOverride(3) != nil {
		t.Fatal("global generation retained override")
	}
}

func TestViewWrapUsesNativeLineGeometry(t *testing.T) {
	d := fixture(t, strings.Repeat("lorem ipsum ", 100)+"\n")
	prefs := settings.Default().Prefs
	d.Configure(prefs, nil)
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { d.View(c) }) }, 420, 300)
	tt.Frame()
	if d.hscroll.MaxX <= 0 {
		t.Fatal("unwrapped long line cannot scroll")
	}
	d.ToggleWrap()
	tt.Frame()
	if d.hscroll.MaxX != 0 || len(d.lines.Rows(0)) < 2 {
		t.Fatal("wrapped line was not laid out in native rows", d.hscroll.MaxX, d.lines.Rows(0))
	}
	d.ToggleWrap()
	tt.Frame()
	if d.hscroll.MaxX <= 0 {
		t.Fatal("unwrapped line did not regain horizontal scroll")
	}
}

func TestForkSharesBufferHistoryAndIOButKeepsSelectionAndScroll(t *testing.T) {
	a := fixture(t, "alpha\nbeta\n")
	a.SelectKeepFocus(0, 0)
	a.vscroll.Y, a.hscroll.X = 56, 24
	b := a.Fork()
	if b == nil || !a.SameBuffer(b) || b.Primary() != a || b.vscroll.Y != 56 || b.hscroll.X != 24 {
		t.Fatal("fork copied the file instead of the view")
	}
	b.vscroll.Y = 80
	if a.vscroll.Y != 56 {
		t.Fatal("views share scroll")
	}
	b.SelectKeepFocus(6, 6)
	if !a.InsertText("X") || a.Text() != b.Text() {
		t.Fatal("edit not shared")
	}
	if lo, hi := b.Selection(); lo != 7 || hi != 7 {
		t.Fatal("other cursor did not follow insertion", lo, hi)
	}
	if !b.Undo() || a.Text() != "alpha\nbeta\n" || !a.Redo() || b.Text() != "Xalpha\nbeta\n" {
		t.Fatal("history not shared")
	}
	r, e := b.PrepareSave()
	if e != nil {
		t.Fatal(e)
	}
	b.Saving = true
	if !a.Saving {
		t.Fatal("save state not shared")
	}
	if e = WriteSave(r); e != nil {
		t.Fatal(e)
	}
	b.Saved(r)
	b.Saving = false
	if a.Dirty() || b.Dirty() {
		t.Fatal("save did not clean both views")
	}
	a.SetReadOnly(true)
	if b.InsertText("blocked") || !b.ReadOnly() {
		t.Fatal("fork bypassed mutation lock")
	}
	a.SetReadOnly(false)
	b.SetText("unsaved\n")
	if e = os.WriteFile(a.Path(), []byte("external\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = a.ObserveDisk([]byte("external\n"), nil, false); e != nil {
		t.Fatal(e)
	}
	if !b.Conflict || b.Text() != "unsaved\n" {
		t.Fatal("fork lost conflict/dirty protection")
	}
	if _, e = b.PrepareSave(); e == nil {
		t.Fatal("fork saved through a conflict")
	}
	a.CloseView()
	if !a.ViewClosed() || b.ViewClosed() || len(b.views) != 1 {
		t.Fatal("closing a view closed its buffer")
	}
	c := a.Fork() // The canonical buffer can reopen after its own view closed.
	if c == nil || c.ViewClosed() || c.Text() != b.Text() || !c.Conflict {
		t.Fatal("closed primary lost live buffer")
	}
	b.CloseView()
	if c.ViewClosed() || len(c.views) != 1 {
		t.Fatal("closing sibling lost last view")
	}
	a.Close()
	if !c.ViewClosed() || c.Fork() != nil {
		t.Fatal("closed file buffer reopened")
	}
}

func TestViewStateRestoresBoundedGeometryWithoutChangingText(t *testing.T) {
	d := fixture(t, "one\n世界\n")
	d.RestoreViewState(settings.Tab{Sel: [2]int{-50, 99999}, ScrollX: float32(math.NaN()), ScrollY: float32(math.Inf(1))})
	s := d.ViewState()
	if s.File != d.Path() || s.Sel != [2]int{0, d.buf.Len()} || s.ScrollX != 0 || s.ScrollY != 0 || d.Dirty() || d.Text() != "one\n世界\n" {
		t.Fatal("bad persisted geometry was not bounded", s)
	}
	d.RestoreViewState(settings.Tab{Sel: [2]int{2, 4}, ScrollX: 12, ScrollY: 40})
	s = d.ViewState()
	if s.Sel != [2]int{2, 4} || s.ScrollX != 12 || s.ScrollY != 40 {
		t.Fatal("view geometry not restored", s)
	}
}

func TestForkNativeTypingUsesTheFocusedViewForSharedHistory(t *testing.T) {
	a := fixture(t, "one\ntwo\n")
	b := a.Fork()
	a.Focus()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c.Key("left")).Basis(0).Grow(1).MinWidth(0).Children(func() { a.View(c) })
			ui.Column(c.Key("right")).Basis(0).Grow(1).MinWidth(0).Children(func() { b.View(c) })
		})
	}, 1000, 600)
	a.SelectKeepFocus(0, 0)
	b.SelectKeepFocus(4, 4)
	tt.Frame()
	b.Focus()
	tt.Frame()
	tt.Type("B")
	if a.Text() != "one\nBtwo\n" || a.typist != b.editor {
		t.Fatal("typing assigned to wrong view", a.Text())
	}
	a.Focus()
	tt.Frame()
	tt.Type("A")
	if b.Text() != "Aone\nBtwo\n" || a.typist != a.editor {
		t.Fatal("focus switch lost text/cursor", a.Text())
	}
	if !a.Undo() || a.Text() != "one\nBtwo\n" {
		t.Fatal("undo crossed typing views", a.Text())
	}
}

func TestForkSaveSnapshotKeepsLaterEditFromOtherViewDirty(t *testing.T) {
	a := fixture(t, "base\n")
	b := a.Fork()
	b.SetText("snapshot\n")
	r, e := b.PrepareSave()
	if e != nil {
		t.Fatal(e)
	}
	b.Saving = true
	a.SetText("later edit\n")
	if e = WriteSave(r); e != nil {
		t.Fatal(e)
	}
	b.Saved(r)
	b.Saving = false
	if !a.Dirty() || !b.Dirty() || a.Text() != "later edit\n" {
		t.Fatal("save completion lost other view's later edit")
	}
	if data, e := os.ReadFile(a.Path()); e != nil || string(data) != "snapshot\n" {
		t.Fatal("wrong saved snapshot", string(data), e)
	}
}

func TestForkBackgroundEditPreservesViewportAndRestoresRealCaret(t *testing.T) {
	a := fixture(t, strings.Repeat("line\n", 500))
	b := a.Fork()
	a.Focus()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c.Key("left")).Basis(0).Grow(1).MinWidth(0).Children(func() { a.View(c) })
			ui.Column(c.Key("right")).Basis(0).Grow(1).MinWidth(0).Children(func() { b.View(c) })
		})
	}, 1000, 400)
	b.SelectKeepFocus(1500, 1500)
	tt.Frame()
	b.vscroll.Y = 200
	tt.Frame()
	a.SelectKeepFocus(0, 0)
	a.Focus()
	tt.Frame()
	before := b.vscroll.Y
	a.InsertText("new\n")
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if b.vscroll.Y < before-42 || b.vscroll.Y > before+42 {
		t.Fatal("background view jumped to offscreen caret", before, b.vscroll.Y)
	}
	if lo, hi := b.Selection(); lo != 1504 || hi != 1504 {
		t.Fatal("background caret lost logical position", lo, hi)
	}
	b.Focus()
	tt.Frame()
	text := b.Text()
	tt.Type("B")
	if b.Text() != text[:1504]+"B"+text[1504:] {
		t.Fatal("typing used parked caret instead of real caret")
	}
}
