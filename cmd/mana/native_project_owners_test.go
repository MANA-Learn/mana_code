// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi launch/project ownership scenarios with MANA's persisted
// session manifest, managed-worktree aliases and private buffer protection.
package main

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestNativeOwnersSplitLegacyStartupPreservesManifestAliasesAndOrder(t *testing.T) {
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	aRoot, bRoot, cRoot, closedRoot := physicalFixtureDir(t), physicalFixtureDir(t), physicalFixtureDir(t), physicalFixtureDir(t)
	scmFixture(t, bRoot)
	scmFixture(t, closedRoot)
	b, err := store.Create(bRoot, "active original")
	if err != nil {
		t.Fatal(err)
	}
	closed, err := store.Create(closedRoot, "closed retained")
	if err != nil {
		t.Fatal(err)
	}
	prefs := settings.New(filepath.Join(store.Root, "settings.json"), settings.Default().Prefs)
	a := &application{store: store, settings: prefs}
	selected := a.addSession(b)
	a.addSession(closed)
	a.addProject(aRoot)
	a.addProject(cRoot)
	a.addProject(b.Dir)
	a.projects = slices.DeleteFunc(a.projects, func(root string) bool { return root == closedRoot })
	a.project, a.selected = bRoot, selected
	prefs.ClosedProjects = []string{closedRoot}
	prefs.ProjectOrder = []string{aRoot, bRoot, cRoot, b.Dir}
	layout := &settings.Session{Columns: []settings.Column{{Tabs: []settings.Tab{{File: "code.txt"}}, Active: 0}}}
	prefs.Sessions = map[string]*settings.Session{b.Dir: layout}
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	if !g.splitStartupProjects() || len(g.apps) != 3 {
		t.Fatal("legacy roots not partitioned")
	}
	if !slices.Equal(a.projects, []string{bRoot, b.Dir}) || a.selected != selected || len(a.sessions) != 1 || a.sessions[0] != selected || g.exactFolder(b.Dir) != a {
		t.Fatal("managed alias or original session view changed")
	}
	if prefs.Sessions[b.Dir] != layout {
		t.Fatal("legacy file layout replaced")
	}
	for _, owner := range g.apps {
		if owner != a && len(owner.projects) != 1 {
			t.Fatal("independent roots still share an owner")
		}
	}
	if g.splitStartupProjects() {
		t.Fatal("startup migration is not idempotent")
	}
	g.keepNativeFrames()
	reopened, err := workspace.New(store.Root)
	if err != nil || len(reopened.Sessions) != 2 {
		t.Fatal("migration changed manifest", err)
	}
	for _, data := range []*workspace.Session{b, closed} {
		if _, err = os.Stat(filepath.Join(data.Dir, "code.txt")); err != nil {
			t.Fatal("migration removed a worktree", err)
		}
	}
	f := &nativeFrame{g: g, id: a.nativeHostID}
	for _, owner := range g.apps {
		f.add(owner)
	}
	g.frames = []*nativeFrame{f}
	g.orderProjectTabs()
	if f.tabs[0].project != aRoot || f.tabs[1] != a || f.tabs[2].project != cRoot {
		t.Fatal("legacy project rail order changed")
	}
}

func TestNativeOwnersRefuseToMoveLiveDocuments(t *testing.T) {
	a, _, d, _, _ := keyEditor(t)
	a.addProject(t.TempDir())
	d.SetText("private live text\n")
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	if g.splitStartupProjects() || len(g.apps) != 1 || len(a.projects) != 2 || d.Text() != "private live text\n" {
		t.Fatal("startup migration moved live callbacks")
	}
}

func TestNativeOwnersRuntimeFolderRouterAndQueuedFileFollowOwner(t *testing.T) {
	for _, tabs := range []bool{true, false} {
		t.Run(map[bool]string{true: "tabs", false: "windows"}[tabs], func(t *testing.T) {
			a, space, d, _, _ := keyEditor(t)
			d.SetText("source private\n")
			a.settings.ProjectTabs = tabs
			g := &windowGroup{}
			if err := g.attach(a); err != nil {
				t.Fatal(err)
			}
			g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
			g.ensureFrameID(a)
			g.newPhysicalFrame(a)
			g.layoutReady = true
			g.openNative = func(child *application) {
				g.ensureFrameID(child)
				if child.nativeHostID == a.nativeFrame.id {
					a.nativeFrame.add(child)
				} else {
					g.newPhysicalFrame(child)
				}
			}
			root := t.TempDir()
			child := a.switchFolder(root, false)
			if child == nil || child == a || len(g.apps) != 2 || a.project != space.root || d.Text() != "source private\n" || child.project != root || !slices.Equal(child.projects, []string{root}) {
				t.Fatal("new directory reused private source owner")
			}
			if tabs && child.nativeFrame != a.nativeFrame || !tabs && child.nativeFrame == a.nativeFrame {
				t.Fatal("folder router ignored ProjectTabs")
			}
			if a.switchFolder(root, false) != child || len(g.apps) != 2 {
				t.Fatal("existing owner duplicated")
			}
			target := launchTarget{path: filepath.Join(root, "next.txt"), line: 3, column: 2}
			a.launchFolders = []launchTarget{target}
			a.advanceLaunchRequests()
			if len(a.launchFolders) != 0 || len(child.launchFolders) != 1 || child.launchFolders[0] != target {
				t.Fatal("queued file did not follow newly created directory owner")
			}
			selected := &sessionView{data: &workspace.Session{ID: "selected", Project: root, Dir: root}}
			child.selected, child.scmVisible = selected, true
			a.showLaunchWindow()
			a.openFolderBackground(root, false)
			if child.selected != selected || !child.scmVisible || g.front() != a {
				t.Fatal("background existing folder reset another owner's selection")
			}
			background := t.TempDir()
			a.openFolderBackground(background, false)
			if g.front() != a || g.exactFolder(background) == a || len(g.apps) != 3 || a.project != space.root || d.Text() != "source private\n" {
				t.Fatal("background new folder stole source selection")
			}
		})
	}
}

func TestNativeOwnersNextAttentionCrossesTabsAndWindows(t *testing.T) {
	for _, shared := range []bool{true, false} {
		t.Run(map[bool]string{true: "tabs", false: "windows"}[shared], func(t *testing.T) {
			a, _, d, _, _ := keyEditor(t)
			d.SetText("private source\n")
			peer, other, _ := routingPeer(t, a, t.TempDir())
			g := a.windows
			g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
			g.ensureFrameID(a)
			g.ensureFrameID(peer)
			f := g.newPhysicalFrame(a)
			if shared {
				f.add(peer)
			} else {
				g.newPhysicalFrame(peer)
			}
			shell := &sessionView{standalone: true, data: &workspace.Session{ID: "attention-peer", Name: "Peer shell", Dir: other.root, Project: other.root}, attention: 2}
			other.terminals = []*sessionView{shell}
			g.focus(a)
			a.nextAttention()
			if g.front() != peer || peer.nativeFrame.active != peer || peer.currentTerminal() != shell || shell.attention != 2 || d.Text() != "private source\n" {
				t.Fatal("attention did not reveal the remote owner or changed source buffer")
			}
			peer.nativeClosed = true
			shell.attention = 1
			g.focus(a)
			a.nextAttention()
			if g.front() != a || shell.attention != 1 || a.status != "No sessions need attention." {
				t.Fatal("attention revived a closed owner")
			}
		})
	}
}

func TestNativeOwnersInactiveLaunchQueueKeepsMoving(t *testing.T) {
	a, space, d, _, _ := keyEditor(t)
	d.SetText("source private\n")
	a.settings.ProjectTabs = true
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
	g.ensureFrameID(a)
	host := g.newPhysicalFrame(a)
	g.layoutReady = true
	g.openNative = func(child *application) { g.ensureFrameID(child); host.add(child) }
	root := t.TempDir()
	path := filepath.Join(root, "next.txt")
	if err := os.WriteFile(path, []byte("first\nsecond\nthird\n"), 0600); err != nil {
		t.Fatal(err)
	}
	child := a.switchFolder(root, false)
	a.launchFolders = []launchTarget{{path: path, line: 3, column: 2}}
	tt := ui.NewTester(host.view, 1280, 860)
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		f := child.files[root]
		if f != nil && f.active != nil && f.fileBatch == nil && !child.busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("inactive launch queue stalled", a.status, child.status)
		}
		time.Sleep(10 * time.Millisecond)
	}
	f := child.fileSpace()
	t.Cleanup(f.close)
	if len(a.launchFolders) != 0 || f.active.Path() != path || f.active.ViewState().Sel[1] != 14 || a.project != space.root || d.Text() != "source private\n" {
		t.Fatal("queued file lost destination, position or private source")
	}
}
