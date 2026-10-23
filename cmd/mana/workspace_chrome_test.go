// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi view.go keyed-pane layout and app_test.go
// TestCommandCenterFitsNarrowWindow to MANA's extra sessions sidebar.
// Exercises real UI clicks; no shell or paid model is launched.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"mana/internal/workspace"
)

func TestWorkspaceChromeKeepsPrivateEditorAcrossSessionsToggle(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	a.settings.AutoSave = false
	a.settings.ProjectTabs = false
	d.SetText("package main\n\n// private 中文 😀\nfunc main() {}\n")
	d.GoTo(3, 4)
	tt.Frame()
	header, ok := tt.Find("Workspace header")
	if !ok || header.H > 40 {
		t.Fatal("compact header missing or expanded", header)
	}
	if _, ok := tt.Find("Sessions sidebar"); ok {
		t.Fatal("file mode mounted duplicate session navigation")
	}
	wide, _ := tt.Find("Editor column 1")
	caret := d.ViewState().Sel
	for range 3 {
		if err := tt.Click("Sessions"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		sidebar, found := tt.Find("Sessions sidebar")
		narrow, _ := tt.Find("Editor column 1")
		if !found || sidebar.W != 260 || wide.W-narrow.W < 250 {
			t.Fatal("sessions toggle did not reserve/release bounded space", sidebar, wide, narrow)
		}
		if err := tt.Click("Hide sessions"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		after, _ := tt.Find("Editor column 1")
		if after.W != wide.W || f.active != d || d.ViewClosed() || d.ViewState().Sel != caret || !d.Dirty() {
			t.Fatal("session panel toggle replaced document state", after, wide)
		}
	}
	if err := tt.Click("Quick open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.quickOpen {
		t.Fatal("command center did not open picker")
	}
	a.closeQuick()
	tt.Frame()
	tt.SetSize(720, 520)
	tt.Frame()
	for _, label := range []string{"Application menu", "Sessions", "Quick open", "Next attention", "Settings"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.X+r.W > 720 || r.Y+r.H > 40 {
			t.Fatal("narrow header action outside visible bounds", label, r)
		}
	}
	narrow, _ := tt.Find("Editor column 1")
	if narrow.H < 200 || narrow.W < 100 {
		t.Fatal("compact chrome left no editor in narrow window", narrow)
	}
	tt.SetSize(1440, 1000)
	tt.Frame()
	if out := os.Getenv("MANA_CHROME_SHOTS"); out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(filepath.Join(out, "compact-editor.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(file, tt.Image()); err != nil {
			t.Fatal(err)
		}
		file.Close()
	}
}

func TestWorkspaceSessionsReviewKeepsLaunchReachableWhenHidden(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	d.SetText("private session document\n")
	s := a.addSession(&workspace.Session{ID: "chrome-review", Name: "Review task", Project: f.root, Dir: f.root})
	a.showFiles = false
	tt.Frame()
	if _, ok := tt.Find("Sessions sidebar"); !ok {
		t.Fatal("agent-review mode did not expose sessions by default")
	}
	if err := tt.Click("Hide sessions"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Launch agent"); !ok {
		t.Fatal("hiding sessions removed the selected agent's launch controls")
	}
	if a.selected != s || d.Text() != "private session document\n" || !d.Dirty() {
		t.Fatal("hiding review navigation changed selected session or private buffer")
	}
	if !a.runCommand("view.sessions") || !a.sessionsVisible() {
		t.Fatal("session navigation could not reopen from command")
	}
}

func TestWorkspaceMenuReturnsFromLooseFilesWithoutReloadingSource(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private source survives menu\n")
	openMenu := func() {
		t.Helper()
		if err := tt.Click("Application menu"); err != nil {
			t.Fatal(err)
		}
	}
	openMenu()
	for _, label := range []string{"Open Files…", "Open Folder…", "Open Folder in New Window…", "Open Recent…", "Loose Files", "Source Files", "Connect to Host…", "Open Settings", "Open Keyboard Shortcuts", "Command Palette…"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Fatal("missing application action", label, tt.Menu())
		}
	}
	if err := tt.ChooseMenuItem("Loose Files"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.project == "" })
	if a.project != "" || f.closed || d.Text() != "private source survives menu\n" {
		t.Fatal("loose menu replaced source document")
	}
	openMenu()
	if err := tt.ChooseMenuItem("Source Files"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.project == f.root && !a.busy })
	if a.project != f.root || a.selected != nil || a.fileSpace() != f || f.active != d || !d.Dirty() {
		t.Fatal("source menu did not restore original private workspace", a.status)
	}
	if !a.runCommand("view.sessions") || !a.sessionsVisible() {
		t.Fatal("command palette cannot expose sessions")
	}
}

func TestWorkspaceAttentionRemainsReachableWithSessionsHidden(t *testing.T) {
	_, frame, owners, tt, pump := railFixture(t, 2)
	source := owners[0]
	d := railDocument(t, source, pump)
	d.SetText("private foreground\n")
	peer := owners[1]
	f := peer.fileSpace()
	s := peer.shellPlaceholder(f)
	s.data = &workspace.Session{ID: "chrome-attention", Name: "Background shell", Project: peer.project, Dir: peer.project}
	s.attention, s.message = 2, "Agent needs review"
	if _, ok := tt.Find("Sessions sidebar"); ok {
		t.Fatal("unexpected sessions sidebar")
	}
	tt.Frame()
	if err := tt.Click("Next attention"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return frame.active == peer })
	if peer.currentTerminal() != s || s.attention != 2 || d.Text() != "private foreground\n" || !d.Dirty() {
		t.Fatal("compact chrome lost background notification routing or acknowledged it implicitly")
	}
	if err := tt.Click("Mark terminal handled (2)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if peer.currentTerminal() != s || s.attention != 0 || frame.active != peer || d.Text() != "private foreground\n" || !d.Dirty() {
		t.Fatal("explicit acknowledgement lost its target or changed the private source")
	}
}

func TestWorkspaceCommandCenterFitsUpstreamNarrowWindow(t *testing.T) {
	root := filepath.Join(t.TempDir(), "workspace-with-a-long-descriptive-name")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	scmFixture(t, root)
	path := filepath.Join(root, "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	a.scmVisible, a.showFiles = false, true
	a.settings.ProjectTabs = false
	a.openFile(f, path)
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	tt.SetSize(760, 400)
	for range 3 {
		tt.Frame()
	}
	if _, ok := tt.Find(filepath.Base(root)); !ok {
		t.Fatal("command center left out folder while room was available")
	}
	tt.SetSize(360, 400)
	for range 3 {
		tt.Frame()
	}
	box, ok := tt.Find("Quick open")
	if !ok || box.X < 0 || box.X+box.W > 360 {
		t.Fatal("command center outside narrow title bar", box)
	}
	name, ok := tt.Find("main.go")
	if !ok || name.X < box.X || name.X+name.W > box.X+box.W {
		t.Fatal("filename outside command center", name, box)
	}
	for _, label := range []string{"Application menu", "Next attention"} {
		r, found := tt.Find(label)
		if !found || r.X < 0 || r.X+r.W > 360 || r.Y+r.H > 40 {
			t.Fatal("narrow action unreachable", label, r)
		}
	}
	if err := tt.Click("Application menu"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Toggle Sessions", "Open Settings"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Fatal("narrow title bar lost overflow action", label)
		}
	}
}

func TestWorkspaceSessionsStayOpenAcrossProjectTabsCommand(t *testing.T) {
	g, _, owners, tt, pump := railFixture(t, 2)
	g.layoutReady = true
	a := owners[0]
	d := railDocument(t, a, pump)
	d.SetText("private layout toggle\n")
	a.toggleSessions()
	tt.Frame()
	for range 2 {
		if !a.runCommand("view.projectTabs") {
			t.Fatal("Project Tabs command unavailable")
		}
		tt.Frame()
		if !a.sessionsVisible() || a.fileSpace().active != d || d.ViewClosed() || d.Text() != "private layout toggle\n" {
			t.Fatal("project layout preference reset sessions panel or private document")
		}
	}
}
