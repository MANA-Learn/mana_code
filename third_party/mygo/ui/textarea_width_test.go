// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends pinned MyGo ui/textarea_test.go alignment/scroll fixtures.
package ui

import (
	"math"
	"testing"
)

func TestManaNoWrapResizeKeepsCaretAlignment(t *testing.T) {
	for _, tc := range []struct {
		name, text, align string
		fraction          float32
	}{
		{"tab-cjk-emoji", "\t中文 😀 abc", "start", 0},
		{"ltr-center", "abc", "center", .5},
		{"ltr-end", "abc", "end", 1},
		{"rtl-start", "שלום", "start", 1},
		{"rtl-center", "שלום", "center", .5},
		{"rtl-end", "שלום", "end", 0},
		{"mixed-direction", "abc مرحبا", "start", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buffer := NewTextBuffer(tc.text)
			width := float32(240)
			// Keep the caret inside the text; the unpadded end edge can
			// report the widget fallback IME rectangle in the original UI.
			caret := min(5, max(0, len([]rune(tc.text))-1))
			tt := NewTester(func(c *Context) {
				area := TextAreaBufferBase(c, buffer).Label("Area").Width(width).Height(100).NoWrap().Padding(0).SetTextSelection(caret, caret)
				switch tc.align {
				case "center":
					area.TextAlign(Center)
				case "end":
					area.TextAlign(End)
				}
			}, 520, 160)
			if err := tt.Click("Area"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			before, active := tt.TextCaret()
			if !active {
				t.Fatal("caret inactive")
			}
			width += 160
			tt.Frame()
			after, active := tt.TextCaret()
			want := 160 * tc.fraction
			if !active || math.Abs(float64(after.X-before.X-want)) > 1 || math.Abs(float64(after.Y-before.Y)) > 1 {
				t.Fatalf("resize changed caret alignment: before=%+v after=%+v want dx=%v", before, after, want)
			}
			width -= 160
			tt.Frame()
			restored, active := tt.TextCaret()
			if !active || math.Abs(float64(restored.X-before.X)) > 1 {
				t.Fatalf("narrowing did not restore caret: before=%+v after=%+v", before, restored)
			}
			snap := buffer.Snapshot()
			if snap.Slice(0, snap.Len()) != tc.text {
				t.Fatal("resizing changed text")
			}
		})
	}
}
