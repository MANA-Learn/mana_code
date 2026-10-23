// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi transfer.go askUpload/askDownload and sidebar.go menu
// flow using injected native choosers and actual loopback SSH/IO.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestRemoteTransferDialogsUploadDownloadAndPreserveNames(t *testing.T) {
	h := sshtest.Start(t)
	a, _, d, tt, pump := keyEditor(t)
	d.SetText("private transfer buffer")
	a.project, a.selected, a.scmVisible = h.Dir, nil, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	tt.Frame()
	pump(func() bool { return f.tree.Loaded(f.root) })
	source := filepath.Join(t.TempDir(), "transfer.txt")
	os.WriteFile(source, []byte("explicit upload\n"), 0600)
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if opts.Directory || !opts.Multiple || opts.ButtonLabel != "Upload" || !filepath.IsAbs(opts.DefaultPath) {
			t.Error("wrong upload chooser options", opts)
		}
		return []string{source}, nil
	}
	if err := tt.RightClick("Files tree"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Upload…"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && a.status == "Copied 1 item(s) into Explorer" })
	path := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/transfer.txt")
	data, err := vfs.ReadFile(path)
	if err != nil || string(data) != "explicit upload\n" {
		t.Fatal("upload menu did not copy chosen file", err, a.status)
	}
	pump(func() bool { _, ok := tt.Find("Drag file transfer.txt"); return ok })
	dest := t.TempDir()
	os.WriteFile(filepath.Join(dest, "transfer.txt"), []byte("existing download"), 0600)
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Directory || opts.Multiple || opts.ButtonLabel != "Download" || !opts.CreateDirectories {
			t.Error("wrong download chooser options", opts)
		}
		return []string{dest}, nil
	}
	for _, name := range []string{"transfer copy.txt", "transfer copy 2.txt"} {
		if err := tt.RightClick("Drag file transfer.txt"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem("Download…"); err != nil {
			t.Fatal(err)
		}
		pump(func() bool { return !a.busy && f.downloaded == filepath.Join(dest, name) })
		data, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(data) != "explicit upload\n" {
			t.Fatal("download data differs", err, a.status)
		}
	}
	folder := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/bundle")
	if err := vfs.MkdirAll(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := vfs.WriteFile(remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/bundle/inside.txt"), []byte("directory member"), 0600); err != nil {
		t.Fatal(err)
	}
	f.tree.Refresh()
	pump(func() bool { _, ok := tt.Find("Copy files into bundle"); return ok })
	if err := tt.RightClick("Copy files into bundle"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Download…"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && f.downloaded == filepath.Join(dest, "bundle") })
	if data, err := os.ReadFile(filepath.Join(dest, "bundle", "inside.txt")); err != nil || string(data) != "directory member" {
		t.Fatal("directory download lost member", err, a.status)
	}
	if _, ok := tt.Find("Reveal downloaded file"); !ok {
		t.Fatal("completed download has no reveal action")
	}
	data, _ = os.ReadFile(filepath.Join(dest, "transfer.txt"))
	if string(data) != "existing download" || !d.Dirty() || d.Text() != "private transfer buffer" || a.fileBusyRoot != "" || f.copyProgress != nil {
		t.Fatal("transfer changed existing file/buffer or left scope locked")
	}
}

func TestRemoteTransferDownloadRejectsGitAndStaleChooser(t *testing.T) {
	h := sshtest.Start(t)
	a, _, _, tt, pump := keyEditor(t)
	a.project, a.selected, a.scmVisible = h.Dir, nil, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	tt.Frame()
	path := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/note.txt")
	if _, err := vfs.WriteFile(path, []byte("remote"), 0600); err != nil {
		t.Fatal(err)
	}
	gitDir := filepath.Join(t.TempDir(), ".git")
	os.Mkdir(gitDir, 0700)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{gitDir}, nil }
	a.askRemoteTransfer(f, path, true)
	pump(func() bool { return !a.busy })
	if !strings.Contains(a.status, "Git metadata") || a.fileBusyRoot != "" || f.copyProgress != nil {
		t.Fatal("download allowed Git metadata or left scope locked", a.status)
	}
	if entries, _ := os.ReadDir(gitDir); len(entries) != 0 {
		t.Fatal("rejected download wrote Git metadata")
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.askRemoteTransfer(f, path, true)
	pump(func() bool { return !a.busy })
	if a.status != "File transfer selection canceled" || f.copyProgress != nil || a.fileBusyRoot != "" {
		t.Fatal("cancelled chooser started a transfer", a.status)
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, errors.New("fixture chooser failure") }
	a.askRemoteTransfer(f, f.root, false)
	pump(func() bool { return !a.busy })
	if !strings.Contains(a.status, "fixture chooser failure") || f.copyProgress != nil || a.fileBusyRoot != "" {
		t.Fatal("chooser error was hidden or left scope locked", a.status)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	dest := t.TempDir()
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		close(entered)
		<-release
		return []string{dest}, nil
	}
	a.askRemoteTransfer(f, path, true)
	<-entered
	a.openLooseFiles()
	close(release)
	pump(func() bool { return !a.busy })
	if entries, _ := os.ReadDir(dest); len(entries) != 0 || f.downloaded != "" || f.copyProgress != nil {
		t.Fatal("stale native chooser started a download")
	}
}
