package main

import (
	"github.com/egoist/mygo/plugins/terminal"
	"io"
	"mana/internal/workspace"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type exitGateConn struct {
	done chan struct{}
	once sync.Once
}

func (c *exitGateConn) Read([]byte) (int, error)    { <-c.done; return 0, io.EOF }
func (c *exitGateConn) Write(p []byte) (int, error) { return len(p), nil }
func (c *exitGateConn) Close() error                { return nil }
func (c *exitGateConn) finish()                     { c.once.Do(func() { close(c.done) }) }

func TestClosingTerminalKeepsIndexAndParentScopeGuardUntilExit(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, _, _, _ := keyEditor(t)
	gate := &exitGateConn{done: make(chan struct{})}
	term, err := terminal.New(terminal.Options{Conn: gate})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gate.finish(); term.Close() })
	shell := a.shellPlaceholder(f)
	shell.term, shell.running = term, true
	f.panelTerminal = shell
	a.closeShell(shell)
	if a.knownTerminal(shell) || !a.runningTerminalIn(f.root) || !a.runningTerminalIn(filepath.Dir(f.root)) || a.sourceIndexAllowed(f) {
		t.Fatal("closing PTY released Git guard before exit")
	}
	gate.finish()
	select {
	case <-term.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("delayed terminal exit timed out")
	}
	if a.runningTerminalIn(f.root) || !a.sourceIndexAllowed(f) {
		t.Fatal("completed terminal retained Git guard")
	}
}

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

func TestShellAttentionCountsOnceAndClearsWithOwner(t *testing.T) {
	a, f, _, tt, _ := keyEditor(t)
	owner := &sessionView{data: &workspace.Session{ID: "owner", Name: "Attention owner", Dir: f.root, Project: f.root}}
	a.sessions = append(a.sessions, owner)
	a.selected = owner
	shell := a.shellPlaceholder(f)
	a.alert(shell, "background bell")
	tt.Frame()
	if owner.attention != 0 || shell.attention != 1 || a.sessionAttention(owner) != 1 {
		t.Fatal("shell bell duplicated or lost")
	}
	a.nextAttention()
	tt.Frame()
	if a.currentTerminal() != shell || a.sessionAttention(owner) != 1 || a.selected != owner {
		t.Fatal("handling shell left ghost owner notification")
	}
	owner.attention = 2
	shell.attention = 3
	a.clearSessionAttention(owner)
	if a.sessionAttention(owner) != 0 {
		t.Fatal("mark handled retained owned shell attention")
	}
}
