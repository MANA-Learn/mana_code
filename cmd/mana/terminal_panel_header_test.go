// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi panel chips/actions with MANA VT/owner preservation.
package main

import (
	"fmt"
	"testing"

	"mana/internal/workspace"
)

func TestTerminalPanelCompactHeaderKeepsControlsAndVT(t *testing.T) {
	for _, width := range []int{360, 720, 1200} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			_, _, owners, tt, _ := railFixtureShape(t, 1, nil, width, 760)
			a := owners[0]
			f := a.fileSpace()
			term, _ := reviewNativeTerminal(t)
			s := &sessionView{standalone: true, data: &workspace.Session{ID: "compact-panel", Name: "Shell", Dir: f.root, Project: f.root}, term: term, running: true, generation: 7}
			f.terminals, f.panelTerminal, a.keyTerm = []*sessionView{s}, s, s
			tt.Frame()
			header, ok := tt.Find("Terminal panel header")
			if !ok || header.H > 34 {
				t.Fatal("terminal controls still consume multiple rows", header)
			}
			for _, label := range []string{"New terminal", "Move to editor area", "Move to locked right", "Close shell", "Maximize terminal", "Hide terminal panel"} {
				r, found := tt.Find(label)
				if !found || r.X < header.X || r.Y < header.Y || r.X+r.W > header.X+header.W+1 || r.Y+r.H > header.Y+header.H+1 {
					t.Fatal("compact terminal action is clipped", label, r, header)
				}
			}
			if err := tt.Click("Maximize terminal"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !a.tabTerminal || s.term != term || s.generation != 7 || !s.running {
				t.Fatal("header maximize replaced or stopped the terminal")
			}
			if err := tt.Click("Restore terminal panel"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.tabTerminal || s.term != term || s.generation != 7 {
				t.Fatal("header restore changed terminal identity")
			}
		})
	}
}

func TestTerminalPanelCompactTabsKeepOtherAttentionAndDirtyEditor(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	first, _ := reviewNativeTerminal(t)
	second, _ := reviewNativeTerminal(t)
	one := &sessionView{standalone: true, data: &workspace.Session{ID: "first-panel", Name: "First", Dir: f.root, Project: f.root}, term: first, running: true, generation: 2, attention: 4}
	two := &sessionView{standalone: true, data: &workspace.Session{ID: "second-panel", Name: "Second", Dir: f.root, Project: f.root}, term: second, running: true, generation: 3, attention: 1}
	f.terminals, f.panelTerminal, a.keyTerm = []*sessionView{one, two}, one, one
	d.SetText("private 中文 😀\n")
	tt.Frame()
	if err := tt.Click("Second •"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.panelTerminal != two || a.keyTerm != two || two.attention != 1 || one.attention != 4 || one.term != first || two.term != second || one.generation != 2 || two.generation != 3 {
		t.Fatal("terminal chip changed another terminal or its attention")
	}
	if !d.Dirty() || d.Text() != "private 中文 😀\n" {
		t.Fatal("terminal selection discarded the private editor")
	}
}
