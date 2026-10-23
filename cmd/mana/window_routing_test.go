// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi windows_test.go owner/focus cases to MANA's private buffers.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/instance"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func routingPeer(t *testing.T, source *application, root string) (*application, *fileWorkspace, func(func() bool)) {
	t.Helper()
	source.ensureSettings()
	g := source.windows
	if g == nil {
		g = &windowGroup{}
		if err := g.attach(source); err != nil {
			t.Fatal(err)
		}
	}
	q := make(chan func(), 4096)
	a := &application{store: source.store, settings: source.settings, agents: source.agents, showFiles: true, dispatch: func(fn func()) { q <- fn }}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	a.addProject(root)
	f := a.fileSpace()
	t.Cleanup(f.close)
	tt := ui.NewTester(a.view, 1200, 860)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(15 * time.Second)
		defer deadline.Stop()
		tt.Frame()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("routing peer timeout", a.status)
			}
		}
		tt.Frame()
	}
	return a, f, pump
}

func TestWindowRoutingLaunchUsesPeerDirtyBufferAndPosition(t *testing.T) {
	a, source, original, _, _ := keyEditor(t)
	original.SetText("primary private\n")
	root := t.TempDir()
	path := filepath.Join(root, "多窗口 😀.txt")
	if err := os.WriteFile(path, []byte("disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	peer, f, pump := routingPeer(t, a, root)
	peer.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("private\n猫😀xyz\n")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	before := peer.launchReceived
	a.acceptLaunchRequest(instance.Request{Paths: []string{path}, Position: &instance.Position{Path: path, Line: 2, Column: 3}})
	if len(a.launchFolders) != 0 || len(peer.launchFolders) != 1 || peer.launchReceived != before+1 {
		t.Fatal("launch queued in the wrong actor")
	}
	pump(func() bool { return !peer.busy && len(peer.launchFolders) == 0 && f.fileBatch == nil })
	if f.active != d || d.Text() != "private\n猫😀xyz\n" || !d.Dirty() || d.ViewState().Sel[1] != 10 || []rune(d.Text())[d.ViewState().Sel[1]] != 'x' {
		t.Fatal("routed launch reloaded dirty/missing peer file", d.ViewState().Sel, peer.status)
	}
	if source.closed || original.Text() != "primary private\n" || !original.Dirty() {
		t.Fatal("routing changed the source window")
	}
	if !slices.Contains(a.settings.ProjectOrder, source.root) || !slices.Contains(a.settings.ProjectOrder, root) {
		t.Fatal("peer open dropped another window's project order")
	}
}

func TestWindowRoutingDeepestOwnerFocusAndClosedMembers(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	root := filepath.Join(f.root, "nested")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	peer, _, _ := routingPeer(t, a, root)
	g := a.windows
	path := filepath.Join(root, "new.txt")
	if g.ownerForPath(path) != peer || g.ownerForPath(root) != peer {
		t.Fatal("deepest or exact root did not own target")
	}
	g.focus(peer)
	a.acceptLaunchRequest(instance.Request{})
	if g.front() != peer || peer.launchReceived != 1 {
		t.Fatal("empty CLI launch did not focus MRU window")
	}
	peer.nativeClosed = true
	if g.ownerForPath(path) != a || g.front() != a {
		t.Fatal("closed member accepted launch")
	}
	a.acceptLaunchRequest(instance.Request{Paths: []string{path, path}, Position: &instance.Position{Path: path, Line: 1, Column: 2}})
	if len(peer.launchFolders) != 0 || len(a.launchFolders) != 2 {
		t.Fatal("closed window received a queued target")
	}
}

func TestWindowProjectOrderKeepsSiblingSlots(t *testing.T) {
	a, b := &application{projects: []string{"b", "a"}}, &application{projects: []string{"other"}}
	g := &windowGroup{apps: []*application{a, b}}
	if got := g.projectOrder(a, []string{"a", "other", "b"}); !slices.Equal(got, []string{"b", "other", "a"}) {
		t.Fatal("reorder dropped sibling slots", got)
	}
	a.projects = []string{"a", "new"}
	if got := g.projectOrder(a, []string{"b", "other", "a"}); !slices.Equal(got, []string{"other", "a", "new"}) {
		t.Fatal("remove/add dropped sibling roots", got)
	}
}

func TestWindowRoutingWakesAlreadyFrontPeer(t *testing.T) {
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &application{store: store, projects: []string{t.TempDir()}}
	root := t.TempDir()
	wakes := 0
	peer := &application{store: store, projects: []string{root}, dispatch: func(func()) { wakes++ }}
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	if err = g.attach(peer); err != nil {
		t.Fatal(err)
	}
	g.focus(peer)
	a.acceptLaunchRequest(instance.Request{Paths: []string{filepath.Join(root, "file.txt")}})
	if wakes != 1 || len(peer.launchFolders) != 1 || len(a.launchFolders) != 0 {
		t.Fatal("focused peer was not invalidated for queued launch", wakes)
	}
}

func TestWindowRoutingSkipsClosedSessionProject(t *testing.T) {
	project := t.TempDir()
	dir := filepath.Join(t.TempDir(), "worktree")
	prefs := settings.Default()
	prefs.ClosedProjects = []string{project}
	a := &application{settings: prefs, sessions: []*sessionView{{data: &workspace.Session{Project: project, Dir: dir}}}}
	g := &windowGroup{apps: []*application{a}}
	if g.ownerForPath(filepath.Join(dir, "file.txt")) != nil {
		t.Fatal("closed session project claimed launch")
	}
	prefs.ClosedProjects = nil
	if g.ownerForPath(filepath.Join(dir, "file.txt")) != a {
		t.Fatal("open session did not claim launch")
	}
}
