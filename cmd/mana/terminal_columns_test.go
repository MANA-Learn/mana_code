// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi columnlock_test.go/panel.go terminal moves, adapted to MANA sessions.
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestTerminalLockedColumnMoveKeepsVTSessionAndDirtyBuffers(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	s := &sessionView{data: &workspace.Session{ID: "column-terminal", Name: "Column agent", Dir: f.root, Project: f.root}, running: true, generation: 4}
	term, wire := reviewNativeTerminal(t, terminal.Options{OnKey: func(mods ui.Modifiers, key ui.Key) bool { return a.terminalKey(s, 4, mods, key) }})
	s.term = term
	term.Feed([]byte("MANA Code\r\nLive terminal in a locked reference column\r\n"))
	a.sessions = append(a.sessions, s)
	a.selected = s
	d.SetText("unsaved terminal move\n")
	tt.Frame()
	if !a.runCommand("view.terminalLockRight") {
		t.Fatal("terminal column command unavailable")
	}
	tt.Frame()
	col := terminalColumn(f, s)
	if col == nil || !col.locked || !col.terminalActive || f.currentColumn() != col || s.term != term || s.generation != 4 || !s.running || !a.terminalPanel(f).Hidden {
		t.Fatal("move replaced process or failed to activate locked column")
	}
	if _, active := a.activeDocument(); active != nil || !d.Dirty() || d.Text() != "unsaved terminal move\n" || a.sourceIndexAllowed(f) {
		t.Fatal("terminal focus bypassed document/Git guards")
	}
	if !tt.Focused("Terminal") {
		t.Fatal("moved terminal did not take focus")
	}
	if box, ok := tt.Find("Terminal"); !ok || box.W < 100 || box.H < 100 {
		t.Fatal("terminal column has no usable canvas", box)
	} else if parent, ok := tt.Find(fmt.Sprintf("Editor column %d", col.id)); ok && box.Y+box.H > parent.Y+parent.H+1 {
		t.Fatal("terminal grid extends below its visible column", box, parent)
	}
	if outDir := os.Getenv("MANA_TEST_SCREENSHOTS"); outDir != "" {
		if e := os.MkdirAll(outDir, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(outDir, "prototype-0.32-terminal-column.png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	tt.Type("x")
	select {
	case p := <-wire.input:
		if string(p) != "x" {
			t.Fatal("terminal input changed", string(p))
		}
	case <-time.After(time.Second):
		t.Fatal("terminal did not receive input")
	}
	count := len(f.columns)
	a.moveTerminalToLockedRight()
	a.focusFileColumn(-1)
	tt.Frame()
	if len(f.columns) != count || terminalColumn(f, s) != col {
		t.Fatal("repeat move duplicated terminal column")
	}
	before := d.Text()
	tt.Type("z")
	tt.Frame()
	if d.Text() == before {
		t.Fatal("pending terminal focus stole editor input")
	}
	wanted := d.Text()
	a.activateColumn(f, col, true)
	tt.Frame()
	if e := tt.Click("Move terminal to panel"); e != nil {
		t.Fatal(e)
	}
	if terminalColumn(f, s) != nil || s.term != term || s.generation != 4 || !s.running || a.terminalPanel(f).Hidden || !tt.Focused("Terminal") {
		t.Fatal("return to panel changed process or focus")
	}
	tt.Type("y")
	select {
	case p := <-wire.input:
		if string(p) != "y" {
			t.Fatal(string(p))
		}
	case <-time.After(time.Second):
		t.Fatal("panel input did not return")
	}
	if !d.Dirty() || d.Text() != wanted {
		t.Fatal("moving terminal wrote a file")
	}
}

func TestTerminalLockedColumnRestoresPlacementWithoutLaunchingAgent(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	s := &sessionView{data: &workspace.Session{ID: "restore-terminal", Name: "Ready agent", Dir: f.root, Project: f.root}, generation: 3}
	a.sessions = append(a.sessions, s)
	a.selected = s
	tt.Frame()
	a.moveTerminalToLockedRight()
	tt.Frame()
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	state := saved.Sessions[f.root]
	if len(state.Columns) != 2 || !state.Columns[1].Tabs[0].Terminal || !state.Columns[1].Locked {
		t.Fatal("terminal placement not saved")
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	col := terminalColumn(restored, s)
	if col == nil || !col.locked || !col.terminalActive || s.term != nil || s.running || s.generation != 3 {
		t.Fatal("restoring placement launched/replaced agent")
	}
	if !tt.HasText("Launch the session agent") {
		t.Fatal("ready terminal placeholder missing")
	}
}

func TestTerminalTabKeepsBackgroundDirtyCloseConfirmationVisible(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{data: &workspace.Session{ID: "dirty-terminal", Name: "Agent", Dir: f.root, Project: f.root}, term: term, running: true}
	a.sessions = append(a.sessions, s)
	a.selected = s
	d.SetText("keep dirty\n")
	a.moveTerminalToLockedRight()
	tt.Frame()
	col := terminalColumn(f, s)
	a.activateColumn(f, f.columns[0], true)
	a.moveFileTab(1)
	col.terminalActive = true
	a.activateColumn(f, col, true)
	tt.Frame()
	a.closeFile(f, d)
	tt.Frame()
	if f.pendingClose != d || !tt.HasText("Unsaved: code.txt") {
		t.Fatal("terminal hid the dirty-close confirmation")
	}
	if e := tt.Click("Cancel"); e != nil {
		t.Fatal(e)
	}
	if f.pendingClose != nil || d.Text() != "keep dirty\n" || !d.Dirty() || s.term != term || !s.running {
		t.Fatal("cancel changed buffer or terminal")
	}
	tt.Type("r")
	select {
	case p := <-wire.input:
		if string(p) != "r" {
			t.Fatal(string(p))
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not restore terminal keyboard focus")
	}
}
