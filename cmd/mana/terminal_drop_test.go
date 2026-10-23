// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi columns_test.go TestDraggingTerminals for scoped MANA
// sessions, a hidden panel, preserved VT input and rejected document drops.
package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/workspace"
)

func dragTerminalTestElement(t *testing.T, tt *ui.Tester, source, target string) {
	t.Helper()
	from, ok := tt.Find(source)
	if !ok {
		t.Fatal("drag source missing", source)
	}
	x, y := from.X+from.W/2, from.Y+from.H/2
	tt.Press(x, y)
	tt.Move(x+12, y)
	tt.Frame()
	to, ok := tt.Find(target)
	if !ok {
		t.Fatal("drop target missing", target)
	}
	x, y = to.X+to.W/2, to.Y+to.H/2
	tt.Move(x, y)
	tt.Release(x, y)
}

func TestTerminalPanelNativeDragRoundTripPreservesVTAndAttention(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("preserve panel drag buffer\n")
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "panel-drag-live", Name: "Panel live", Dir: f.root, Project: f.root}, term: term, running: true, generation: 7, attention: 1}
	f.terminals = append(f.terminals, s)
	a.terminalToPanel(f, s)
	a.showDocumentIn(f, f.currentColumn(), d, true)
	tt.Frame()
	dragTerminalTestElement(t, tt, "Panel live •", "Drop tab in new right column")
	pump(func() bool { return terminalColumn(f, s) != nil && len(f.columns) == 2 })
	check := func(text string) {
		t.Helper()
		if s.term != term || s.generation != 7 || !s.running || s.attention != 1 || !d.Dirty() || d.Text() != "preserve panel drag buffer\n" {
			t.Fatal("moving terminal changed VT, attention or buffer")
		}
		tt.Type(text)
		select {
		case input := <-wire.input:
			if string(input) != text {
				t.Fatal("wrong VT input", string(input))
			}
		case <-time.After(time.Second):
			t.Fatal("moved terminal lost input")
		}
	}
	check("x")
	dragTerminalTestElement(t, tt, "▸ ● Terminal · Panel live", "Drop terminal in panel")
	pump(func() bool { return terminalColumn(f, s) == nil && f.panelTerminal == s && len(f.columns) == 1 })
	check("y")
	// A text tab offered to the visible terminal body is ignored.
	dragTerminalTestElement(t, tt, "▸ ● code.txt", "Terminal panel drop area")
	tt.Frame()
	if from, _ := f.locateMixedTab(columnTab{doc: d}); from == nil || len(f.docs) != 1 || s.term != term || terminalColumn(f, s) != nil {
		t.Fatal("panel accepted a document tab")
	}
}

func TestTerminalPanelDropRejectsClosedForeignAndKeepsReadyShellExplicit(t *testing.T) {
	a, f, _, tt, _ := keyEditor(t)
	s := a.shellPlaceholder(f)
	if !a.validTabDrop(f, columnTab{term: s}) {
		t.Fatal("owned ready shell unavailable for move")
	}
	a.terminalToPanel(f, s)
	tt.Frame()
	if s.term != nil || s.running || !tt.HasText("Start shell") {
		t.Fatal("ready panel launched shell or hid explicit start")
	}
	a.closeShell(s)
	if a.validTabDrop(f, columnTab{term: s}) {
		t.Fatal("closed panel shell accepted")
	}
	foreign := &sessionView{standalone: true, data: &workspace.Session{ID: "foreign-panel", Dir: t.TempDir()}}
	f.terminals = append(f.terminals, foreign)
	if a.validTabDrop(f, columnTab{term: foreign}) {
		t.Fatal("foreign directory terminal accepted")
	}
}

func TestTerminalPanelTrayDoesNotInviteDocumentDrops(t *testing.T) {
	_, f, d, tt, _ := keyEditor(t)
	from, ok := tt.Find("▸ code.txt")
	if !ok {
		t.Fatal("text tab absent")
	}
	x, y := from.X+from.W/2, from.Y+from.H/2
	tt.Press(x, y)
	tt.Move(x+12, y)
	tt.Frame()
	if tt.HasText("Drop terminal here") {
		t.Fatal("document drag exposed terminal-only tray")
	}
	tt.Release(x, y)
	if !f.containsDocument(d) {
		t.Fatal("document drop discarded buffer")
	}
}

func TestTerminalPanelDragWorksWithoutOpenDocuments(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.closeFile(f, d)
	tt.Frame()
	if len(f.docs) != 0 || len(f.columns) != 0 {
		t.Fatal("empty workspace created a phantom column")
	}
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "empty-panel-drag", Name: "Empty live", Dir: f.root, Project: f.root}, term: term, running: true, generation: 3}
	f.terminals = append(f.terminals, s)
	a.terminalToPanel(f, s)
	tt.Frame()
	dragTerminalTestElement(t, tt, "Empty live", "Drop tab into column")
	pump(func() bool { return terminalColumn(f, s) != nil })
	if len(f.docs) != 0 || s.term != term || s.generation != 3 {
		t.Fatal("empty-workspace drop changed terminal")
	}
	tt.Type("e")
	select {
	case data := <-wire.input:
		if string(data) != "e" {
			t.Fatal(string(data))
		}
	case <-time.After(time.Second):
		t.Fatal("empty-workspace terminal lost input")
	}
}
