// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Uses pinned Mayoi editing_test.go's real editor/place harness and
// editor.go revealColumn behavior, with actual TextCaret viewport assertions.
package editor

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFirstFrameFilePositionRevealsLongColumn(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "first.txt")
	text := strings.Repeat("long line ", 100)
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := Open(root, path, func() {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	d.Select(len(text)-2, len(text)-2)
	hs := &harness{t: t, doc: d}
	hs.tt = ui.NewTester(d.View, 800, 600)
	settleViewport(hs)
	r, ok := hs.tt.Find("Editor first.txt")
	if !ok {
		t.Fatal("viewport missing")
	}
	caret, ok := hs.tt.TextCaret()
	if !ok || caret.X < r.X || caret.X+caret.W > r.X+r.W {
		t.Fatalf("initial file position is not visible: %+v in %+v", caret, r)
	}
}

func TestLongLineCaretRevealsHorizontalColumn(t *testing.T) {
	for name, text := range map[string]string{"ASCII": strings.Repeat("long line ", 100), "Tabs": strings.Repeat("\t", 35) + strings.Repeat(" word ", 80), "CJK": "世界" + strings.Repeat(" word ", 80), "Emoji": "😀" + strings.Repeat(" word ", 80), "Mixed": strings.Repeat("\t", 35) + "世界😀" + strings.Repeat(" word ", 80)} {
		t.Run(name, func(t *testing.T) {
			hs, d := editHarness(t, "long.txt", text)
			at := utf8.RuneCountInString(text) - 2
			hs.place(d, at, at)
			settleViewport(hs)
			t.Logf("char=%v tab=%v widest=%v scroll=%v max=%v", d.font.charW, d.font.tabW, d.widest, d.hscroll.X, d.hscroll.MaxX)
			assertVisible := func() {
				t.Helper()
				r, ok := hs.tt.Find("Editor long.txt")
				if !ok {
					t.Fatal("viewport missing")
				}
				caret, ok := hs.tt.TextCaret()
				if !ok || caret.X < r.X || caret.X+caret.W > r.X+r.W {
					t.Fatalf("caret outside horizontal viewport: caret=%+v viewport=%+v scroll=%v selection=%v runes=%v", caret, r, d.hscroll.X, d.sel, d.buf.Len())
				}
			}
			assertVisible()
			if d.hscroll.X <= 0 {
				t.Fatal("long-line navigation did not scroll")
			}
			// Ordinary frames preserve a user-selected horizontal offset.
			d.hscroll.X = 0
			hs.settle()
			if d.hscroll.X != 0 {
				t.Fatal("idle frame followed the caret after manual scroll")
			}
			hs.place(d, at-1, at-1)
			settleViewport(hs)
			assertVisible()
			hs.place(d, 0, 0)
			settleViewport(hs)
			assertVisible()
			if d.hscroll.X != 0 {
				t.Fatal("returning to line start did not reset horizontal offset", d.hscroll.X)
			}
			hs.doc.SetText("short")
			settleViewport(hs)
			if d.hscroll.MaxX != 0 {
				t.Fatal("shortened text retained the old horizontal range", d.hscroll.MaxX)
			}
		})
	}
}
