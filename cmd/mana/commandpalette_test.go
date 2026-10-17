package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// Based on Mayoi commandpalette_test.go TestCommandPaletteRunsACommand.
func TestCommandPaletteRunsAndRemembersCommand(t *testing.T) {
	a := &application{}
	registry := append([]command(nil), a.commands()...)
	tt := ui.NewTester(a.view, 1280, 860)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
	tt.Frame()
	if !a.quickOpen || a.quickQuery != ">" {
		t.Fatal("command palette did not open without a repository")
	}
	tt.Type("wordwrap")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.quickOpen || !a.settings.WordWrap {
		t.Fatal("palette did not run word wrap", a.quickQuery)
	}
	a.openCommands()
	tt.Frame()
	if len(a.commandUsed) == 0 || a.commandUsed[0] != "view.wordWrap" {
		t.Fatal("MRU command was not retained")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.quickOpen {
		t.Fatal("Escape left the palette open")
	}
	// Erasing '>' does not strand the welcome page in an invisible popup.
	a.openCommands()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Claude")
	tt.Frame()
	if !a.quickOpen {
		t.Fatal("editing prefix closed command mode")
	}
	if !a.runCommand("view.theme.matrix") || !a.settings.WordWrap {
		t.Fatal("theme command changed an unrelated preference")
	}
	if a.runCommand("view.appearance.light") {
		t.Fatal("Matrix appearance command ignored disabled state")
	}
	ids := map[string]bool{}
	for _, cmd := range a.commands() {
		if ids[cmd.id] {
			t.Fatal("duplicate command ID", cmd.id)
		}
		ids[cmd.id] = true
	}
	for i, cmd := range a.commands() {
		if cmd.id != registry[i].id {
			t.Fatal("rendering command palette mutated shared registry", i, cmd.id, registry[i].id)
		}
	}
}
