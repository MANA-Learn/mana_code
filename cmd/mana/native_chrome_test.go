// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWorkspaceHiddenCaptionSafeAreasKeepCommandsAndPrivateBuffer(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	a.settings.AutoSave = false
	a.settings.ProjectTabs = false
	d.SetText("private 中文 😀 caption layout\n")
	d.GoTo(1, 9)
	caret := d.ViewState().Sel
	for _, scene := range []struct {
		name  string
		width float32
		bar   ui.TitleBar
	}{
		{"windows-wide", 1280, ui.TitleBar{Height: 32, Right: 138}},
		{"windows-narrow", 640, ui.TitleBar{Height: 32, Right: 138}},
		{"mac-wide", 1280, ui.TitleBar{Height: 38, Left: 86}},
		{"mac-narrow", 640, ui.TitleBar{Height: 38, Left: 86}},
	} {
		t.Run(scene.name, func(t *testing.T) {
			tt.SetSize(int(scene.width), 520)
			tt.SetTitleBar(scene.bar)
			for range 3 {
				tt.Frame()
			}
			for _, label := range []string{"Application menu", "Quick open", "Next attention"} {
				r, ok := tt.Find(label)
				if !ok || r.X < scene.bar.Left || r.X+r.W > scene.width-scene.bar.Right || r.Y+r.H > max(scene.bar.Height, 38) {
					t.Fatal("caption controls overlap workspace command", label, r, scene.bar)
				}
			}
			if err := tt.Click("Quick open"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !a.quickOpen {
				t.Fatal("quick open unreachable with native caption reservation")
			}
			a.closeQuick()
			tt.Frame()
			if f.active != d || !d.Dirty() || d.Text() != "private 中文 😀 caption layout\n" || d.ViewState().Sel != caret {
				t.Fatal("caption layout or picker changed private document")
			}
		})
	}
}
