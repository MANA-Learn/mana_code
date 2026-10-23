// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi filedrop.go dropFiles and columns.go openFileIn: local
// files in a remote project retain their local IO and are never uploaded.
package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func TestRemoteEditorLocalHunkStagesLocalRepositoryWhileSSHOffline(t *testing.T) {
	h := sshtest.Start(t)
	a, local, original, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	if _, err := workspace.Git(local.root, "reset", "--hard", "HEAD"); err != nil {
		t.Fatal(err)
	}
	a.project, a.selected, a.scmVisible = h.Dir, nil, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	a.openFileBatch(f, []string{original.Path()}, nil, 0, 0)
	pump(func() bool { return f.fileBatch == nil && len(f.docs) == 1 })
	d := f.docs[0]
	h.Conn.Disconnect()
	d.SetText("staged local buffer\n")
	tt.Frame()
	pump(func() bool { _, hs, version := d.Changes(); return version == d.Version() && len(hs) == 1 })
	_, hs, _ := d.Changes()
	if !a.editorStageAllowed(f, d) {
		t.Fatal("local hunk staging depends on remote connection")
	}
	a.stageEditorChange(f, d, hs[0])
	pump(func() bool { return !a.busy })
	if f.editorStagePreview != nil {
		a.confirmEditorStage(f, f.editorStagePreview)
		pump(func() bool { return !a.busy })
	}
	index, err := workspace.Git(local.root, "show", ":code.txt")
	if err != nil || string(index) != "staged local buffer\n" {
		t.Fatal("staging used the remote repository", string(index), err, a.status)
	}
	disk, _ := os.ReadFile(original.Path())
	if string(disk) != "base\n" || !d.Dirty() || d.ReadOnly() || f.sourceControl().repo != nil || f.sourceControl().hasIndexUndo {
		t.Fatal("local staging changed disk/buffer or polluted remote SCM", a.status)
	}
	if !a.sourceIndexManager().HasUndo(local.sourceControl().repo) {
		t.Fatal("local stage lost index recovery record")
	}
}

func TestRemoteEditorLocalDropSavesWatchesAndSaveAsWhileOffline(t *testing.T) {
	h := sshtest.Start(t)
	a, _, original, tt, pump := keyEditor(t)
	original.SetText("private source project")
	a.project, a.selected, a.scmVisible = h.Dir, nil, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	f.nextColumn = 1
	f.columns = []*fileColumn{{id: 1, weight: 1}}
	path := filepath.Join(t.TempDir(), "local-note.md")
	os.WriteFile(path, []byte("# local disk\n"), 0600)
	tt.Frame()
	nativeFileDrop(t, tt, "Editor column 1", path)
	pump(func() bool { return f.fileBatch == nil && len(f.docs) == 1 })
	d := f.docs[0]
	if d.Path() != path || d.Root != filepath.Dir(path) || d.Text() != "# local disk\n" || f.copyProgress != nil || len(a.terminalTransfers) != 0 {
		t.Fatal("local editor drop was uploaded or has the wrong IO root", a.status)
	}
	remotePath := remote.Path(h.Conn.Host, remoteRaw(h.Dir)+"/local-note.md")
	if _, err := vfs.Lstat(remotePath); !os.IsNotExist(err) {
		t.Fatal("editor drop created a remote file", err)
	}
	h.Conn.Disconnect()
	a.settings.AutoSave = true
	d.SetText("# auto saved offline\n")
	a.autoSaveDoc(f, d)
	pump(func() bool { return !d.Saving && !d.Dirty() })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "# auto saved offline\n" {
		t.Fatal("local autosave depended on SSH", err, a.status)
	}
	a.settings.AutoSave = false
	os.WriteFile(path, []byte("# disk changed while SSH offline\n"), 0600)
	pump(func() bool { return d.Text() == "# disk changed while SSH offline\n" && !f.checking[d] })
	if !original.Dirty() || original.Text() != "private source project" {
		t.Fatal("local watcher changed another project buffer")
	}
	d.SetText("# saved as offline\n")
	a.showDocument(f, d)
	a.askFileAction(f, "Save as", d.Path())
	target := filepath.Join(t.TempDir(), "saved-as.md")
	a.saveDialog = func(opts mygo.SaveDialogOptions) (string, error) {
		if opts.DefaultPath != path {
			t.Error("local Save As used remote default", opts.DefaultPath)
		}
		return target, nil
	}
	a.browseSavePath(a.filePrompt)
	pump(func() bool { return !a.busy && a.filePrompt == nil })
	data, err = os.ReadFile(target)
	if err != nil || string(data) != "# saved as offline\n" || d.Path() != target || d.Root != filepath.Dir(target) || d.Dirty() {
		t.Fatal("local Save As used remote scope", err, a.status)
	}
}

func TestRemoteEditorLocalPickerImageSplitReopenAndLayout(t *testing.T) {
	h := sshtest.Start(t)
	a, _, _, tt, pump := keyEditor(t)
	a.project, a.selected, a.scmVisible = h.Dir, nil, false
	f := a.fileSpace()
	t.Cleanup(f.close)
	dir := t.TempDir()
	textPath, imagePath := filepath.Join(dir, "local.txt"), filepath.Join(dir, "local.png")
	os.WriteFile(textPath, []byte("local original\n"), 0600)
	writeImageFixture(t, imagePath, 40, 20)
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !filepath.IsAbs(opts.DefaultPath) || remote.Is(opts.DefaultPath) || !opts.Multiple {
			t.Error("local picker inherited remote root", opts)
		}
		return []string{textPath, imagePath}, nil
	}
	tt.Frame()
	if !a.runCommand("file.open") {
		t.Fatal("local file picker unavailable in remote workspace")
	}
	pump(func() bool { return !a.busy && f.fileBatch == nil && len(f.docs) == 1 && len(f.images) == 1 })
	d := f.docs[0]
	a.showDocument(f, d)
	a.splitFileRight()
	tt.Frame()
	if f.active == d || !f.active.SameBuffer(d) || f.active.Root != dir {
		t.Fatal("mixed-host split did not share local buffer")
	}
	v := f.images[0]
	a.selectImage(f, v)
	a.closeImageTab(f, v)
	a.reopenClosed()
	pump(func() bool { return f.reopening == nil && len(f.images) == 1 && !f.images[0].loading })
	if f.images[0].readRoot != dir || f.images[0].image == nil {
		t.Fatal("image reopen tried remote IO", a.status)
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	state := saved.Sessions[f.root]
	for _, column := range state.Columns {
		for _, tab := range column.Tabs {
			if !tab.External || remote.Is(tab.File) || !filepath.IsAbs(tab.File) {
				t.Fatal("local mixed-host tab lost explicit local marker", tab)
			}
		}
	}
	f.close()
	delete(a.files, h.Dir)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if restored.layout.failed || len(restored.docs) != 1 || len(restored.images) != 1 || len(restored.columns) != 2 || restored.docs[0].Root != dir || restored.images[0].readRoot != dir {
		t.Fatal("mixed-host layout used remote paths or lost views", a.status)
	}
}
