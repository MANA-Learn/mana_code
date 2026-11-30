// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi launch/windows_test.go scenarios, adapted to physical frames
// with MANA's shared manifest and independent projectless layouts.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestNativeFramesRestartPartitionsSessionsAndLooseLayouts(t *testing.T) {
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Root, "settings.json")
	prefs := settings.New(path, settings.Default().Prefs)
	rootA, rootB, rootC := t.TempDir(), t.TempDir(), t.TempDir()
	scmFixture(t, rootC)
	data, err := store.Create(rootC, "retained")
	if err != nil {
		t.Fatal(err)
	}
	// Match the resolved root passed by the public folder-opening path.
	rootC = data.Project
	a := &application{store: store, settings: prefs}
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	a.addProject(rootA)
	a.addProject(rootB)
	g.openNative = func(*application) {}
	child := a.openFolderWindow(rootC, true)
	if child == nil || len(child.sessions) != 1 {
		t.Fatal("session not attached")
	}
	child.selected = child.sessions[0]
	if a.looseID() == child.looseID() {
		t.Fatal("windows share loose-file identity")
	}
	prefs.Sessions = map[string]*settings.Session{
		a.looseID():     {Columns: []settings.Column{{Tabs: []settings.Tab{{File: filepath.Join(rootA, "first.txt"), External: true}}}}},
		child.looseID(): {Columns: []settings.Column{{Tabs: []settings.Tab{{File: filepath.Join(rootC, "second.txt"), External: true}}}}},
	}
	g.focus(child)
	g.keepNativeFrames()
	if err = prefs.PersistState(); err != nil {
		t.Fatal(err)
	}
	wantIDs := []int{child.nativeFrameID, a.nativeFrameID}
	bytes, err := os.ReadFile(filepath.Join(store.Root, "state.json"))
	if err != nil || !strings.Contains(string(bytes), "manaNativeFrames") {
		t.Fatal("frame partition not on disk", err)
	}
	reloaded := settings.New(path, settings.Default().Prefs)
	if err = reloaded.ReadState(); err != nil {
		t.Fatal(err)
	}
	store2, err := workspace.New(store.Root)
	if err != nil {
		t.Fatal(err)
	}
	seed := &application{store: store2}
	for _, s := range store2.Sessions {
		seed.addSession(s)
	}
	seed.settings = reloaded
	seed.restoreProjectOrder()
	g2 := &windowGroup{}
	if err = g2.attach(seed); err != nil {
		t.Fatal(err)
	}
	if !g2.restoreNativeFrames(seed, "") || len(g2.apps) != 2 {
		t.Fatal("physical partitions not restored")
	}
	front, other := g2.apps[0], g2.apps[1]
	if !slices.Equal(front.projects, []string{rootC}) || !slices.Equal(other.projects, []string{rootA, rootB}) {
		t.Fatal("project groups flattened", front.projects, other.projects)
	}
	if front.project != rootC || other.project != rootB || front.selected == nil || front.selected.data.ID != data.ID || len(front.sessions) != 1 || len(other.sessions) != 0 {
		t.Fatal("session ownership or active project lost")
	}
	if front.nativeFrameID != wantIDs[0] || other.nativeFrameID != wantIDs[1] {
		t.Fatal("native geometry identities changed")
	}
	if reloaded.Sessions[front.looseID()].Columns[0].Tabs[0].File != filepath.Join(rootC, "second.txt") || reloaded.Sessions[other.looseID()].Columns[0].Tabs[0].File != filepath.Join(rootA, "first.txt") {
		t.Fatal("loose layouts crossed windows")
	}
	if _, err = os.Stat(filepath.Join(data.Dir, "code.txt")); err != nil {
		t.Fatal("restart changed managed worktree", err)
	}
}

func TestNativeFramesRestartKeepsBlankSelectionAndExplicitFolderOwner(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(map[bool]string{false: "blank", true: "explicit"}[explicit], func(t *testing.T) {
			store, err := workspace.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			one, two := t.TempDir(), t.TempDir()
			prefs := settings.Default()
			prefs.NativeFrames = []settings.NativeFrame{{ID: 7, Projects: []string{one}}, {ID: 4, Projects: []string{two}, ActiveProject: two}}
			a := &application{store: store, settings: prefs, projects: []string{one, two}}
			g := &windowGroup{}
			if err = g.attach(a); err != nil {
				t.Fatal(err)
			}
			root := ""
			if explicit {
				root = two
			}
			if !g.restoreNativeFrames(a, root) {
				t.Fatal("not restored")
			}
			if a.project != "" || a.selected != nil || a.projectRestorePending != "" {
				t.Fatal("blank selection replaced by first project")
			}
			if explicit && (g.front().project != two || g.front() == a || g.front().selected != nil) {
				t.Fatal("explicit repo did not focus existing owner")
			}
		})
	}
}

func TestNativeFramesIgnoreUnsafeRootsAndLegacyStateStaysSingle(t *testing.T) {
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, closed := t.TempDir(), t.TempDir()
	prefs := settings.Default()
	a := &application{store: store, settings: prefs, projects: []string{root}, project: root}
	g := &windowGroup{}
	if err = g.attach(a); err != nil {
		t.Fatal(err)
	}
	if g.restoreNativeFrames(a, "") || len(g.apps) != 1 || a.project != root {
		t.Fatal("legacy state repartitioned")
	}
	prefs.ClosedProjects = []string{closed}
	prefs.NativeFrames = []settings.NativeFrame{{ID: 1, Projects: []string{root, root, "relative", root + "\x00bad", filepath.Join(root, ".git", "objects"), closed}, ActiveProject: root}, {ID: 2, Projects: []string{root}}}
	if !g.restoreNativeFrames(a, "") || !slices.Equal(a.projects, []string{root}) || len(g.apps[1].projects) != 0 {
		t.Fatal("unsafe or duplicate root restored")
	}
	if g.restoreNativeFrames(a, "") {
		t.Fatal("startup restore allowed on a live group")
	}
}

func TestNativeFramesScopedLooseTextUsesItsOwnLayout(t *testing.T) {
	a, _, _, tt, pump := keyEditor(t)
	a.nativeFrameID = 4
	if a.settings.Sessions == nil {
		a.settings.Sessions = map[string]*settings.Session{}
	}
	path := filepath.Join(t.TempDir(), "loose.txt")
	if err := os.WriteFile(path, []byte("independent 😀\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.settings.Sessions[a.looseID()] = &settings.Session{Columns: []settings.Column{{Tabs: []settings.Tab{{File: path, External: true}}, Active: 0}}}
	a.openLooseFiles()
	pump(func() bool { return a.fileSpace().active != nil })
	tt.Frame()
	f := a.fileSpace()
	if !f.loose || f.root != a.looseID() || f.active.Path() != path || f.active.Text() != "independent 😀\n" || f.layout.failed {
		t.Fatal("scoped loose restoration failed")
	}
}

func TestNativeFramesLocalCloseRemovesOnlyItsLooseLayout(t *testing.T) {
	a, _, _, _, _ := keyEditor(t)
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	g.openNative = func(*application) {}
	child := a.openFolderWindow(t.TempDir(), false)
	a.settings.Sessions = map[string]*settings.Session{a.looseID(): {}, child.looseID(): {}}
	closedID := child.looseID()
	g.closedNative(child)
	if a.settings.Sessions[a.looseID()] == nil || a.settings.Sessions[closedID] != nil || len(a.settings.NativeFrames) != 1 || a.settings.NativeFrames[0].ID != a.nativeFrameID {
		t.Fatal("local close lost another frame or retained closed loose layout")
	}
	child = a.openFolderWindow(t.TempDir(), false)
	a.settings.Sessions[child.looseID()] = &settings.Session{}
	keptID := child.looseID()
	g.keepNativeFrames()
	g.quitting = true
	g.closedNative(child)
	if len(a.settings.NativeFrames) != 2 || a.settings.Sessions[keptID] == nil {
		t.Fatal("global quit erased restart state")
	}
}

func TestNativeFramesCloseProjectKeepsSiblingGlobalOrder(t *testing.T) {
	a, _, _, _, _ := keyEditor(t)
	g := &windowGroup{}
	if err := g.attach(a); err != nil {
		t.Fatal(err)
	}
	g.openNative = func(*application) {}
	peerRoot := t.TempDir()
	child := a.openFolderWindow(peerRoot, false)
	closing := a.project
	a.requestScopeClose(true)
	if a.scopeClose != nil || slices.Contains(a.settings.ProjectOrder, closing) || !slices.Contains(a.settings.ProjectOrder, peerRoot) || child.project != peerRoot {
		t.Fatal("project close dropped sibling order or did not complete")
	}
}
