// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func cleanupShellProcess(t *testing.T, term *terminal.Terminal) {
	t.Helper()
	t.Cleanup(func() {
		term.Close()
		select {
		case <-term.Done():
		case <-time.After(5 * time.Second):
			t.Error("shell did not exit after close")
		}
	})
}

func waitShellText(t *testing.T, tt *ui.Tester, term *terminal.Terminal, text string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !strings.Contains(term.Text(), text) {
		if time.Now().After(deadline) {
			t.Fatalf("shell output did not contain %q: %q", text, term.Text())
		}
		// Native window redraws do not enqueue application jobs in a headless
		// Tester. Drive frames without relying on an unrelated file watcher.
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
	}
}

func TestShellColumnLayoutRestoresSeparateReadyTerminals(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, _, _, pump := keyEditor(t)
	a.settings.Sessions = map[string]*settings.Session{f.root: {Review: []settings.ReviewNote{{ID: "keep", Text: "review"}}}}
	a.newShellTab()
	pump(func() bool { return !a.busy })
	cleanupShellProcess(t, f.currentColumn().terminal.term)
	a.newShellTab()
	pump(func() bool { return !a.busy })
	cleanupShellProcess(t, f.currentColumn().terminal.term)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	col := restored.currentColumn()
	if len(restored.terminals) != 2 || len(columnTerminals(col)) != 2 || col.terminal != restored.terminals[1] || !col.terminalActive || len(a.settings.Sessions[f.root].Review) != 1 {
		t.Fatal("shell layout lost count/selection/other state")
	}
	for _, s := range restored.terminals {
		if s.term != nil || s.running || s.owner != nil || s.data.Dir != restored.root {
			t.Fatal("restore started process or imported another root")
		}
	}
	a.startShell(col.terminal)
	pump(func() bool { return !a.busy })
	if col.terminal.term == nil || !col.terminal.running || restored.terminals[0].term != nil {
		t.Fatal("explicit start launched wrong placeholder")
	}
	cleanupShellProcess(t, col.terminal.term)
}

// Mayoi app_test.go TestReopenClosedTerminal / columns_test.go
// TestTerminalInAColumn, adapted to guarded MANA workspaces.
func TestShellEditorTabsCloseReopenAndPanelKeepSiblingProcess(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, d, tt, pump := keyEditor(t)
	if !a.runCommand("view.terminalTab") {
		t.Fatal("editor terminal command unavailable")
	}
	pump(func() bool { return !a.busy })
	col := f.currentColumn()
	first := col.terminal
	if first == nil || first.term == nil || !col.terminalActive || !tt.Focused("Terminal") {
		t.Fatal("first terminal did not activate")
	}
	firstVT := first.term
	cleanupShellProcess(t, firstVT)
	tt.Type("echo MANA_EDITOR_FIRST")
	tt.Key(0, ui.KeyEnter)
	waitShellText(t, tt, first.term, "MANA_EDITOR_FIRST")
	a.newShellTab()
	pump(func() bool { return !a.busy })
	second := col.terminal
	cleanupShellProcess(t, second.term)
	if second == first || len(columnTerminals(col)) != 2 || first.term != firstVT || !first.running || !second.running {
		t.Fatal("second tab replaced first process")
	}
	a.cycleFile(-1)
	tt.Frame()
	if col.terminal != first || !col.terminalActive {
		t.Fatal("previous tab skipped terminal")
	}
	tt.Key(ui.Ctrl, ui.KeyTab)
	pump(func() bool { return col.terminal == second && col.terminalActive })
	d.SetText("unsaved while shells run")
	if !a.runCommand("file.close") {
		t.Fatal("terminal close command disabled")
	}
	tt.Frame()
	if second.term != nil || col.terminal != first || len(columnTerminals(col)) != 1 || len(f.closedTabs) != 1 || !d.Dirty() {
		t.Fatal("close lost sibling, history or buffer")
	}
	if !a.runCommand("file.reopenClosed") {
		t.Fatal("terminal reopen disabled")
	}
	pump(func() bool { return !a.busy })
	reopened := col.terminal
	cleanupShellProcess(t, reopened.term)
	if reopened == nil || reopened == first || reopened == second || reopened.term == nil || first.term != firstVT || len(columnTerminals(col)) != 2 || len(f.closedTabs) != 0 || reopened.data.Dir != f.root {
		t.Fatal("terminal history restored wrong process/position")
	}
	a.terminalToPanel(f, first)
	tt.Frame()
	if terminalColumn(f, first) != nil || terminalColumn(f, reopened) != col || first.term != firstVT || !first.running || !tt.Focused("Terminal") {
		t.Fatal("panel move replaced a process or lost focus")
	}
	a.closeShell(first)
	if !reopened.running || !d.Dirty() {
		t.Fatal("closing panel stopped editor terminal")
	}
	vt := reopened.term
	if !a.runCommand("view.moveTabNext") || f.currentColumn() == col || terminalColumn(f, reopened) != f.currentColumn() || reopened.term != vt {
		t.Fatal("terminal did not move to next column")
	}
	if !a.runCommand("view.moveTabPrev") || f.currentColumn() != col || terminalColumn(f, reopened) != col || reopened.term != vt {
		t.Fatal("terminal did not return to original column")
	}
	a.openKeybindings()
	tt.Frame()
	if a.activeTerminalTab() != nil || a.runCommand("file.close") || !reopened.running || reopened.term != vt {
		t.Fatal("keyboard settings allowed closing a hidden terminal")
	}
}

func TestStandaloneShellProcessesStaySeparateAndBlockIndex(t *testing.T) {
	// Load the actual native VT using the same fixture as terminal UI tests.
	reviewNativeTerminal(t)
	a, f, d, tt, pump := keyEditor(t)
	a.newShell()
	pump(func() bool { return !a.busy })
	if len(f.terminals) != 1 || f.terminals[0].term == nil {
		t.Fatal("first shell failed", a.status)
	}
	first := f.terminals[0]
	firstVT := first.term
	cleanupShellProcess(t, first.term)
	first.term.Send([]byte("echo MANA_FIRST_SHELL\r"))
	waitShellText(t, tt, first.term, "MANA_FIRST_SHELL")
	a.newShell()
	pump(func() bool { return !a.busy })
	if len(f.terminals) != 2 || f.terminals[1].term == nil {
		t.Fatal("second shell failed", a.status)
	}
	second := f.terminals[1]
	secondVT := second.term
	cleanupShellProcess(t, second.term)
	if first.term == second.term || a.currentTerminal() != second || !first.running || !second.running || a.sourceIndexAllowed(f) {
		t.Fatal("shells not isolated or index guard bypassed")
	}
	second.term.Send([]byte("echo MANA_SECOND_SHELL\r"))
	waitShellText(t, tt, second.term, "MANA_SECOND_SHELL")
	if strings.Contains(first.term.Text(), "MANA_SECOND_SHELL") {
		t.Fatal("second input leaked")
	}
	d.SetText("unsaved shell test")
	a.closeShell(second)
	tt.Frame()
	if len(f.terminals) != 1 || !first.running || second.term != nil || a.knownTerminal(second) || !d.Dirty() || a.currentTerminal() != first {
		t.Fatal("close damaged sibling or buffer")
	}
	a.closeShell(first)
	for _, closed := range []*terminal.Terminal{firstVT, secondVT} {
		select {
		case <-closed.Done():
		case <-time.After(5 * time.Second):
			t.Fatal("closed shell did not exit")
		}
	}
	if a.runningTerminalIn(f.root) {
		t.Fatal("closed processes retain running guard")
	}
}
