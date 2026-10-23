// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi filecopy_test.go TestExplorerCopyPaste and sidebar.go
// native file-drop flow to MANA's scoped copy and dirty-buffer protections.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestExplorerCopyPartialFailureReleasesBusyScopeAndShowsError(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	d.SetText("private failure buffer")
	src := filepath.Join(t.TempDir(), "first.txt")
	os.WriteFile(src, []byte("copied first"), 0600)
	a.copyPathsInto(f, []string{src, filepath.Join(filepath.Dir(src), "missing.txt")}, f.root)
	pump(func() bool { return !a.busy })
	if a.fileBusyRoot != "" || f.copyProgress != nil || !strings.Contains(a.status, "Explorer copy:") {
		t.Fatal("failed copy left scope locked or hid error", a.status)
	}
	data, err := os.ReadFile(filepath.Join(f.root, "first.txt"))
	if err != nil || string(data) != "copied first" || !d.Dirty() || d.Text() != "private failure buffer" {
		t.Fatal("partial failure lost copied/source buffer data", err)
	}
}

func TestExplorerNativeFileCopyNamesAndPreservesPrivateBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private original buffer\n")
	source := filepath.Join(t.TempDir(), "code.txt")
	os.WriteFile(source, []byte("external copy\n"), 0600)
	for _, name := range []string{"code copy.txt", "code copy 2.txt"} {
		nativeFileDrop(t, tt, "Drag file code.txt", source)
		pump(func() bool { _, err := os.Stat(filepath.Join(f.root, name)); return err == nil && !a.busy })
		data, err := os.ReadFile(filepath.Join(f.root, name))
		if err != nil || string(data) != "external copy\n" {
			t.Fatal("copy contents differ", err)
		}
	}
	disk, _ := os.ReadFile(d.Path())
	if string(disk) != "disk\n" || !d.Dirty() || d.Text() != "private original buffer\n" || f.copyProgress != nil {
		t.Fatal("copy changed disk/private buffer or leaked transfer")
	}
	dir := filepath.Join(f.root, "destination")
	os.Mkdir(dir, 0700)
	f.tree.Refresh()
	pump(func() bool { _, ok := tt.Find("Copy files into destination"); return ok })
	nativeFileDrop(t, tt, "Copy files into destination", source)
	pump(func() bool { _, err := os.Stat(filepath.Join(dir, "code.txt")); return err == nil && !a.busy })
	if _, err := os.Stat(source); err != nil {
		t.Fatal("copy removed source", err)
	}
}

func TestExplorerCopyRejectsProtectedAndOtherWorkspaceTargets(t *testing.T) {
	a, f, _, _, pump := keyEditor(t)
	src := filepath.Join(t.TempDir(), "note.txt")
	os.WriteFile(src, []byte("source"), 0600)
	for _, dir := range []string{filepath.Join(f.root, ".git"), t.TempDir()} {
		if err := validateCopyDestination(f.root, dir, []string{src}); err == nil {
			t.Fatal("unsafe copy destination accepted", dir)
		}
	}
	gitSource := filepath.Join(t.TempDir(), ".git")
	os.WriteFile(gitSource, []byte("must not publish"), 0600)
	if err := validateCopyDestination(f.root, f.root, []string{gitSource}); err == nil {
		t.Fatal("copy could publish Git metadata")
	}
	other := a.fileSpace()
	a.openLooseFiles()
	a.copyPathsInto(other, []string{src}, f.root)
	if a.busy || f.copyProgress != nil {
		t.Fatal("old target accepted after workspace switch")
	}
	pump(func() bool { return !a.busy })
}

func TestExplorerNativeCopyUploadsToSSHRoot(t *testing.T) {
	h := sshtest.Start(t)
	a, _, _, tt, pump := keyEditor(t)
	a.project, a.selected = h.Dir, nil
	a.showFiles, a.scmVisible = true, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	pump(func() bool { return f.tree.Loaded(f.root) })
	src := filepath.Join(t.TempDir(), "uploaded.txt")
	os.WriteFile(src, []byte("upload from explorer\n"), 0600)
	nativeFileDrop(t, tt, "Files tree", src)
	path := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/uploaded.txt")
	pump(func() bool { return !a.busy && f.copyProgress == nil && a.status == "Copied 1 item(s) into Explorer" })
	data, err := vfs.ReadFile(path)
	if err != nil || string(data) != "upload from explorer\n" {
		t.Fatal("SSH explorer upload differs", err, a.status)
	}
}
