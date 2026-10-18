package main

import (
	"mana/internal/workspace"
	"path/filepath"
	"testing"
)

func TestTerminalIdentityIncludesOwnedShellsAndRejectsClosedOrForeignRoot(t *testing.T) {
	root := t.TempDir()
	owner := &sessionView{data: &workspace.Session{ID: "agent", Dir: root}, running: false}
	shell := &sessionView{data: &workspace.Session{ID: "shell", Dir: root}, owner: owner, standalone: true, running: true}
	f := &fileWorkspace{root: root, terminals: []*sessionView{shell}, panelTerminal: shell}
	a := &application{project: root, selected: owner, sessions: []*sessionView{owner}, files: map[string]*fileWorkspace{root: f}, keyTerm: shell}
	if !a.knownTerminal(shell) || a.currentTerminal() != shell || !a.runningTerminalIn(root) {
		t.Fatal("owned shell identity/running scope lost")
	}
	if a.runningTerminalIn(filepath.Join(filepath.Dir(root), filepath.Base(root)+"-sibling")) {
		t.Fatal("shell blocked a sibling scope")
	}
	f.closed = true
	if a.knownTerminal(shell) || a.currentTerminal() != owner || a.runningTerminalIn(root) {
		t.Fatal("closed workspace retained shell identity")
	}
	f.closed = false
	other := &sessionView{data: &workspace.Session{ID: "other", Dir: t.TempDir()}}
	a.sessions = append(a.sessions, other)
	a.selected = other
	if a.currentTerminal() != other {
		t.Fatal("old shell captured another root's input")
	}
}
