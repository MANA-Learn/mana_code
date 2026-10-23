// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi filecopy_test.go TestExplorerCopyPaste and filecopy.go
// remote clipboard ownership to MANA's actual native UI Tester and SSH fixtures.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestExplorerClipboardCopyPasteUsesFileDataAndKeepsDirtyBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private clipboard buffer\n")
	if err := tt.Click("Drag file code.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Files tree") {
		t.Fatal("single file click took keyboard from Explorer")
	}
	tt.Command("copy")
	files, err := tt.ClipboardData().Files()
	if err != nil || !slices.Equal(files, []string{d.Path()}) {
		t.Fatal("Explorer copied text instead of native files", files, err)
	}
	dir := filepath.Join(f.root, "paste-target")
	os.Mkdir(dir, 0700)
	f.tree.Refresh()
	pump(func() bool { _, ok := tt.Find("Copy files into paste-target"); return ok })
	if err := tt.Click("Copy files into paste-target"); err != nil {
		t.Fatal(err)
	}
	tt.Command("paste")
	pump(func() bool { _, err := os.Stat(filepath.Join(dir, "code.txt")); return err == nil && !a.busy })
	tt.Command("paste")
	pump(func() bool { _, err := os.Stat(filepath.Join(dir, "code copy.txt")); return err == nil && !a.busy })
	data, err := os.ReadFile(filepath.Join(dir, "code.txt"))
	if err != nil || string(data) != "disk\n" || !d.Dirty() || d.Text() != "private clipboard buffer\n" {
		t.Fatal("file clipboard copied/saved the private buffer", err)
	}
	// Enter is an explicit request to edit, unlike a mouse preview.
	if err := tt.Click("Drag file code.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if tt.Focused("Files tree") {
		t.Fatal("Enter did not leave Explorer for the editor")
	}
	d.Select(0, 7)
	tt.Frame()
	tt.Command("copy")
	if tt.Clipboard() != "private" || len(a.clipboardSources()) != 0 {
		t.Fatal("Explorer intercepted editor text Copy", tt.Clipboard())
	}
}

func TestExplorerClipboardAsyncTextImageAndContextMenu(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	textPath := filepath.Join(f.root, "fresh.txt")
	imagePath := filepath.Join(f.root, "fresh.png")
	os.WriteFile(textPath, []byte("fresh text"), 0600)
	writeImageFixture(t, imagePath, 20, 20)
	f.tree.Refresh()
	pump(func() bool { _, ok := tt.Find("Drag file fresh.txt"); return ok })
	if err := tt.Click("Drag file fresh.txt"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.active != nil && f.active.Path() == textPath && !f.opening[textPath] })
	if !tt.Focused("Files tree") {
		t.Fatal("asynchronous file preview took keyboard from Explorer")
	}
	if err := tt.Click("Drag file fresh.png"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Files tree") {
		t.Fatal("image preview took keyboard from Explorer")
	}
	if err := tt.RightClick("Drag file fresh.png"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatal(err)
	}
	files, err := tt.ClipboardData().Files()
	if err != nil || !slices.Equal(files, []string{imagePath}) {
		t.Fatal("context menu did not copy the chosen image file", files, err)
	}
	if err := tt.RightClick("Drag file fresh.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { _, err := os.Stat(filepath.Join(f.root, "fresh copy.png")); return err == nil && !a.busy })
}

func TestExplorerClipboardRemoteExpiresAndNativeFilesTakePriority(t *testing.T) {
	a, _, _, tt, _ := keyEditor(t)
	remotePath := remote.Path("clipboard-fixture", "/tmp/remote.txt")
	a.copyFiles(remotePath)
	if !slices.Equal(a.clipboardSources(), []string{remotePath}) {
		t.Fatal("remote file memory lost")
	}
	tt.SetClipboard("new unrelated text")
	if len(a.clipboardSources()) != 0 {
		t.Fatal("replaced clipboard retained a remote file")
	}
	a.copyFiles(remotePath)
	local := filepath.Join(t.TempDir(), "local.txt")
	os.WriteFile(local, []byte("local"), 0600)
	data, err := transfer.FileData(local)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(data)
	if !slices.Equal(a.clipboardSources(), []string{local}) {
		t.Fatal("remote memory overrode native file list")
	}
}

func TestExplorerClipboardRemoteDownloadSameHostAndCrossHost(t *testing.T) {
	h := sshtest.Start(t)
	peer := sshtest.Start(t)
	a, local, _, tt, pump := keyEditor(t)
	source := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/clipboard.txt")
	if _, err := vfs.WriteFile(source, []byte("remote clipboard bytes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.copyFiles(source)
	a.copyPathsInto(local, a.clipboardSources(), local.root)
	pump(func() bool { return !a.busy })
	data, err := os.ReadFile(filepath.Join(local.root, "clipboard.txt"))
	if err != nil || string(data) != "remote clipboard bytes\n" {
		t.Fatal("remote clipboard download failed", err, a.status)
	}
	for _, target := range []struct{ root, name string }{{h.Dir, "clipboard copy.txt"}, {peer.Dir, "clipboard.txt"}} {
		a.project, a.selected, a.scmVisible = target.root, nil, false
		f := a.fileSpace()
		t.Cleanup(f.close)
		tt.Frame()
		a.copyPathsInto(f, a.clipboardSources(), target.root)
		pump(func() bool { return !a.busy })
		_, raw, _ := remote.Split(target.root)
		path := remote.Path(remote.HostOf(target.root), raw+"/"+target.name)
		data, err := vfs.ReadFile(path)
		if err != nil || string(data) != "remote clipboard bytes\n" {
			t.Fatal("remote clipboard transfer failed", err, a.status)
		}
	}
	// Cancel before network IO begins. Render and click the same cancel
	// control, without depending on transfer speed or a large fixture.
	a.project, a.selected, a.scmVisible = local.root, nil, false
	tt.Frame()
	a.copyPathsInto(local, a.clipboardSources(), local.root)
	local.copyProgress.Cancel()
	tt.Frame()
	if err := tt.Click("Cancel file transfer"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy })
	if local.copyProgress != nil || local.copyRemote || a.fileBusyRoot != "" || a.status != "File transfer canceled" {
		t.Fatal("cancelled download left transfer/scope state", a.status)
	}
	if _, err := os.Stat(filepath.Join(local.root, "clipboard copy.txt")); !os.IsNotExist(err) {
		t.Fatal("cancelled download published a destination", err)
	}
}
