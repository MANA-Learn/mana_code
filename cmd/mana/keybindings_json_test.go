// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/keymap"
)

func TestKeybindingsJSONEditorTemplateHotReloadAndRepair(t *testing.T) {
	a, f, original, tt, pump := keyEditor(t)
	root := a.project
	disk, err := os.ReadFile(original.Path())
	if err != nil {
		t.Fatal(err)
	}
	original.SetText("source private 中文🙂")
	a.startKeybindingsWatch()
	defer a.keys.stop()
	a.openKeybindings()
	tt.Frame()
	if err = tt.Click("Open Keyboard Shortcuts (JSON)"); err != nil {
		t.Fatal(err)
	}
	path := keymap.Path(a.settings.Path())
	pump(func() bool { return f.active != nil && f.active.Path() == path && f.fileBatch == nil })
	j := f.active
	if j.Text() != strings.ReplaceAll(keymap.Template, "Mayoi", "MANA Code") {
		t.Fatal("new shortcuts file did not retain upstream JSONC template")
	}
	valid := "// Keep my comment\n[{\"key\":\"ctrl+k q\",\"command\":\"sel.sortAsc\",\"when\":\"editorTextFocus\",},]\n"
	j.SetText(valid)
	a.saveFile(f, j)
	pump(func() bool {
		return !j.Saving && !j.Dirty() && len(a.keys.mapping.Bindings) == 1 && a.keys.mapping.Bindings[0].Command == "sel.sortAsc"
	})
	a.openFile(f, original.Path())
	original.SetText("pear\napple")
	original.GoTo(1, 1)
	original.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.TypeKey(0, ui.KeyQ, "q")
	pump(func() bool { return original.Text() == "apple\npear" })
	previous := a.keys.mapping
	a.openFile(f, path)
	j.SetText("[broken")
	a.saveFile(f, j)
	pump(func() bool { return !j.Saving && !j.Dirty() && a.keys.error != "" })
	if a.keys.mapping != previous {
		t.Fatal("invalid saved JSONC replaced last valid shortcuts")
	}
	// The dedicated editor remains a recovery route even when raw JSON is bad.
	a.openKeybindings()
	tt.Frame()
	a.keys.draft = valid
	if err = tt.Click("Apply keybindings"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && a.keys.error == "" })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != valid {
		t.Fatal("recovery panel did not preserve JSONC", err)
	}
	if a.project != root || a.fileSpace() != f || !original.Dirty() || original.Text() != "apple\npear" {
		t.Fatal("keybindings edit changed the source project/private buffer")
	}
	data, err = os.ReadFile(original.Path())
	if err != nil || string(data) != string(disk) {
		t.Fatal("keybindings edit saved source file", err)
	}
}

func TestKeybindingsJSONFileAliasPreservesMissingPrivateBuffer(t *testing.T) {
	a, f, original, _, pump := keyEditor(t)
	root := a.project
	original.SetText("other private 中文🙂")
	a.runCommand("file.keybindingsJson")
	path := keymap.Path(a.settings.Path())
	pump(func() bool { return f.active != nil && f.active.Path() == path && f.fileBatch == nil })
	j := f.active
	j.SetText("// private unfinished 中文🙂\n[{")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, original.Path())
	if !a.runBinding("workbench.action.openGlobalKeybindingsFile", nil, placeEditor) {
		t.Fatal(a.status)
	}
	pump(func() bool { return f.active != nil && f.active.SameBuffer(j) && f.fileBatch == nil })
	if !j.Dirty() || j.Text() != "// private unfinished 中文🙂\n[{" || a.keys.open {
		t.Fatal("file alias lost private JSONC editor or opened the panel")
	}
	if a.project != root || !original.Dirty() || original.Text() != "other private 中文🙂" {
		t.Fatal("opening JSONC changed original project/buffer")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("reopening a private buffer recreated its missing disk file", err)
	}
}
