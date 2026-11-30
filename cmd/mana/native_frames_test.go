// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi windows_test.go window ownership cases to shared MANA state.
package main

import (
	"github.com/egoist/mygo"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestNativeWindowFactorySharesStateAndDoesNotDuplicateFolder(t *testing.T) {
	a, f, d, _, _ := keyEditor(t)
	d.SetText("source private\n")
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	created := 0
	g.openNative = func(*application) { created++ }
	root := t.TempDir()
	child := a.openFolderWindow(root, false)
	if child == nil || child == a || child.store != a.store || child.settings != a.settings || child.sourceIndexManager() != a.sourceIndexManager() || created != 1 {
		t.Fatal("new window duplicated state ownership")
	}
	if a.openFolderWindow(root, false) != child || created != 1 {
		t.Fatal("existing folder created duplicate window")
	}
	a.activateFolder(root, false)
	if a.project != f.root || child.project != root {
		t.Fatal("ordinary open duplicated a sibling-owned folder")
	}
	a.changePreference(func(p *settings.Prefs) { p.Vim = true })
	if !a.vimEnabled || !child.vimEnabled {
		t.Fatal("preferences did not reach both windows")
	}
	child.setBusy(true)
	if !a.busy || !child.busy {
		t.Fatal("shared writer busy flag missing")
	}
	child.setBusy(false)
	if f.closed || d.Text() != "source private\n" || a.anyDirty() != true || child.anyDirty() {
		t.Fatal("new window changed original data or local close scope")
	}
}

func TestNativeWindowPeerDirtyProtectsRollbackAndFileOperations(t *testing.T) {
	a, f, d, _, _ := keyEditor(t)
	peer, space, pump := routingPeer(t, a, t.TempDir())
	peer.openFileRoot(space, d.Path(), f.root)
	pump(func() bool { return space.active != nil })
	space.active.SetText("peer private\n")
	if !peer.dirtyRoot(space.root) {
		t.Fatal("external dirty file lost its owning workspace marker")
	}
	if !a.dirtyRoot(f.root) || a.anyDirty() {
		t.Fatal("rollback must see peer dirty data while local close remains local")
	}
	for _, action := range []string{"Delete", "Rename"} {
		if err := a.fileActionAllowed(&filePrompt{workspace: f, action: action, path: d.Path()}); err == nil {
			t.Fatal("peer private data ignored", action)
		}
	}
}

func TestNativeWindowCloseKeepsOtherSSHConnection(t *testing.T) {
	h := sshtest.Start(t)
	if _, err := vfs.WriteFile(filepath.Join(h.Dir, "keep.txt"), []byte("connected\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a, _, _, _, _ := keyEditor(t)
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	g.openNative = func(*application) {}
	child := a.openFolderWindow(t.TempDir(), false)
	if child == nil {
		t.Fatal("no child")
	}
	g.closedNative(child)
	if !child.nativeClosed || g.front() != a {
		t.Fatal("child close removed source window")
	}
	if _, _, ok := remote.Lookup(h.Dir); !ok {
		t.Fatal("child close shut down global SSH")
	}
	data, err := vfs.ReadFile(filepath.Join(h.Dir, "keep.txt"))
	if err != nil || string(data) != "connected\n" {
		t.Fatal("SSH no longer usable", string(data), err)
	}
}

func TestNativeWindowCloseCancelResetsGlobalApprovals(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	peer, _, _ := routingPeer(t, a, t.TempDir())
	g := a.windows
	a.allowQuit = true
	peer.quitPrompt = true
	g.quitting = true
	peer.cancelNativeClose()
	if g.quitting || a.allowQuit || peer.quitPrompt {
		t.Fatal("cancel retained earlier discard approval")
	}
	if _, err := os.Stat(filepath.Join(f.root, "code.txt")); err != nil {
		t.Fatal("cancel removed file", err)
	}
}

func TestNativeWindowCommandChooserAndCancel(t *testing.T) {
	a, f, _, _, pump := keyEditor(t)
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	created := 0
	var child *application
	g.openNative = func(w *application) { created++; child = w }
	root := physicalFixtureDir(t)
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Directory || opts.Multiple || opts.Title != "Open Folder in New Window" {
			t.Error("wrong folder chooser options", opts)
		}
		return []string{root}, nil
	}
	if !a.runCommand("file.openFolderWindow") {
		t.Fatal("new-window command unavailable")
	}
	pump(func() bool { return !a.busy && created == 1 })
	if child == nil || fileIdentity(child.project) != fileIdentity(root) || a.project != f.root {
		t.Fatal("chooser replaced the original project")
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	if !a.runCommand("file.openFolderWindow") {
		t.Fatal("chooser command lost")
	}
	pump(func() bool { return !a.busy })
	if created != 1 || len(g.apps) != 2 {
		t.Fatal("cancel created a window")
	}
}

func TestNativeWindowReopenRestoresSavedSessions(t *testing.T) {
	a, _, _, _, _ := keyEditor(t)
	root := t.TempDir()
	scmFixture(t, root)
	data, err := a.store.Create(root, "retained session")
	if err != nil {
		t.Fatal(err)
	}
	// Store.Create and the public folder resolver use Git's physical root.
	root = data.Project
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	g.openNative = func(*application) {}
	first := a.openFolderWindow(root, true)
	if first == nil || len(first.sessions) != 1 || first.sessions[0].data.ID != data.ID {
		t.Fatal("saved sessions not attached")
	}
	g.closedNative(first)
	second := a.openFolderWindow(root, true)
	if second == nil || second == first || len(second.sessions) != 1 || second.sessions[0].data.ID != data.ID {
		t.Fatal("reopen lost session identity")
	}
	if _, err = os.Stat(filepath.Join(data.Dir, "code.txt")); err != nil {
		t.Fatal("native close removed managed worktree", err)
	}
}
