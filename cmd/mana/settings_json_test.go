// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/editor"
)

func TestSettingsJSONEditorSavesAndReloadsWithoutChangingProjectBuffer(t *testing.T) {
	a, f, original, tt, pump := keyEditor(t)
	root := a.project
	original.SetText("private 中文🙂\n")
	a.startSettingsWatch()
	defer a.stopSettings()
	a.openSettings()
	tt.Frame()
	if err := tt.Click("Open Settings (JSON)"); err != nil {
		t.Fatal(err)
	}
	path := a.settings.Path()
	pump(func() bool { return f.active != nil && f.active.Path() == path && f.fileBatch == nil })
	j := f.active
	j.SetText(`{"fontSize":18,"theme":"qoder","autoSave":false,"vimCtrlKeys":true}`)
	a.saveFile(f, j)
	pump(func() bool {
		return !j.Saving && !j.Dirty() && a.settings.FontSize == 18 && a.settings.Theme == "qoder"
	})
	if a.project != root || a.fileSpace() != f || !a.settings.VimCtrlKeys || !original.Dirty() || original.Text() != "private 中文🙂\n" {
		t.Fatal("settings edit changed project/private buffer or failed to apply advanced setting")
	}
	j.SetText(`{"fontSize":`)
	a.openSettings()
	if !a.runBinding("workbench.action.openSettingsJson", nil, placeInput) {
		t.Fatal(a.status)
	}
	pump(func() bool { return f.active != nil && f.active.SameBuffer(j) && f.fileBatch == nil })
	tt.Frame()
	if a.settingsOpen || !f.active.Dirty() || f.active.Text() != `{"fontSize":` {
		t.Fatal("JSON alias lost the private settings buffer")
	}
}

func TestSettingsJSONRevealsPeerMissingPrivateBufferAndPreservesCaller(t *testing.T) {
	a, source, original, _, pump := keyEditor(t)
	original.SetText("caller private 中文🙂")
	a.runCommand("file.settingsJson")
	path := a.settings.Path()
	pump(func() bool { return source.active != nil && source.active.Path() == path && source.fileBatch == nil })
	j := source.active
	j.SetText("peer settings private 中文🙂")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	peerPath := filepath.Join(root, "peer.txt")
	if err := os.WriteFile(peerPath, []byte("peer disk"), 0600); err != nil {
		t.Fatal(err)
	}
	peer, f, peerPump := routingPeer(t, a, root)
	peer.openFile(f, peerPath)
	peerPump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("other window private")
	peer.openSettingsJSON()
	pump(func() bool { return source.active != nil && source.active.SameBuffer(j) && source.fileBatch == nil })
	if a.windows.front() != a || !j.Dirty() || j.Text() != "peer settings private 中文🙂" || !original.Dirty() || original.Text() != "caller private 中文🙂" {
		t.Fatal("settings did not reveal the existing owning window/private buffers")
	}
	if f.active != d || d.Text() != "other window private" || !d.Dirty() || peer.project != root || a.project != source.root {
		t.Fatal("JSON routing changed another project's active document")
	}
}

func TestSettingsJSONDoesNotReplaceInvalidFileOrMissingPrivateBuffer(t *testing.T) {
	a, f, _, _, pump := keyEditor(t)
	path := a.settings.Path()
	bad := []byte(`{"fontSize":`)
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	a.openSettingsJSON()
	pump(func() bool { return f.active != nil && f.active.Path() == path && f.fileBatch == nil })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(bad) || f.active.Text() != string(bad) {
		t.Fatal("opening settings replaced invalid JSON", err)
	}
	var d *editor.Document = f.active
	d.SetText("private missing settings 中文🙂")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	a.openSettingsJSON()
	pump(func() bool { return f.active != nil && f.active.SameBuffer(d) && f.fileBatch == nil })
	if !d.Dirty() || d.Text() != "private missing settings 中文🙂" {
		t.Fatal("lost missing-file private settings buffer")
	}
}
