// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/editing_test.go.
// MANA adaptation: standalone harness; selected upstream test bodies retained.
package editor

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
)

type harness struct {
	tt  *ui.Tester
	t   *testing.T
	doc *Document
}

func editHarness(t *testing.T, name, text string) (*harness, *editor) {
	root := t.TempDir()
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(root, path, func() {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	h := &harness{t: t, doc: d}
	h.tt = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			d.View(c)
			if d.vimEnabled {
				ui.Text(c, d.VimLabel())
			}
		})
	}, 800, 600)
	h.settle()
	return h, d.editor
}
func (h *harness) settle()                      { h.tt.Frame(); h.tt.Frame(); h.tt.Frame() }
func (h *harness) place(d *editor, a, b int)    { d.selectRange(a, b, false); h.settle() }
func (h *harness) key(m ui.Modifiers, k ui.Key) { h.tt.Key(m, k); h.settle() }
func expectText(t *testing.T, d *editor, want string) {
	t.Helper()
	if got := d.buf.String(); got != want {
		t.Fatalf("text %q; want %q", got, want)
	}
}
func expectSel(t *testing.T, d *editor, a, b int) {
	t.Helper()
	if d.sel != [2]int{a, b} {
		t.Fatalf("selection %v; want %v", d.sel, [2]int{a, b})
	}
}
func TestTabIndents(t *testing.T) {
	hs, d := editHarness(t, "a.go", "func f() {\nx()\ny()\n}\n")
	if !d.indent.tabs {
		t.Fatalf("a Go file indents with %v", d.indent)
	}
	hs.place(d, 11, 11)
	hs.key(0, ui.KeyTab)
	expectText(t, d, "func f() {\n\tx()\ny()\n}\n")
	expectSel(t, d, 12, 12)
	if !hs.tt.Focused("Editor a.go") {
		t.Fatal("Tab took the focus out of the editor")
	}
	// Over several lines, each indents, and Shift outdents them again.
	hs.place(d, 12, 18)
	hs.key(0, ui.KeyTab)
	expectText(t, d, "func f() {\n\t\tx()\n\ty()\n}\n")
	hs.key(ui.Shift, ui.KeyTab)
	hs.key(ui.Shift, ui.KeyTab)
	expectText(t, d, "func f() {\nx()\ny()\n}\n")
}

func TestTabWithSpaces(t *testing.T) {
	hs, d := editHarness(t, "a.py", "def f():\n  x = 1\n  if x:\n    y = 2\n")
	if d.indent.tabs || d.indent.size != 2 {
		t.Fatalf("detected %v, want 2 spaces", d.indent)
	}
	hs.place(d, 9, 9)
	hs.key(0, ui.KeyTab)
	expectText(t, d, "def f():\n    x = 1\n  if x:\n    y = 2\n")
	hs.key(ui.Shift, ui.KeyTab)
	expectText(t, d, "def f():\n  x = 1\n  if x:\n    y = 2\n")
}

func TestEnterKeepsIndent(t *testing.T) {
	hs, d := editHarness(t, "a.go", "func f() {}\n\tx := 1\n")
	// Between braces, the closing one goes to its own line.
	hs.place(d, 10, 10)
	hs.key(0, ui.KeyEnter)
	expectText(t, d, "func f() {\n\t\n}\n\tx := 1\n")
	expectSel(t, d, 12, 12)
	// After an indented line, the next keeps its indent.
	end := len("func f() {\n\t\n}\n\tx := 1")
	hs.place(d, end, end)
	hs.key(0, ui.KeyEnter)
	expectText(t, d, "func f() {\n\t\n}\n\tx := 1\n\t\n")
	// Undo takes the newline and its indent back at once.
	hs.key(ui.Cmd, ui.KeyZ)
	expectText(t, d, "func f() {\n\t\n}\n\tx := 1\n")
	hs.key(ui.Cmd, ui.KeyZ)
	expectText(t, d, "func f() {}\n\tx := 1\n")
	hs.key(ui.Cmd|ui.Shift, ui.KeyZ)
	expectText(t, d, "func f() {\n\t\n}\n\tx := 1\n")
}

func TestSmartHome(t *testing.T) {
	hs, d := editHarness(t, "a.go", "\t\tx := 1\n")
	hs.place(d, 6, 6)
	hs.key(0, ui.KeyHome)
	expectSel(t, d, 2, 2)
	hs.key(0, ui.KeyHome)
	expectSel(t, d, 0, 0)
	hs.key(ui.Shift, ui.KeyHome)
	expectSel(t, d, 0, 2)
}

// A selection made backwards goes on from its anchor: ⌘⇧← takes it to the
// start of the line, as in VS Code, and does not drop what was selected.

func TestAutoClose(t *testing.T) {
	hs, d := editHarness(t, "a.go", "x\n")
	hs.place(d, 1, 1)
	typ := func(s string) {
		for _, r := range s {
			hs.tt.Type(string(r))
			hs.settle()
		}
	}
	typ("(")
	expectText(t, d, "x()\n")
	expectSel(t, d, 2, 2)
	typ("\"a")
	expectText(t, d, "x(\"a\")\n")
	// Typing the closing ones steps over them.
	typ("\")")
	expectText(t, d, "x(\"a\")\n")
	expectSel(t, d, 6, 6)
	// One undo takes it all back, as it was one run of typing.
	hs.key(ui.Cmd, ui.KeyZ)
	expectText(t, d, "x\n")

	// Before a word, a bracket does not close.
	hs.place(d, 0, 0)
	typ("[")
	expectText(t, d, "[x\n")
	// Deleting an opening bracket deletes its pair.
	hs.place(d, 3, 3)
	typ("{")
	expectText(t, d, "[x\n{}")
	hs.key(0, ui.KeyBackspace)
	expectText(t, d, "[x\n")
	// Typed over a selection, a bracket goes around it.
	hs.place(d, 1, 2)
	typ("(")
	expectText(t, d, "[(x)\n")
	expectSel(t, d, 2, 3)
	// An apostrophe after a word stays alone.
	hs.place(d, 4, 4)
	typ("'")
	expectText(t, d, "[(x)'\n")
}

func TestShortDocumentDoesNotScroll(t *testing.T) {
	hs, d := editHarness(t, "s.py", "def f():\n    if x:\n        y = 1\n\treturn\n")
	hs.place(d, 0, d.buf.Len())
	hs.place(d, d.buf.Len(), d.buf.Len())
	if d.vscroll.Y != 0 {
		t.Fatalf("scrolled to %v", d.vscroll.Y)
	}
}

func TestAutoCloseForgetsDeletedCloser(t *testing.T) {
	hs, d := editHarness(t, "a.go", "x\n")
	hs.place(d, 1, 1)
	hs.tt.Type("(")
	hs.settle()
	expectText(t, d, "x()\n")
	hs.key(0, ui.KeyDelete)
	expectText(t, d, "x(\n")
	hs.tt.Type(")")
	hs.settle()
	expectText(t, d, "x()\n")
	expectSel(t, d, 3, 3)
}

// longGo is Go source of n functions, each a few lines deep, for tests
// that scroll.
