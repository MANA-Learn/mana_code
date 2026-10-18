package main

import (
	"strings"
	"testing"
)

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
	first.term.Send([]byte("echo MANA_FIRST_SHELL\r"))
	pump(func() bool { return strings.Contains(first.term.Text(), "MANA_FIRST_SHELL") })
	a.newShell()
	pump(func() bool { return !a.busy })
	if len(f.terminals) != 2 || f.terminals[1].term == nil {
		t.Fatal("second shell failed", a.status)
	}
	second := f.terminals[1]
	if first.term == second.term || a.currentTerminal() != second || !first.running || !second.running || a.sourceIndexAllowed(f) {
		t.Fatal("shells not isolated or index guard bypassed")
	}
	second.term.Send([]byte("echo MANA_SECOND_SHELL\r"))
	pump(func() bool { return strings.Contains(second.term.Text(), "MANA_SECOND_SHELL") })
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
	if a.runningTerminalIn(f.root) {
		t.Fatal("closed processes retain running guard")
	}
}
