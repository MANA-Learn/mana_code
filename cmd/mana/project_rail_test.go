// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi projects_test.go rail/hidden-project/layout cases adapted to MANA.
package main

import (
	"image/png"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestProjectRailNativeShowcase(t *testing.T) {
	outDir := os.Getenv("MANA_TEST_SCREENSHOTS")
	if outDir == "" {
		t.Skip("set MANA_TEST_SCREENSHOTS for native rail image")
	}
	root := filepath.Join(t.TempDir(), "mana-code")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	scmFixture(t, root)
	source := "package review\n\ntype AgentSession struct {\n\tID string\n\tBellCount int\n\tHandled bool\n}\n\nfunc (s *AgentSession) NeedsReview() bool {\n\treturn s.BellCount > 0 && !s.Handled\n}\n"
	if err := os.WriteFile(filepath.Join(root, "review.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "add", "review.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "commit", "-m", "Review fixture"); err != nil {
		t.Fatal(err)
	}
	a, _, tt, pump := commitHarness(t, root)
	data, err := a.store.Create(root, "Review API")
	if err != nil {
		t.Fatal(err)
	}
	session := a.addSession(data)
	a.showFiles, a.scmVisible = true, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	a.openFile(f, filepath.Join(f.root, "review.go"))
	pump(func() bool { return f.active != nil })
	f.active.SetText(source + "\n// Keep attention attached to the session.\n")
	term, _ := reviewNativeTerminal(t)
	session.term, session.running, session.generation = term, true, 1
	session.attention = 1
	session.message = "Review requested · session changes stay isolated"
	term.Feed([]byte("\x1b[32m[ok] tests passed\x1b[0m\r\nReview is ready.\r\n\r\nWaiting for your feedback...\r\n"))
	other := filepath.Join(t.TempDir(), "docs-site")
	os.MkdirAll(other, 0700)
	a.selected = nil
	a.addProject(other)
	bg := a.fileSpace()
	t.Cleanup(bg.close)
	bg.terminals = []*sessionView{{standalone: true, data: &workspace.Session{ID: "docs-bell", Name: "Docs agent", Dir: other, Project: other}, attention: 2}}
	a.selected, a.project = session, root
	a.settings.ProjectTabs = true
	a.moveTerminalToLockedRight()
	tt.Frame()
	if err := os.MkdirAll(outDir, 0700); err != nil {
		t.Fatal(err)
	}
	output, err := os.Create(filepath.Join(outDir, "prototype-0.35-project-rail.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(output, tt.Image()); err != nil {
		t.Fatal(err)
	}
	output.Close()
}

func TestProjectRailReleasesEditorSpaceAndKeepsBackgroundAttention(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	a.settings.ProjectTabs = true
	d.SetText("unsaved rail test\n")
	a.splitFileRight()
	tt.Frame()
	rail, ok := tt.Find("Project tabs")
	if !ok || rail.W != projectRailWidth {
		t.Fatal("compact project rail missing", rail)
	}
	compact, _ := tt.Find("Editor column 1")
	if err := tt.Click("Projects and sessions"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	expanded, _ := tt.Find("Editor column 1")
	if !a.projectNavExpanded || compact.W <= expanded.W || !d.Dirty() {
		t.Fatal("navigation expansion lost document or width")
	}
	if err := tt.Click("Hide sessions"); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "Background repo")
	if err := os.MkdirAll(other, 0700); err != nil {
		t.Fatal(err)
	}
	a.addProject(other)
	background := a.fileSpace()
	t.Cleanup(background.close)
	shell := &sessionView{standalone: true, data: &workspace.Session{ID: "background-shell", Name: "Background shell", Dir: other, Project: other}}
	background.terminals = []*sessionView{shell}
	a.alert(shell, "Needs review")
	a.project = f.root
	tt.Frame()
	if a.projectAttention(other) != 1 {
		t.Fatal("background project bell lost")
	}
	if err := tt.Click("Project tab ● Background repo  (1)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.project != other || !d.Dirty() || d.Text() != "unsaved rail test\n" {
		t.Fatal("project selection lost original buffer")
	}
	a.nextAttention()
	tt.Frame()
	if a.currentTerminal() != shell || a.projectAttention(other) != 1 {
		t.Fatal("attention did not select background terminal")
	}
	a.showProject(f.root)
	tt.Frame()
	if a.fileSpace() != f || f.docs[0] != d.Primary() || d.Text() != "unsaved rail test\n" {
		t.Fatal("project switch recreated original buffer")
	}
	if !a.runCommand("view.projectTabs") || a.settings.ProjectTabs {
		t.Fatal("rail toggle failed")
	}
	loaded := settings.Load(a.settings.Path())
	if loaded.ProjectTabs {
		t.Fatal("expanded navigation preference not persisted")
	}
	if !a.runCommand("view.projectTabs") || !a.settings.ProjectTabs {
		t.Fatal("rail toggle did not restore compact mode")
	}
}

func TestProjectOrderRestorePreservesStateAndValidatesNewFolders(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	other := filepath.Join(t.TempDir(), "Other project")
	if err := os.MkdirAll(other, 0700); err != nil {
		t.Fatal(err)
	}
	a.settings.Sessions = map[string]*settings.Session{f.root: {Review: []settings.ReviewNote{{ID: "keep", Text: "review"}}}}
	a.addProject(other)
	a.project = f.root
	d.SetText("unsaved project order")
	a.moveProject(other, f.root)
	if a.projects[0] != other || a.project != f.root || !d.Dirty() {
		t.Fatal("reorder changed active workspace/buffer")
	}
	// Drag the lower root before the upper root, as Mayoi's railDrop/move.
	a.settings.ProjectTabs = true
	tt.Frame()
	source, ok := tt.Find("Project tab " + filepath.Base(f.root))
	if !ok {
		t.Fatal("source rail tab missing")
	}
	if source.X >= projectRailWidth {
		t.Fatalf("source label resolved outside project rail: %+v", source)
	}
	target, ok := tt.Find("Project tab Other project")
	if !ok {
		t.Fatal("target rail tab missing")
	}
	tt.Press(source.X+source.W/2, source.Y+source.H/2)
	tt.Move(source.X+source.W/2, source.Y+source.H/2-10)
	tt.Move(target.X+target.W/2, target.Y+4)
	tt.Release(target.X+target.W/2, target.Y+4)
	tt.Frame()
	pump(func() bool { return a.projects[0] == f.root })
	if a.project != f.root || !a.projectDirty(f.root) {
		t.Fatal("drag changed active project or lost dirty marker")
	}
	a.moveProject(other, f.root)
	saved := settings.Load(a.settings.Path())
	if !slices.Equal(saved.ProjectOrder, a.projects) || len(saved.Sessions[f.root].Review) != 1 {
		t.Fatal("project order overwrote other state")
	}
	restored := &application{settings: saved, projects: []string{f.root}, project: f.root}
	restored.restoreProjectOrder()
	if !slices.Equal(restored.projects, a.projects) || !restored.restoredProjects[other] || restored.restoredProjects[f.root] || restored.files != nil || restored.project != f.root {
		t.Fatal("restore read a new folder or changed explicit selection")
	}
	blank := &application{settings: saved}
	blank.restoreProjectOrder()
	if blank.project != "" || blank.projectRestorePending != other || blank.files != nil {
		t.Fatal("restored metadata bypassed folder validation")
	}
	statePath := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	if err := os.WriteFile(statePath, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(a.projects)
	a.moveProject(f.root, other)
	bytes, err := os.ReadFile(statePath)
	if err != nil || string(bytes) != "{broken" || !slices.Equal(a.projects, before) {
		t.Fatal("reorder overwrote bad state or failed to restore order", err)
	}
}

func TestProjectRestoreRejectsMetadataAndRelativePaths(t *testing.T) {
	root := t.TempDir()
	s := settings.Default()
	s.ProjectOrder = []string{"relative", filepath.Join(root, ".git"), root, root, "bad\x00path"}
	a := &application{settings: s}
	a.restoreProjectOrder()
	if !slices.Equal(a.projects, []string{root}) || a.projectRestorePending != root {
		t.Fatal("unsafe/duplicate restored project accepted", a.projects)
	}
}

func TestProjectInitialsUnicodeAndWordBoundaries(t *testing.T) {
	for name, want := range map[string]string{"mana-code": "MC", "manaCode": "MC", "日本 开发": "日开", "": "?"} {
		if got := projectInitials(name); got != want {
			t.Fatalf("%q -> %q, want %q", name, got, want)
		}
	}
}
