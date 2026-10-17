// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// runCommands/open scenarios adapted from Mayoi keymap_test.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA stops on failures and
// checks asynchronous save/open/confirmation and terminal boundaries.
package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/workspace"
)

func startMacro(t *testing.T, a *application, commands string, where keyPlace) {
	t.Helper()
	if !a.runBinding("runCommands", json.RawMessage(`{"commands":`+commands+`}`), where) {
		t.Fatal(a.status)
	}
}

func TestKeymapRunCommandsWaitsForSaveBeforeStage(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("pear\napple\nfig")
	d.GoTo(1, 1)
	withKeys(t, a, `[{"key":"ctrl+. g c","command":"runCommands","args":{"commands":["sel.sortAsc","file.save","git.stageAll"]},"when":"editorTextFocus"}]`)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyPeriod)
	tt.TypeKey(0, ui.KeyG, "g")
	tt.TypeKey(0, ui.KeyC, "c")
	pump(func() bool {
		return d.Text() == "apple\nfig\npear" && !d.Dirty() && !a.busy && a.keys.chain == nil && !f.scm.running
	})
	if data, e := os.ReadFile(d.Path()); e != nil || string(data) != d.Text() {
		t.Fatal("macro did not finish save", e)
	}
	if data, e := workspace.Git(f.root, "show", ":code.txt"); e != nil || string(data) != d.Text() {
		t.Fatal("stage ran before save", string(data), e, a.status)
	}
}

func TestKeymapNestedMacroWaitsForOpenAndSavesNewDocument(t *testing.T) {
	a, f, old, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "other.txt")
	if e := os.WriteFile(path, []byte("other\n"), 0600); e != nil {
		t.Fatal(e)
	}
	startMacro(t, a, `[ {"command":"vscode.open","args":"other.txt"}, {"command":"runCommands","args":{"commands":[{"command":"type","args":{"text":"changed\n"}},"file.save"]}} ]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && !a.busy && len(f.opening) == 0 && !a.anySaving() })
	if data, e := os.ReadFile(path); e != nil || string(data) != "changed\nother\n" {
		t.Fatal("nested macro/open ordering lost", string(data), e, a.status)
	}
	if old.Text() != "disk\n" || f.active == old {
		t.Fatal("macro typed in old document")
	}
}

func TestKeymapMacroFailureStopsBeforeFollowingSave(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	d.SetText("b\na")
	startMacro(t, a, `["sel.sortAsc","missing.command","file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil })
	if d.Text() != "a\nb" || !d.Dirty() || !strings.Contains(a.status, "unavailable") {
		t.Fatal("failure did not stop macro", d.Text(), a.status)
	}
	if data, e := os.ReadFile(d.Path()); e != nil || string(data) != "disk\n" {
		t.Fatal("macro saved after failure", e)
	}
	startMacro(t, a, `[{"command":"vscode.open","args":"missing.txt"},{"command":"type","args":{"text":"wrong"}},"file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil })
	if d.Text() != "a\nb" || !strings.HasPrefix(a.status, "Open:") {
		t.Fatal("failed open fell through to old editor", d.Text(), a.status)
	}
}

func TestKeymapMacroSaveConflictDoesNotStage(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("unsaved")
	if e := os.WriteFile(d.Path(), []byte("external\n"), 0600); e != nil {
		t.Fatal(e)
	}
	startMacro(t, a, `["file.save","git.stageAll"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && !a.busy && !d.Saving })
	if data, e := os.ReadFile(d.Path()); e != nil || string(data) != "external\n" {
		t.Fatal("conflict overwrote external contents", e)
	}
	if data, e := workspace.Git(f.root, "show", ":code.txt"); e != nil || string(data) != "index\n" {
		t.Fatal("macro staged after failed save", string(data), e)
	}
	if !d.Dirty() || d.Text() != "unsaved" {
		t.Fatal("conflict dropped unsaved buffer")
	}
}

func TestKeymapMacroNewFileWaitsForConfirmationAndCancelStops(t *testing.T) {
	a, f, old, tt, pump := keyEditor(t)
	commands := ` ["file.new",{"command":"type","args":{"text":"new contents\n"}},"file.save"] `
	startMacro(t, a, commands, placeEditor)
	tt.Frame()
	pump(func() bool { return a.filePrompt != nil })
	if a.keys.chain == nil || old.Text() != "disk\n" {
		t.Fatal("macro did not pause for new-file input")
	}
	if e := tt.Click("Cancel file operation"); e != nil {
		t.Fatal(e)
	}
	if a.keys.chain != nil || old.Text() != "disk\n" {
		t.Fatal("cancel continued macro")
	}
	startMacro(t, a, commands, placeEditor)
	tt.Frame()
	pump(func() bool { return a.filePrompt != nil })
	if e := tt.Click("Workspace-relative path"); e != nil {
		t.Fatal(e)
	}
	tt.Type("generated.txt")
	if e := tt.Click("Confirm New file"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return a.keys.chain == nil && !a.busy && len(f.opening) == 0 && !a.anySaving() })
	if data, e := os.ReadFile(filepath.Join(f.root, "generated.txt")); e != nil || string(data) != "new contents\n" {
		t.Fatal("macro did not wait for created file", string(data), e, a.status)
	}
	if old.Text() != "disk\n" {
		t.Fatal("new-file macro changed old document")
	}
}

func TestKeymapMacroCannotOpenGitMetadataAndContinueTyping(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, ".git", "config")
	before, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	startMacro(t, a, `[{"command":"vscode.open","args":".git/config"},{"command":"type","args":{"text":"wrong"}},"file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil })
	if data, e := os.ReadFile(path); e != nil || string(data) != string(before) {
		t.Fatal("macro wrote Git metadata", e)
	}
	if f.active != d || d.Text() != "disk\n" {
		t.Fatal("failed metadata open edited old buffer")
	}
}

func TestKeymapMacroScopeAndStepBudget(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.busy = true
	startMacro(t, a, `[{"command":"type","args":{"text":"wrong"}}]`, placeEditor)
	tt.Frame()
	a.project = t.TempDir()
	t.Cleanup(func() {
		for _, space := range a.files {
			if space != f {
				space.close()
			}
		}
	})
	tt.Frame()
	if a.keys.chain != nil || d.Text() != "disk\n" || !strings.Contains(a.status, "workspace changed") {
		t.Fatal("macro crossed workspace", a.status)
	}
	a.busy = false
	a.project = f.root
	large := make([]string, 257)
	for i := range large {
		large[i] = "view.theme.matrix"
	}
	args, _ := json.Marshal(map[string]any{"commands": large})
	if a.runBinding("runCommands", args, placeEditor) || !strings.Contains(a.status, "256") {
		t.Fatal("oversized macro accepted", a.status)
	}
	// A bounded nested queue also stops before reaching a later step.
	startMacro(t, a, `[{"command":"runCommands","args":{"commands":["view.theme.matrix","view.theme.claude"]}},"file.save"]`, placeEditor)
	a.keys.chain.budget = 1
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil })
	if !strings.Contains(a.status, "budget") {
		t.Fatal("nested budget not enforced", a.status)
	}
}

func TestKeymapTerminalMacroStopsOnGenerationChange(t *testing.T) {
	term, conn := reviewNativeTerminal(t)
	a, _, _, tt, _ := keyEditor(t)
	s := &sessionView{data: &workspace.Session{ID: "macro-term", Name: "Macro terminal", Dir: a.project, Project: a.project}, term: term, running: true, generation: 1}
	a.sessions = append(a.sessions, s)
	a.selected, a.tabTerminal = s, true
	startMacro(t, a, `[{"command":"workbench.action.terminal.sendSequence","args":{"text":"one"}},{"command":"type","args":{"text":"two"}}]`, placeTerminal)
	tt.Frame()
	s.generation++
	tt.Frame()
	if a.keys.chain != nil || !strings.Contains(a.status, "terminal changed") {
		t.Fatal("macro followed replacement process", a.status)
	}
	select {
	case got := <-conn.input:
		if string(got) != "one" {
			t.Fatalf("wrong first sequence: %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first sequence missing")
	}
	select {
	case got := <-conn.input:
		t.Fatalf("second sequence crossed generation: %q", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestKeymapMacroFileURIAndExplorerArguments(t *testing.T) {
	a, f, old, tt, pump := keyEditor(t)
	dir := filepath.Join(f.root, "nested space")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "中文 file.txt")
	if e := os.WriteFile(path, []byte("before"), 0600); e != nil {
		t.Fatal(e)
	}
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	uri := (&url.URL{Scheme: "file", Path: uriPath}).String()
	args, _ := json.Marshal(uri)
	startMacro(t, a, `[{"command":"vscode.open","args":`+string(args)+`},{"command":"type","args":{"text":"after "}},"file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && len(f.opening) == 0 && !a.anySaving() })
	if data, e := os.ReadFile(path); e != nil || string(data) != "after before" {
		t.Fatal("file URI did not preserve spaces/Unicode", string(data), e, a.status)
	}
	if old.Text() != "disk\n" {
		t.Fatal("URI macro edited old document")
	}
	pump(func() bool { _, found := tt.Find("nested space"); return found })
	if e := tt.Click("nested space"); e != nil {
		t.Fatal(e)
	}
	if !a.runBinding("explorer.newFile", nil, placeExplorer) || a.filePrompt.value != "nested space/" {
		t.Fatal("new file ignored selected directory", a.status, a.filePrompt)
	}
	a.filePrompt = nil
	if !a.runBinding("renameFile", nil, placeExplorer) || a.filePrompt.path != dir || a.filePrompt.action != "Rename" {
		t.Fatal("rename did not target selected directory")
	}
	a.filePrompt = nil
	if !a.runBinding("moveFileToTrash", nil, placeExplorer) || a.filePrompt.path != dir || a.filePrompt.action != "Delete" {
		t.Fatal("delete did not request existing confirmation")
	}
	if _, e := os.Stat(path); e != nil {
		t.Fatal("argument action changed files before confirmation", e)
	}
}
