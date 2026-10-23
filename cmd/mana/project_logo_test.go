// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi projects_test.go TestProjectIcons,
// TestRailShowsProjectLogo and TestRailScansProjectsNotShown.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestProjectIconsRenderHiddenProjectsAndKeepAttention(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	roots := []string{f.root, t.TempDir(), t.TempDir()}
	for _, root := range roots {
		writeImageFixture(t, filepath.Join(root, "favicon.png"), 32, 24)
	}
	a.projects = append(a.projects, roots[1:]...)
	if a.settings.ProjectIcons {
		t.Fatal("project icons must default off")
	}
	if !a.runCommand("view.projectIcons") {
		t.Fatal("project icon command unavailable")
	}
	tt.Frame()
	if a.logoScans > 2 {
		t.Fatal("unbounded project scans")
	}
	pump(func() bool {
		for _, root := range roots {
			state := a.projectLogos[root]
			if state == nil || state.running || state.src == nil {
				return false
			}
		}
		return true
	})
	for _, root := range roots {
		if _, ok := tt.Find("Project icon " + root); !ok {
			t.Fatal("hidden project logo not rendered", root)
		}
	}
	if !settings.Load(a.settings.Path()).ProjectIcons {
		t.Fatal("project icon preference was not persisted")
	}
	s := a.addSession(&workspace.Session{ID: "logo-attention", Name: "Review", Dir: f.root, Project: f.root})
	s.attention = 3
	d.SetText("keep private icon buffer\n")
	a.showFiles = true
	tt.Frame()
	if a.projectAttention(f.root) != 3 || !a.projectDirty(f.root) {
		t.Fatal("logo lost attention/dirty state")
	}
	if dir := os.Getenv("MANA_TEST_SCREENSHOTS"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		out, err := os.Create(filepath.Join(dir, "project-icons.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(out, tt.Image())
		closeErr := out.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
	a.runCommand("view.projectIcons")
	tt.Frame()
	if a.projectLogos != nil || a.projectAttention(f.root) != 3 || !d.Dirty() {
		t.Fatal("disabling icons retained cache or changed session")
	}
	if _, ok := tt.Find("Project icon " + f.root); ok {
		t.Fatal("disabled icon still shown")
	}
}

func TestProjectIconsDropClosedAndDisabledScanResults(t *testing.T) {
	root := t.TempDir()
	writeImageFixture(t, filepath.Join(root, "favicon.png"), 16, 16)
	q := make(chan func(), 10)
	a := &application{projects: []string{root}, settings: &settings.Settings{Prefs: settings.Prefs{ProjectIcons: true}}, dispatch: func(fn func()) { q <- fn }}
	reply := func() {
		t.Helper()
		select {
		case fn := <-q:
			fn()
		case <-time.After(10 * time.Second):
			t.Fatal("logo scan timeout")
		}
	}
	a.syncProjectLogos()
	a.projectLogo(root)
	old := a.projectLogos[root]
	a.projects = nil
	a.syncProjectLogos()
	a.projects = []string{root}
	a.syncProjectLogos()
	next := a.projectLogos[root]
	reply()
	if next == old || next.src != nil || a.logoScans != 0 {
		t.Fatal("closed project's result reached reopened project")
	}
	a.projectLogo(root)
	a.settings.ProjectIcons = false
	a.syncProjectLogos()
	reply()
	if a.projectLogos != nil || a.logoScans != 0 {
		t.Fatal("disabled scan restored cache")
	}
}

func TestProjectIconsBoundWorkersAndCacheMissingResult(t *testing.T) {
	roots := []string{t.TempDir(), t.TempDir(), t.TempDir()}
	q := make(chan func(), 10)
	a := &application{projects: roots, settings: &settings.Settings{Prefs: settings.Prefs{ProjectIcons: true}}, dispatch: func(fn func()) { q <- fn }}
	a.syncProjectLogos()
	for _, root := range roots {
		a.projectLogo(root)
	}
	if a.logoScans != 2 || a.projectLogos[roots[2]].running {
		t.Fatal("worker bound not enforced")
	}
	for range 2 {
		select {
		case fn := <-q:
			fn()
		case <-time.After(10 * time.Second):
			t.Fatal("scan timeout")
		}
	}
	if state := a.projectLogos[roots[0]]; !state.done || state.src != nil {
		t.Fatal("missing logo state not cached")
	}
	a.projectLogo(roots[0])
	if a.logoScans != 0 {
		t.Fatal("negative cache rescanned each frame")
	}
	a.projectLogo(roots[2])
	select {
	case fn := <-q:
		fn()
	case <-time.After(10 * time.Second):
		t.Fatal("pending project not scanned")
	}
	a.projectLogos[roots[0]].scanned = time.Now().Add(-2 * time.Minute)
	a.projectLogo(roots[0])
	select {
	case fn := <-q:
		fn()
	case <-time.After(10 * time.Second):
		t.Fatal("expired negative cache not rescanned")
	}
}
