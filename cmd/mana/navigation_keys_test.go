// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi commands.go numeric-navigation scenarios and
// projects.go stepProject to MANA's mixed tabs and protected live owners.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/keymap"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestProjectNavigationFollowsRailAndRetainsPrivateState(t *testing.T) {
	_, frame, owners, tt, pump := railFixture(t, 12)
	a := owners[0]
	d := railDocument(t, a, pump)
	d.SetText("private\n猫😀xyz\n")
	d.GoTo(2, 4)
	caret := d.ViewState().Sel
	session := &sessionView{data: &workspace.Session{ID: "navigation-owner", Project: a.project, Dir: a.project}}
	a.selected = session
	a.showFiles = true
	tt.Frame()
	next, ok := keymap.ParseAccel("Shift+CmdOrCtrl+]")
	if !ok {
		t.Fatal("next-project accelerator")
	}
	tt.Key(next.Mods, next.Key)
	pump(func() bool { return frame.active == owners[1] })
	if !owners[1].runCommand("go.prevProject") || frame.active != a {
		t.Fatal("previous-project command did not return to owner")
	}
	a.runCommand("go.prevProject")
	if frame.active != owners[11] {
		t.Fatal("previous project did not wrap")
	}
	owners[11].runCommand("go.nextProject")
	if frame.active != a || a.selected != session || a.fileSpace().active != d || d.Text() != "private\n猫😀xyz\n" || d.ViewState().Sel != caret {
		t.Fatal("navigation replaced session, buffer or caret")
	}
	if !frame.moveProject(owners[11], owners[1]) {
		t.Fatal("reorder failed")
	}
	a.runCommand("go.nextProject")
	if frame.active != owners[11] {
		t.Fatal("next project followed old owner list rather than visible rail")
	}
	tt.Frame()
	mods := tabModifiers(runtime.GOOS) | ui.Ctrl
	tt.Key(mods, ui.Key9)
	pump(func() bool { return frame.active == frame.tabs[len(frame.tabs)-1] })
	if frame.active == frame.tabs[8] {
		t.Fatal("nine selected ninth project instead of last")
	}
	tt.Key(mods, ui.Key2)
	pump(func() bool { return frame.active == owners[11] })
	frame.activate(a)
	d.Focus()
	tt.Frame()
	stroke := (keymap.Stroke{Mods: mods, Key: ui.Key2}).Accel()
	withKeys(t, a, fmt.Sprintf(`[{"key":%q,"command":"type","args":{"text":"OVERRIDE"},"when":"editorTextFocus"}]`, stroke))
	d.GoTo(1, 1)
	tt.Frame()
	tt.Key(mods, ui.Key2)
	pump(func() bool { return strings.HasPrefix(d.Text(), "OVERRIDE") })
	if frame.active != a {
		t.Fatal("default project shortcut stole custom editor binding")
	}
	withKeys(t, a, fmt.Sprintf(`[{"key":%q,"command":"-go.nextProject"}]`, stroke))
	tt.Frame()
	tt.Key(mods, ui.Key2)
	tt.Frame()
	if frame.active != a {
		t.Fatal("removed stroke still selected project")
	}
	withKeys(t, a, fmt.Sprintf(`[{"key":%q,"command":"type","args":{"text":"CHORD"}}]`, stroke+" x"))
	tt.Frame()
	tt.Key(mods, ui.Key2)
	tt.Frame()
	if frame.active != a || !a.chording() {
		t.Fatal("project shortcut consumed a chord prefix")
	}
	tt.TypeKey(0, ui.KeyX, "x")
	pump(func() bool { return strings.Contains(d.Text(), "CHORD") })
	a.keys.chain = &commandMacro{root: a.fileRoot()}
	frame.activate(owners[1])
	if a.keys.chain != nil {
		t.Fatal("hidden owner's command macro could resume unexpectedly")
	}
	owners[1].settings.ProjectTabs = false
	if _, _, ok := owners[1].indexedShortcut(mods, ui.Key1); ok {
		t.Fatal("project digit shortcut active with Project Tabs disabled")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "disk\n" {
		t.Fatal("navigation wrote private buffer to disk", err)
	}
}

func TestIndexedTabsUseMixedOrderAndCurrentColumn(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private tab buffer\n")
	for i := 1; i <= 10; i++ {
		path := filepath.Join(f.root, fmt.Sprintf("number-%02d.txt", i))
		if err := os.WriteFile(path, []byte("numbered\n"), 0600); err != nil {
			t.Fatal(err)
		}
		a.openFile(f, path)
		pump(func() bool { return f.active != nil && f.active.Path() == path })
	}
	col := f.currentColumn()
	shell := a.shellPlaceholder(f)
	a.terminalToColumn(f, shell, col)
	col.placeTab(columnTab{term: shell}, 1)
	imagePath := filepath.Join(f.root, "digits.png")
	writeImageFixture(t, imagePath, 30, 20)
	a.openFile(f, imagePath)
	pump(func() bool { return a.activeImage() != nil })
	diff := a.addDiffTab(f, col, scmChoice{all: true, key: "all"}, settings.Tab{})
	a.showDiffTab(f, col, diff)
	col.placeTab(columnTab{diff: diff}, len(col.orderedTabs()))
	pump(func() bool { return diff.state.review != nil && !diff.state.reviewRunning })
	last := col.orderedTabs()[len(col.orderedTabs())-1]
	mods := tabModifiers(runtime.GOOS)
	tt.Key(mods, ui.Key1)
	pump(func() bool { return col.activeTab().doc == d })
	tt.Key(mods, ui.Key2)
	pump(func() bool { return col.activeTab().term == shell })
	tt.Key(mods, ui.Key9)
	pump(func() bool { return col.activeTab() == last })
	if len(col.orderedTabs()) <= 9 || last.diff != diff {
		t.Fatal("fixture does not exercise last mixed tab beyond ninth")
	}
	col.placeTab(columnTab{diff: diff}, 0)
	tt.Frame()
	tt.Key(mods, ui.Key1)
	pump(func() bool { return col.activeTab().diff == diff })
	a.showDocument(f, d)
	a.splitFileRight()
	tt.Frame()
	right := f.currentColumn()
	if right == col || len(right.orderedTabs()) != 1 {
		t.Fatal("column fixture failed")
	}
	tt.Key(mods, ui.Key9)
	tt.Frame()
	if f.currentColumn() != right || !right.active.SameBuffer(d) || d.Text() != "private tab buffer\n" {
		t.Fatal("digit selected a tab from another column or reloaded private text")
	}
	tt.Key(mods, ui.Key8)
	tt.Frame()
	if f.currentColumn() != right || len(right.orderedTabs()) != 1 {
		t.Fatal("out-of-range digit created or switched a tab")
	}
}

func TestLooseQuickOpenCommandPaletteAndCustomBinding(t *testing.T) {
	a, originalSpace, original, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	original.SetText("private project\n")
	a.openLooseFiles()
	tt.Frame()
	draft := newUntitledTest(t, a, tt)
	draft.SetText("private draft\n")
	f := a.fileSpace()
	path := filepath.Join(t.TempDir(), "owned-note.md")
	if err := os.WriteFile(path, []byte("# disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openFileRoot(f, path, filepath.Dir(path))
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	if !a.runCommand("go.quickOpen") || !a.quickOpen || a.commandMode || f.indexing || len(f.index) != 1 || f.index[0] != path {
		t.Fatal("registry blocked loose quick-open or scanned unowned paths", f.index)
	}
	a.closeQuick()
	withKeys(t, a, `[{"key":"ctrl+alt+q","command":"go.quickOpen"}]`)
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyQ)
	pump(func() bool { return a.quickOpen && !a.commandMode })
	a.closeQuick()
	a.openCommands()
	tt.Frame()
	tt.Type("Quick Open")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	pump(func() bool { return a.quickOpen && !a.commandMode })
	if draft.Text() != "private draft\n" || !draft.Dirty() || original.Text() != "private project\n" || originalSpace.closed {
		t.Fatal("command navigation changed hidden private buffers")
	}
}

func TestCloseProjectCommandUsesEntireOwnerAndCanCancel(t *testing.T) {
	_, frame, owners, tt, pump := railFixture(t, 2)
	a := owners[0]
	d := railDocument(t, a, pump)
	d.SetText("private project\n")
	a.openLooseFiles()
	tt.Frame()
	draft := newUntitledTest(t, a, tt)
	draft.SetText("private loose\n")
	if !a.runCommand("file.closeProject") || a.scopeClose == nil || !a.scopeClose.owner || len(a.scopeDirty(a.scopeClose)) != 2 {
		t.Fatal("command did not protect entire owner including loose files")
	}
	tt.Frame()
	if err := tt.Click("Keep open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.scopeClose != nil || a.nativeClosed || d.ViewClosed() || draft.Text() != "private loose\n" {
		t.Fatal("cancelled project command discarded private text")
	}
	a.runCommand("file.closeProject")
	a.finishScopeClose(a.scopeClose, true)
	pump(func() bool { return a.nativeClosed })
	if len(frame.tabs) != 1 || frame.active != owners[1] || owners[1].nativeClosed {
		t.Fatal("close-project command removed a sibling")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "disk\n" {
		t.Fatal("discard wrote private text", err)
	}
}

func TestTabDigitModifierAcrossPlatforms(t *testing.T) {
	for _, host := range []string{"windows", "linux", "darwin"} {
		want := ui.Alt
		if host == "darwin" {
			want = ui.Super
		}
		if tabModifiers(host) != want {
			t.Fatal(host, "wrong numeric-tab modifier")
		}
	}
}

func TestIndexedTerminalNavigationDoesNotLeakKeysAndHonorsOverride(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private terminal navigation\n")
	col := f.currentColumn()
	s := a.shellPlaceholder(f)
	s.running, s.generation = true, 1
	term, conn := reviewNativeTerminal(t, terminal.Options{OnKey: func(mods ui.Modifiers, key ui.Key) bool {
		return a.terminalKey(s, 1, mods, key)
	}})
	s.term = term
	a.terminalToColumn(f, s, col)
	tt.Frame()
	if err := tt.Click("Terminal"); err != nil {
		t.Fatal(err)
	}
	mods := tabModifiers(runtime.GOOS)
	tt.Key(mods, ui.Key1)
	pump(func() bool { return col.activeTab().doc == d })
	if s.term != term || !s.running || d.Text() != "private terminal navigation\n" {
		t.Fatal("navigation restarted terminal or replaced private document")
	}
	select {
	case got := <-conn.input:
		t.Fatalf("navigation stroke reached PTY: %q", got)
	case <-time.After(50 * time.Millisecond):
	}
	a.activateMixedTab(f, col, columnTab{term: s})
	stroke := (keymap.Stroke{Mods: mods, Key: ui.Key1}).Accel()
	withKeys(t, a, fmt.Sprintf(`[{"key":%q,"command":"type","args":{"text":"custom wire"},"when":"terminalFocus"}]`, stroke))
	tt.Frame()
	if err := tt.Click("Terminal"); err != nil {
		t.Fatal(err)
	}
	tt.Key(mods, ui.Key1)
	drained := false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	select {
	case got := <-conn.input:
		if string(got) != "custom wire" || col.activeTab().term != s {
			t.Fatalf("default stole terminal override: %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("terminal override did not reach VT connection")
	}
	withKeys(t, a, `[]`)
	if !a.terminalKey(s, 1, mods, ui.Key1) {
		t.Fatal("default digit was not intercepted")
	}
	s.generation++
	drained = false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if col.activeTab().term != s {
		t.Fatal("stale terminal callback navigated a replacement generation")
	}
}

func TestProjectSwitchMacroStopsBeforeWritingHiddenOwner(t *testing.T) {
	_, frame, owners, tt, pump := railFixture(t, 2)
	a := owners[0]
	d := railDocument(t, a, pump)
	d.SetText("private macro buffer\n")
	startMacro(t, a, `["go.nextProject", "file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return frame.active == owners[1] })
	if a.keys.chain != nil || !d.Dirty() {
		t.Fatal("project-switch macro kept pending write steps")
	}
	frame.activate(a)
	tt.Frame()
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != "disk\n" || !d.Dirty() {
		t.Fatal("returning to owner resumed hidden macro save", err)
	}
}
