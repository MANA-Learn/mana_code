// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Native menu grouping/routing from fixed Mayoi commands.go/main.go,
// extended with MANA queued ownership, terminal and keymap guards.
package main

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestNativeMenuMatchesBaselineGroupsAndLivePreferences(t *testing.T) {
	a := &application{}
	a.ensureSettings()
	a.settings.Theme = "matrix"
	a.settings.AutoSave = true
	a.settings.Recent = []string{"/current", "/other"}
	a.project = "/current"
	menu := a.nativeMenu(true, func(string, *mygo.Window) {})
	var labels []string
	for _, item := range menu.Items() {
		labels = append(labels, item.Label)
	}
	for _, label := range []string{"File", "Edit", "Selection", "View", "Go", "Git"} {
		if !slices.Contains(labels, label) {
			t.Fatal("missing native group", label, labels)
		}
	}
	for _, id := range []string{"file.new", "file.openFolderWindow", "file.saveAs", "file.installCLI", "file.uninstallCLI", "remote.connect", "remote.forwardPort", "sel.sortAsc", "view.terminalTab", "view.splitRight", "go.nextProject", "git.stageChange", "git.continue", "git.abort", "git.push", "review.send"} {
		item := menu.ItemByID(id)
		if item == nil || item.Label == "" || item.Click == nil {
			t.Fatal("missing command/menu action", id)
		}
	}
	if !menu.ItemByID("file.autoSave").Checked || !menu.ItemByID("view.theme.matrix").Checked || !menu.ItemByID("view.appearance.light").Disabled {
		t.Fatal("theme/preferences state missing")
	}
	if !menu.ItemByID("remote.forwardPort").Disabled || !menu.ItemByID("review.send").Disabled {
		t.Fatal("local menu offers remote/review state without a target")
	}
	old := a.nativeMenuSnapshot()
	old.recent = slices.Clone(old.recent)
	if !sameNativeMenu(&old, a.nativeMenuSnapshot()) {
		t.Fatal("unchanged menu signature differs")
	}
	a.settings.Recent[0] = "/changed"
	if sameNativeMenu(&old, a.nativeMenuSnapshot()) {
		t.Fatal("in-place recent reorder was lost")
	}
	a.settings.Recent = slices.Clone(old.recent)
	if allocs := testing.AllocsPerRun(100, func() { _ = sameNativeMenu(&old, a.nativeMenuSnapshot()) }); allocs != 0 {
		t.Fatal("idle menu state allocates each frame", allocs)
	}
}

func TestNativeMenuRespectsCustomKeysAndTerminalInput(t *testing.T) {
	a := &application{}
	a.ensureSettings()
	bindings := `[{"key":"ctrl+s","command":"-workbench.action.files.save"},{"key":"ctrl+p","command":"type","args":{"text":"custom"}}]`
	if runtime.GOOS == "darwin" {
		bindings = strings.ReplaceAll(bindings, "ctrl+", "cmd+")
	}
	withKeys(t, a, bindings)
	menu := a.nativeMenu(true, func(string, *mygo.Window) {})
	if menu.ItemByID("file.save").Accelerator != "" || menu.ItemByID("go.quickOpen").Accelerator != "" {
		t.Fatal("native accelerator overrode custom binding/removal")
	}
	for _, where := range []keyPlace{placeInput, placeTerminal} {
		a.keys.focus = where
		menu = a.nativeMenu(true, func(string, *mygo.Window) {})
		if it := menu.ItemByID("edit.undo"); it.Role != mygo.RoleUndo || it.Click != nil || it.Accelerator != "" {
			t.Fatal("undo escapes the focused text/terminal client", where, it)
		}
		if menu.ItemByID("file.save").Accelerator != "" {
			t.Fatal("native save steals text/terminal input", where)
		}
	}
}

func TestNativeMenuRoutesExactWindowAndRejectsQueuedOwnerChanges(t *testing.T) {
	g := &windowGroup{}
	a, b := &application{}, &application{}
	a.windows, b.windows = g, g
	g.apps = []*application{a, b}
	var pending []func()
	a.dispatch = func(fn func()) { pending = append(pending, fn) }
	b.dispatch = a.dispatch
	wa, wb := &mygo.Window{}, &mygo.Window{}
	fa, fb := &nativeFrame{g: g, win: wa, active: a, tabs: []*application{a}}, &nativeFrame{g: g, win: wb, active: b, tabs: []*application{b}}
	a.nativeFrame, b.nativeFrame = fa, fb
	g.frames = []*nativeFrame{fa, fb}
	drain := func() {
		t.Helper()
		if len(pending) != 1 {
			t.Fatal("expected one queued native command", len(pending))
		}
		fn := pending[0]
		pending = nil
		fn()
	}
	g.runNativeMenu("view.sessions", wb)
	drain()
	if a.sessionNavSet || !b.sessionNavSet {
		t.Fatal("menu chose MRU instead of its explicit window")
	}
	b.sessionNavSet = false
	g.runNativeMenu("view.sessions", wb)
	fb.active = a
	drain()
	if b.sessionNavSet || a.sessionNavSet {
		t.Fatal("queued menu moved to a replacement active project")
	}
	fb.active = b
	g.runNativeMenu("view.sessions", wb)
	b.project = "replaced-workspace"
	drain()
	if b.sessionNavSet {
		t.Fatal("queued menu used a replacement workspace")
	}
	g.runNativeMenu("view.sessions", &mygo.Window{})
	if len(pending) != 0 {
		t.Fatal("unknown window fell back to MRU")
	}
	g.runNativeMenu("view.sessions", nil)
	drain()
	if !a.sessionNavSet {
		t.Fatal("application menu without window lost focused owner")
	}
}

func TestNativeMenuYieldsControlKeysToVim(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	prefs := a.settings.Prefs
	prefs.Vim = true
	a.settings.SetPrefs(prefs)
	a.applyPreferences()
	d.Focus()
	tt.Frame()
	if !d.VimOwnsControlKeys() {
		t.Fatal("Vim normal mode fixture is inactive")
	}
	a.ensureKeys().focus = placeEditor
	menu := a.nativeMenu(true, func(string, *mygo.Window) {})
	// Ctrl+B/L belong to Vim normal mode on Windows/Linux. The existing
	// UI key path still decides which global shortcuts are available.
	if runtime.GOOS != "darwin" && (menu.ItemByID("view.sidebar").Accelerator != "" || menu.ItemByID("sel.line").Accelerator != "") {
		t.Fatal("native menu stole Vim control keys")
	}
	old := a.nativeMenuSnapshot()
	tt.Key(0, ui.KeyI)
	pump(func() bool { return !d.VimOwnsControlKeys() })
	if d.VimOwnsControlKeys() {
		t.Fatal("fixture did not enter Vim insert mode")
	}
	if sameNativeMenu(&old, a.nativeMenuSnapshot()) {
		t.Fatal("Vim control-key mode change did not invalidate native menu")
	}
}
