// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Recreated-view scenarios extend pinned MyGo textarea/textbuffer input tests.
package ui

import (
	"fmt"
	"math"
	"testing"
)

func TestManaRecreatedIndexedAreaKeepsPrivateTextAndCaret(t *testing.T) {
	for _, sample := range []string{"\t中文 😀 abc", "abc مرحبا 中文", "שלום abc 😀"} {
		for _, wrap := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/wrap=%v", sample, wrap), func(t *testing.T) {
				values := []*TextBuffer{NewTextBuffer(sample), NewTextBuffer(sample)}
				active := 0
				tt := NewTester(func(c *Context) {
					area := TextAreaBufferBase(c.Key(fmt.Sprint(active)), values[active]).Label("Area").Width(240).Height(100).Padding(0).SetTextSelection(3, 3)
					if !wrap {
						area.NoWrap()
					}
				}, 400, 160)
				if err := tt.Click("Area"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				before, ok := tt.TextCaret()
				if !ok {
					t.Fatal("initial caret missing")
				}
				active = 1
				tt.Frame()
				if err := tt.Click("Area"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				after, ok := tt.TextCaret()
				if !ok || math.Abs(float64(before.X-after.X)) > 1 || math.Abs(float64(before.Y-after.Y)) > 1 {
					t.Fatal("recreated view changed caret", before, after)
				}
				tt.Compose("拼音", 1)
				tt.Frame()
				if values[0].String() != sample || values[1].String() != sample {
					t.Fatal("preedit modified committed or private text")
				}
				tt.Compose("", 0)
				tt.Type("X")
				if values[0].String() != sample || values[1].String() == sample {
					t.Fatal("typing crossed private buffers or was lost")
				}
				active = 0
				tt.Frame()
				if err := tt.Click("Area"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				restored, ok := tt.TextCaret()
				if !ok || math.Abs(float64(before.X-restored.X)) > 1 || math.Abs(float64(before.Y-restored.Y)) > 1 {
					t.Fatal("peer edit contaminated cached geometry", before, restored)
				}
				values[0].Replace(0, values[0].Len(), "external 中文 😀")
				tt.Frame()
				if values[0].String() != "external 中文 😀" || values[1].String() == values[0].String() {
					t.Fatal("external change reused stale private text")
				}
			})
		}
	}
}
