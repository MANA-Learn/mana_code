// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mana/internal/mayoi/settings"
	"mana/internal/physicalpath"
	"mana/internal/testfs"
	"mana/internal/workspace"
)

func TestStartupFolderProbeRejectsAliasRetargetedInUIQueue(t *testing.T) {
	base := t.TempDir()
	first, second, alias := filepath.Join(base, "first"), filepath.Join(base, "second"), filepath.Join(base, "alias")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte(dir), 0600); err != nil {
			t.Fatal(err)
		}
	}
	testfs.Junction(t, alias, first)
	physical, err := physicalpath.Resolve(alias)
	if err != nil {
		t.Fatal(err)
	}
	q := make(chan func(), 8)
	a := &application{project: alias, dispatch: func(fn func()) { q <- fn }}
	a.beginFolderCapability(alias, physical, func(context.Context, string) bool { return true })
	var publish func()
	select {
	case publish = <-q:
	case <-time.After(time.Second):
		t.Fatal("probe did not finish")
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	} // Owned junction entry only.
	testfs.Junction(t, alias, second)
	publish()
	if a.sessionFolderAvailable() {
		t.Fatal("queued result enabled a retargeted folder")
	}
	for _, dir := range []string{first, second} {
		data, err := os.ReadFile(filepath.Join(dir, "keep.txt"))
		if err != nil || string(data) != dir {
			t.Fatal("probe changed a target", dir, err)
		}
	}
}

func TestStartupFolderResolutionKeepsSavedAliasWithoutGitOrStateRewrite(t *testing.T) {
	base := t.TempDir()
	actual, alias := filepath.Join(base, "actual"), filepath.Join(base, "alias")
	if err := os.Mkdir(actual, 0700); err != nil {
		t.Fatal(err)
	}
	testfs.Junction(t, alias, actual)
	store, err := workspace.New(filepath.Join(base, "state"))
	if err != nil {
		t.Fatal(err)
	}
	s := settings.New(filepath.Join(store.Root, "settings.json"), settings.Default().Prefs)
	s.ProjectOrder = []string{alias}
	s.Sessions = map[string]*settings.Session{alias: {Review: []settings.ReviewNote{{ID: "keep", Text: "unsent"}}}}
	if err := s.PersistState(); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(store.Root, "state.json")
	before, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	a := &application{store: store}
	root, physical, err := a.folderLookup().resolveForStartup(actual)
	if err != nil || root != alias || fileIdentity(physical) != fileIdentity(actual) {
		t.Fatal("startup lost saved alias", root, physical, err)
	}
	after, err := os.ReadFile(state)
	if err != nil || string(after) != string(before) {
		t.Fatal("startup lookup rewrote session state", err)
	}
}
