package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"mana/internal/mayoi/editor"
	"mana/internal/workspace"
)

func TestWindowGroupOneStoreAndRecoveryOwner(t *testing.T) {
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, b := &application{store: store}, &application{store: store}
	g := &windowGroup{}
	for _, app := range []*application{a, a, b} {
		if err = g.attach(app); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.apps) != 2 || a.sourceIndexManager() != b.sourceIndexManager() {
		t.Fatal("duplicate state or recovery owner")
	}
	second, err := workspace.New(store.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.attach(&application{store: second}); err == nil {
		t.Fatal("second Store writer accepted")
	}
	if err = (&windowGroup{}).attach(a); err == nil {
		t.Fatal("window joined two owners")
	}
	g.detach(b)
	if b.windows != nil || len(g.apps) != 1 {
		t.Fatal("detach failed")
	}
	count := 0
	a.eachWindow(func(*application) { count++ })
	if count != 1 {
		t.Fatal("wrong membership")
	}
}

func TestWindowGroupClosingPTYRetainsPeerGuardUntilExit(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, _, _, _ := keyEditor(t)
	gate := &exitGateConn{done: make(chan struct{})}
	term, err := terminal.New(terminal.Options{Conn: gate})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gate.finish(); term.Close() })
	peer := &application{store: a.store, terminalLifetimes: map[*terminal.Terminal]string{term: f.root}}
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	if err = g.attach(peer); err != nil {
		t.Fatal(err)
	}
	term.Close()
	if !a.runningTerminalIn(f.root) || a.sourceIndexAllowed(f) {
		t.Fatal("closing peer PTY released source guard")
	}
	if err = g.detach(peer); err == nil {
		t.Fatal("live PTY detached")
	}
	gate.finish()
	select {
	case <-term.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("PTY did not exit")
	}
	if a.runningTerminalIn(f.root) || !a.sourceIndexAllowed(f) {
		t.Fatal("exited peer PTY retained guard")
	}
	if err = g.detach(peer); err != nil {
		t.Fatal(err)
	}
}

func TestWindowGroupPeerDirtyOpeningBusyAndLocks(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	peerDoc, err := editor.Open(f.root, filepath.Join(f.root, "code.txt"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer peerDoc.Close()
	peerSpace := &fileWorkspace{root: f.root, docs: []*editor.Document{peerDoc}, opening: map[string]bool{}, checking: map[*editor.Document]bool{}, checkAgain: map[*editor.Document]bool{}}
	peer := &application{store: a.store, files: map[string]*fileWorkspace{f.root: peerSpace}}
	posts := make(chan func(), 4096)
	peer.dispatch = func(fn func()) { posts <- fn }
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	if err = g.attach(peer); err != nil {
		t.Fatal(err)
	}
	if !a.sourceIndexAllowed(f) {
		t.Fatal("clean peer blocked index")
	}
	original := peerDoc.Text()
	peerDoc.SetText("peer private\n")
	if a.sourceIndexAllowed(f) {
		t.Fatal("peer dirty buffer ignored")
	}
	peerDoc.SetText(original)
	// Reopening a pristine view avoids treating an undoable edit as clean.
	peerDoc.Close()
	peerDoc, err = editor.Open(f.root, filepath.Join(f.root, "code.txt"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer peerDoc.Close()
	peerSpace.docs = []*editor.Document{peerDoc}
	peer.busy = true
	if a.sourceIndexAllowed(f) {
		t.Fatal("peer transaction ignored")
	}
	peer.busy = false
	peerSpace.opening[filepath.Join(f.root, "pending.txt")] = true
	if a.sourceIndexAllowed(f) {
		t.Fatal("peer opening ignored")
	}
	clear(peerSpace.opening)
	a.lockSourceIndex(f, true)
	if !peerDoc.ReadOnly() || !peer.sourcePathLocked(peerDoc.Path()) || peer.sourceIndexAllowed(peerSpace) {
		t.Fatal("lock did not protect peer view")
	}
	a.lockSourceIndex(f, false)
	if peerDoc.ReadOnly() || peer.sourcePathLocked(peerDoc.Path()) {
		t.Fatal("peer remained locked")
	}
	if !a.sourceIndexAllowed(f) {
		t.Fatal("cleared peer retained guard")
	}
}

func TestWindowGroupPeerAgentRetainsScopeGuard(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	peer := &application{store: a.store, sessions: []*sessionView{{data: &workspace.Session{Dir: f.root}, running: true}}}
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	if err := g.attach(peer); err != nil {
		t.Fatal(err)
	}
	if !a.runningTerminalIn(f.root) || a.sourceIndexAllowed(f) {
		t.Fatal("peer agent was not guarded")
	}
	if err := g.detach(peer); err == nil || !a.runningTerminalIn(f.root) {
		t.Fatal("detach dropped a live agent guard")
	}
	peer.sessions[0].running = false
	if a.runningTerminalIn(f.root) || !a.sourceIndexAllowed(f) {
		t.Fatal("stopped peer retained guard")
	}
	if err := g.detach(peer); err != nil {
		t.Fatal(err)
	}
}
