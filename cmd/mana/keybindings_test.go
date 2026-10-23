// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Chord/input/override cases adapted from Mayoi cmd/mayoi/keymap_test.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff, with MANA persistence guards.
package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/keymap"
	"mana/internal/workspace"
)

func withKeys(t *testing.T, a *application, source string) {
	t.Helper()
	a.ensureKeys()
	km, e := keymap.Parse([]byte(source))
	if e != nil || len(km.Errors) > 0 {
		t.Fatal("test keybindings", e, km)
	}
	if !a.acceptKeybindings(km, nil) {
		t.Fatal(a.status)
	}
}

func keyEditor(t *testing.T) (*application, *fileWorkspace, *editor.Document, *ui.Tester, func(func() bool)) {
	t.Helper()
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	a.scmVisible, a.showFiles = false, true
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	f.active.Focus()
	tt.Frame()
	return a, f, f.active, tt, pump
}

func TestKeymapChordInEditorAndLockedInput(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	withKeys(t, a, `[
	 {"key":"ctrl+. e s", "command":"editor.action.sortLinesAscending", "when":"editorTextFocus"},
	 {"key":"ctrl+k", "command":"type", "args":{"text":"中文"}, "when":"editorTextFocus && !editorReadonly"}
	]`)
	d.SetText("pear\napple\nfig")
	d.GoTo(1, 1)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.Frame()
	if !tt.HasText("Waiting for next shortcut key") {
		t.Fatal("chord status missing", tt.Texts())
	}
	tt.TypeKey(0, ui.KeyE, "e")
	tt.TypeKey(0, ui.KeyS, "s")
	pump(func() bool { return d.Text() == "apple\nfig\npear" })
	if a.chording() {
		t.Fatal("chord or held key remained")
	}
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.KeyX, "x")
	tt.Frame()
	if d.Text() != "apple\nfig\npear" || a.chording() {
		t.Fatal("invalid chord typed text", d.Text())
	}
	tt.Type("z")
	tt.Frame()
	if !strings.Contains(d.Text(), "z") {
		t.Fatal("typing after chord blocked")
	}
	d.GoTo(1, 1)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	pump(func() bool { return strings.HasPrefix(d.Text(), "中文") })
	before := d.Text()
	a.fileBusyRoot = f.root
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Type("blocked")
	tt.Frame()
	if d.Text() != before {
		t.Fatal("custom key bypassed file operation lock")
	}
	if d.InsertText("also blocked") {
		t.Fatal("binding text insertion bypassed document lock")
	}
}

func TestKeymapRemovesSaveAndOverridesWindowShortcut(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	save := (keymap.Stroke{Mods: ui.Cmd, Key: ui.KeyS}).Accel()
	quick := (keymap.Stroke{Mods: ui.Cmd, Key: ui.KeyP}).Accel()
	withKeys(t, a, fmt.Sprintf(`[
	 {"key":%q,"command":"-workbench.action.files.save"},
	 {"key":%q,"command":"type","args":{"text":"mapped"},"when":"editorTextFocus"}
	]`, save, quick))
	d.SetText("unsaved")
	d.GoTo(1, 1)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if got, e := os.ReadFile(d.Path()); e != nil || string(got) != "disk\n" || !d.Dirty() {
		t.Fatal("removed save shortcut still wrote", e)
	}
	tt.Key(ui.Cmd, ui.KeyP)
	pump(func() bool { return strings.HasPrefix(d.Text(), "mapped") })
	if a.quickOpen {
		t.Fatal("overridden window shortcut also opened quick picker")
	}
}

func TestKeymapChordInTextFieldDoesNotTypeItsKeys(t *testing.T) {
	a, _, _, tt, pump := keyEditor(t)
	withKeys(t, a, `[{"key":"ctrl+. 1","command":"view.theme.matrix","when":"textInputFocus && !editorTextFocus"}]`)
	a.openQuick()
	tt.Frame()
	tt.Type("ma")
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.KeyX, "x")
	tt.Frame()
	if a.quickQuery != "ma" || a.chording() {
		t.Fatal("invalid chord leaked into query", a.quickQuery)
	}
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.Key1, "1")
	pump(func() bool { return a.settings.Theme == "matrix" })
	if a.quickQuery != "ma" {
		t.Fatal("binding typed into quick input", a.quickQuery)
	}
	tt.Type("z")
	tt.Frame()
	if a.quickQuery != "maz" {
		t.Fatal("query typing did not resume", a.quickQuery)
	}
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.quickOpen || a.chording() || a.quickQuery != "maz" {
		t.Fatal("Escape closed picker instead of canceling chord")
	}
	withKeys(t, a, `[{"key":"down","command":"view.theme.claude","when":"textInputFocus && !editorTextFocus"}]`)
	tt.Frame()
	at := a.quickSelection
	tt.Key(0, ui.KeyDown)
	pump(func() bool { return a.settings.Theme == "claude" })
	if a.quickSelection != at || a.quickQuery != "maz" {
		t.Fatal("picker default arrow also handled mapped key")
	}
}

func TestKeybindingsSettingsKeepJSONCAndRejectExternalConflict(t *testing.T) {
	a, _, _, tt, pump := keyEditor(t)
	a.openKeybindings()
	tt.Frame()
	valid := "// keep this comment\n[{\"key\":\"ctrl+k s\",\"command\":\"file.save\",},]\n"
	a.keys.draft = valid
	if e := tt.Click("Apply keybindings"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.busy })
	path := keymap.Path(a.settings.Path())
	if got, e := os.ReadFile(path); e != nil || string(got) != valid || len(a.keys.mapping.Bindings) != 1 {
		t.Fatal("JSONC not preserved", e, a.keys.error)
	}
	if out := os.Getenv("MANA_KEYBINDINGS_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
	previous := a.keys.mapping
	a.keys.draft = "[broken"
	if e := tt.Click("Apply keybindings"); e != nil {
		t.Fatal(e)
	}
	if a.keys.error == "" || a.keys.mapping != previous {
		t.Fatal("bad draft replaced live map")
	}
	if got, e := os.ReadFile(path); e != nil || string(got) != valid {
		t.Fatal("bad draft replaced disk", e)
	}
	external := []byte(`[{"key":"ctrl+b","command":"file.saveAll"}]`)
	if e := os.WriteFile(path, external, 0600); e != nil {
		t.Fatal(e)
	}
	a.keys.draft = valid
	if e := tt.Click("Apply keybindings"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.busy })
	if !strings.Contains(a.keys.error, "changed on disk") {
		t.Fatal("external keybindings overwritten", a.keys.error)
	}
	if e := tt.Click("Reload keybindings"); e != nil {
		t.Fatal(e)
	}
	if a.keys.draft != string(external) {
		t.Fatal("reload did not preserve external rules")
	}
	if a.commentReviewView() != nil {
		t.Fatal("hidden diff treated as visible behind keybindings")
	}
	a.openSCM()
	tt.Frame()
	if a.keys.open || !a.scmVisible {
		t.Fatal("SCM command stayed behind preferences")
	}
}

func TestKeybindingsExternalWatchKeepsLastValidMap(t *testing.T) {
	a, _, _, _, pump := keyEditor(t)
	a.startKeybindingsWatch()
	t.Cleanup(a.keys.stop)
	path := keymap.Path(a.settings.Path())
	write := func(data string) {
		t.Helper()
		if e := os.WriteFile(path, []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(`[{"key":"ctrl+k","command":"file.save"}]`)
	pump(func() bool { return len(a.keys.mapping.Bindings) == 1 })
	previous := a.keys.mapping
	write(`[broken`)
	pump(func() bool { return a.keys.error != "" })
	if a.keys.mapping != previous {
		t.Fatal("bad external file reset bindings")
	}
	write(`[{"key":"ctrl+b","command":"file.saveAll"}]`)
	pump(func() bool { return a.keys.error == "" && a.keys.mapping.Bindings[0].Command == "file.saveAll" })
}

func TestKeymapNativeTerminalChordAndGeneration(t *testing.T) {
	if os.Getenv("MANA_TEST_GHOSTTY") == "" {
		t.Skip("set MANA_TEST_GHOSTTY for actual terminal key routing")
	}
	root := t.TempDir()
	scmFixture(t, root)
	a, _, tt, pump := commitHarness(t, root)
	s := &sessionView{data: &workspace.Session{ID: "key-terminal", Name: "Key terminal", Dir: root, Project: root}, running: true, generation: 1}
	opts := terminal.Options{OnKey: func(mods ui.Modifiers, key ui.Key) bool { return a.terminalKey(s, 1, mods, key) }}
	term, conn := reviewNativeTerminal(t, opts)
	s.term = term
	a.sessions = append(a.sessions, s)
	a.selected, a.scmVisible, a.tabTerminal = s, false, true
	withKeys(t, a, `[
	 {"key":"ctrl+. s","command":"type","args":{"text":"terminal text"},"when":"terminalFocus"},
	 {"key":"ctrl+b","command":"type","args":{"text":"stale text"},"when":"terminalFocus"}
	]`)
	tt.Frame()
	if e := tt.Click("Terminal"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.KeyS, "s")
	drain := func() {
		t.Helper()
		done := false
		a.post(func() { done = true })
		pump(func() bool { return done })
	}
	drain()
	select {
	case got := <-conn.input:
		if !bytes.Equal(got, []byte("terminal text")) {
			t.Fatalf("chord keys leaked into PTY: %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("terminal binding not sent")
	}
	if !a.keyStroke(keymap.Stroke{Mods: ui.Ctrl, Key: ui.KeyB}, placeTerminal) {
		t.Fatal("binding not captured")
	}
	s.generation++
	drain()
	select {
	case got := <-conn.input:
		t.Fatalf("queued binding crossed process generation: %q", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestKeymapQueuedEditDoesNotCrossDocumentOrProject(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	withKeys(t, a, `[
	 {"key":"ctrl+k","command":"type","args":{"text":"stale"},"when":"editorTextFocus"},
	 {"key":"ctrl+. s","command":"sel.sortAsc","when":"editorTextFocus"}
	]`)
	drain := func() {
		t.Helper()
		done := false
		a.post(func() { done = true })
		pump(func() bool { return done })
	}
	path := filepath.Join(f.root, "other.txt")
	if e := os.WriteFile(path, []byte("other\n"), 0600); e != nil {
		t.Fatal(e)
	}
	other, e := editor.Open(f.root, path, nil)
	if e != nil {
		t.Fatal(e)
	}
	f.docs = append(f.docs, other)
	before := d.Text()
	if !a.keyStroke(keymap.Stroke{Mods: ui.Ctrl, Key: ui.KeyK}, placeEditor) {
		t.Fatal("binding not captured")
	}
	a.showDocument(f, other)
	drain()
	if d.Text() != before || other.Text() != "other\n" {
		t.Fatal("queued binding edited another document")
	}
	a.showDocument(f, d)
	tt.Frame()
	a.keyStroke(keymap.Stroke{Mods: ui.Ctrl, Key: ui.KeyPeriod}, placeEditor)
	a.project = t.TempDir()
	a.selected = nil
	t.Cleanup(func() {
		for _, space := range a.files {
			if space != f {
				space.close()
			}
		}
	})
	if a.keyStroke(keymap.Stroke{Key: ui.KeyS}, placeEditor) || len(a.keys.chord) != 0 {
		t.Fatal("pending chord followed another project")
	}
	drain()
	if d.Text() != before {
		t.Fatal("old chord edited original document after switch")
	}
}

func TestKeymapOverrideCommitEnterDoesNotCommit(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	key := (keymap.Stroke{Mods: ui.Cmd, Key: ui.KeyEnter}).Accel()
	withKeys(t, a, fmt.Sprintf(`[{"key":%q,"command":"view.theme.matrix","when":"textInputFocus && !editorTextFocus"}]`, key))
	g := f.sourceControl()
	head := g.status.Head
	g.message = "must not commit"
	tt.Frame()
	if e := tt.Click("Commit Message"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	pump(func() bool { return a.settings.Theme == "matrix" || g.status.Head != head })
	if a.settings.Theme != "matrix" || g.status.Head != head || a.busy {
		t.Fatal("overridden commit key reached default action", a.status)
	}
}

func TestKeymapExplorerAndDiffFocusRouteSeparately(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	folder := filepath.Join(f.root, "folder")
	if e := os.Mkdir(folder, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(folder, "child.txt"), []byte("child\n"), 0600); e != nil {
		t.Fatal(e)
	}
	f.tree.Refresh()
	f.tree.Load(f.root)
	withKeys(t, a, `[
	 {"key":"ctrl+1","command":"view.theme.matrix","when":"filesExplorerFocus && !inputFocus"},
	 {"key":"right","command":"view.theme.claude","when":"filesExplorerFocus"},
	 {"key":"ctrl+k","command":"review.comment","when":"editorFocus && !editorTextFocus"}
	]`)
	pump(func() bool { _, ok := tt.Find("folder"); return ok })
	if e := tt.Click("folder"); e != nil {
		t.Fatal(e)
	}
	if f.treeRow < 0 || f.outline.Item(f.treeRow) != folder {
		t.Fatal("row click did not select folder")
	}
	f.outline.Open.Remove(folder)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.Key1)
	pump(func() bool { return a.settings.Theme == "matrix" })
	tt.Key(0, ui.KeyRight)
	pump(func() bool { return a.settings.Theme == "claude" || f.outline.Open.Has(folder) })
	if a.settings.Theme != "claude" {
		t.Fatal("native list key preempted custom binding")
	}
	if f.outline.Open.Has(folder) {
		t.Fatal("native list also expanded a mapped Right")
	}
	withKeys(t, a, `[{"key":"ctrl+k","command":"review.comment","when":"editorFocus && !editorTextFocus"}]`)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !f.outline.Open.Has(folder) {
		selected := "none"
		if f.treeRow >= 0 && f.treeRow < f.outline.Rows() {
			selected = f.outline.Item(f.treeRow)
		}
		t.Fatalf("unmapped Right lost native tree behavior: row=%d selected=%s focus=%d chord=%v holding=%v open=%v", f.treeRow, selected, a.keys.focus, a.keys.chord, a.keys.holding, f.outline.Open.Has(folder))
	}
	a.openSCM()
	tt.Frame()
	if e := tt.Click("Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	if e := tt.Click("Select review new line code.txt:1 [Unstaged]"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	pump(func() bool { return a.reviewSpace(f.root).draft != nil })
	if a.reviewSpace(f.root).draft.Path != "code.txt" {
		t.Fatal("diff binding used wrong document")
	}
}
