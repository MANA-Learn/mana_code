// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi panel.go workDir (home without a project) to MANA's
// independent Loose files container and existing terminal lifecycle tests.
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"mana/internal/mayoi/settings"
)

func TestLooseTerminalStartsAtHomeWithoutCreatingProject(t *testing.T) {
	reviewNativeTerminal(t)
	if runtime.GOOS == "windows" {
		// The Codex host adds its PowerShell 7 modules to PSModulePath.
		// Keep this Windows PowerShell fixture on the OS modules; do not
		// answer trust prompts or change the user's execution policy.
		t.Setenv("PSModulePath", filepath.Join(os.Getenv("WINDIR"), "System32", "WindowsPowerShell", "v1.0", "Modules"))
	}
	a, source, d, tt, pump := keyEditor(t)
	d.SetText("keep project buffer")
	a.openLooseFiles()
	tt.Frame()
	f := a.fileSpace()
	if !a.runCommand("view.newTerminal") {
		t.Fatal("no-folder terminal unavailable")
	}
	pump(func() bool { return !a.busy })
	if len(f.terminals) != 1 || f.terminals[0].term == nil {
		t.Fatal("loose terminal did not start", a.status)
	}
	s := f.terminals[0]
	cleanupShellProcess(t, s.term)
	home, err := os.UserHomeDir()
	if err != nil || s.terminalDirectory() != home || s.data.Dir != looseWorkspaceID || !a.knownTerminal(s) || !a.hasLooseFiles() {
		t.Fatal("cwd and container were not separated", err)
	}
	s.term.Send([]byte("echo MANA_LOOSE_CWD; pwd\r"))
	waitShellText(t, tt, s.term, "MANA_LOOSE_CWD")
	waitShellText(t, tt, s.term, filepath.Clean(home))
	if a.project != "" || slices.Contains(a.projects, looseWorkspaceID) || f.tree.Root != "" || f.tree.Loaded("") || f.indexing || f.gitMetadata != nil {
		t.Fatal("starting terminal scanned or created a project")
	}
	if !a.runningTerminalIn(home) {
		t.Fatal("actual cwd omitted from running-terminal protection")
	}
	a.showProject(source.root)
	tt.Frame()
	if !a.knownTerminal(s) || d.Text() != "keep project buffer" || !d.Dirty() {
		t.Fatal("switching project lost terminal or buffer")
	}
	a.alert(s, "loose shell needs attention")
	a.nextAttention()
	tt.Frame()
	if a.currentTerminal() != s || a.project != "" || a.fileSpace() != f || s.attention != 1 {
		t.Fatal("attention did not return to the loose container")
	}
	a.terminalToColumn(f, s, a.terminalTargetColumn(f))
	tt.Frame()
	if a.activeTerminalTab() != s {
		t.Fatal("loose terminal did not move to editor")
	}
	for _, text := range tt.Texts() {
		if strings.ContainsRune(text, 0) {
			t.Fatal("container identity leaked into UI")
		}
	}
	a.closeShell(s)
	if a.knownTerminal(s) || len(f.terminals) != 0 || !d.Dirty() {
		t.Fatal("closing loose terminal affected project")
	}
}

func TestLooseTerminalLayoutRestoresReadyWithoutStartingShell(t *testing.T) {
	reviewNativeTerminal(t)
	a, _, _, tt, pump := keyEditor(t)
	a.openLooseFiles()
	tt.Frame()
	f := a.fileSpace()
	pump(func() bool { return f.layout.loaded && !f.layout.restoring })
	s := a.shellPlaceholder(f)
	if s == nil {
		t.Fatal("loose shell placeholder unavailable")
	}
	a.terminalToColumn(f, s, a.terminalTargetColumn(f))
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	f.close()
	delete(a.files, looseWorkspaceID)
	a.settings = saved
	a.openLooseFiles()
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.terminals) != 1 || !a.hasLooseFiles() || a.activeTerminalTab() != restored.terminals[0] {
		t.Fatal("terminal-only loose layout not restored", a.status)
	}
	r := restored.terminals[0]
	home, _ := os.UserHomeDir()
	if r.running || r.term != nil || r.terminalDirectory() != home || r.data.Dir != looseWorkspaceID {
		t.Fatal("restoring layout spawned a process or used metadata as cwd")
	}
	a.closeShellTab(restored, r)
	a.reopenClosed()
	pump(func() bool { return !a.busy })
	if len(restored.terminals) != 1 || !restored.terminals[0].running || restored.terminals[0].term == nil || restored.terminals[0].terminalDirectory() != home {
		t.Fatal("explicit reopen should launch a fresh shell at home")
	}
	cleanupShellProcess(t, restored.terminals[0].term)
}
