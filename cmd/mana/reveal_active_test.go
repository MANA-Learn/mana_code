// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
)

func TestRevealActiveCommandAndAliasPreservePrivateBuffer(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	d.SetText("private text stays unsaved\n")
	path := d.Path()
	var revealed []string
	a.revealFile = func(path string) { revealed = append(revealed, path) }
	if !a.runCommand("file.reveal") || len(revealed) != 1 || revealed[0] != path {
		t.Fatal("active file was not routed to shell reveal", revealed)
	}
	withKeys(t, a, `[{"key":"ctrl+f12","command":"revealFileInOS","when":"editorTextFocus"}]`)
	d.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyF12)
	pump(func() bool { return len(revealed) == 2 })
	if len(revealed) != 2 || revealed[1] != path || d.Text() != "private text stays unsaved\n" || !d.Dirty() {
		t.Fatal("reveal alias changed buffer or failed to run", revealed)
	}
	a.busy = true
	if a.runCommand("file.reveal") || len(revealed) != 2 {
		t.Fatal("busy command escaped its guard")
	}
	a.busy = false
}

func TestRevealActiveRejectsRemoteAndUntitledPaths(t *testing.T) {
	a, _, d, _, _ := keyEditor(t)
	a.revealFile = func(string) { t.Fatal("unsupported path reached the OS file manager") }
	root, path := d.Root, d.Path()
	d.Relocate(remote.Path("picker-test", "/work"), remote.Path("picker-test", "/work/file.txt"))
	if a.runCommand("file.reveal") {
		t.Fatal("remote file reveal was enabled")
	}
	d.Relocate(root, path)
	a.newUntitledFile()
	if a.runCommand("file.reveal") {
		t.Fatal("untitled file reveal was enabled")
	}
}
