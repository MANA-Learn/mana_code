// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi windows_test.go TestBlankWindow and columns.go newFile cases
// to MANA's projectless document owner and existing save/close protections.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/settings"
)

func TestLooseFilesNewSaveAndHiddenDirtyBuffersStayOwned(t *testing.T) {
	a, source, original, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	original.SetText("private project buffer\n")
	a.openLooseFiles()
	tt.Frame()
	d := newUntitledTest(t, a, tt)
	f := a.fileSpace()
	if !f.loose || a.project != "" || f.tree.Root != "" || len(a.projects) == 0 && source.root == "" {
		t.Fatal("loose owner became a folder")
	}
	d.SetText("private loose draft\n")
	a.saveFile(f, d)
	tt.Frame()
	if _, ok := tt.Find("Workspace-relative path"); ok {
		t.Fatal("loose save exposed a fake workspace path")
	}
	target := filepath.Join(t.TempDir(), "loose.txt")
	a.saveDialog = func(opts mygo.SaveDialogOptions) (string, error) {
		if strings.ContainsRune(opts.DefaultPath, 0) || !filepath.IsAbs(opts.DefaultPath) {
			t.Error("invalid picker default", opts.DefaultPath)
		}
		return target, nil
	}
	a.browseSavePath(a.filePrompt)
	pump(func() bool { return !a.busy && a.filePrompt == nil })
	if d.Path() != target || d.Root != filepath.Dir(target) || d.Dirty() {
		t.Fatal("loose save failed", a.status)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "private loose draft\n" {
		t.Fatal("wrong loose file bytes", err)
	}
	d.SetText("hidden private loose edit\n")
	a.showProject(source.root)
	tt.Frame()
	if !a.anyDirty() || f.closed || d.Text() != "hidden private loose edit\n" || original.Text() != "private project buffer\n" {
		t.Fatal("project switch lost loose or project buffer")
	}
	a.openLooseFiles()
	tt.Frame()
	if a.fileSpace() != f || f.active != d {
		t.Fatal("loose owner not recovered")
	}
	for _, text := range tt.Texts() {
		if strings.ContainsRune(text, 0) {
			t.Fatal("metadata identity leaked into UI")
		}
	}
}

func TestLooseFilesOpenSplitRestartAndQuickIndexOnlyOwnedPaths(t *testing.T) {
	a, _, _, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	root := t.TempDir()
	path, imagePath := filepath.Join(root, "note.md"), filepath.Join(root, "art.png")
	os.WriteFile(path, []byte("# loose disk\n"), 0600)
	writeImageFixture(t, imagePath, 80, 40)
	a.openLooseFiles()
	tt.Frame()
	f := a.fileSpace()
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if strings.ContainsRune(opts.DefaultPath, 0) {
			t.Error("logical identity passed to picker")
		}
		return []string{path, imagePath}, nil
	}
	a.chooseLocalFiles()
	pump(func() bool { return !a.busy && f.fileBatch == nil && len(f.docs) == 1 && len(f.images) == 1 })
	a.showDocument(f, f.docs[0])
	a.splitFileRight()
	tt.Frame()
	copy := f.active
	copy.SetText("PRIVATE LOOSE UNSAVED")
	a.openQuick()
	if f.indexing || !slices.Contains(f.index, path) || !slices.Contains(f.index, imagePath) || len(f.index) != 2 {
		t.Fatal("quick index scanned a folder", f.index)
	}
	a.closeQuick()
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	state, err := os.ReadFile(filepath.Join(filepath.Dir(a.settings.Path()), "state.json"))
	if err != nil || strings.Contains(string(state), "PRIVATE LOOSE") {
		t.Fatal("loose text leaked into state", err)
	}
	saved := settings.Load(a.settings.Path())
	if slices.Contains(a.projects, looseWorkspaceID) {
		t.Fatal("logical owner added to projects")
	}
	f.close()
	delete(a.files, looseWorkspaceID)
	a.settings = saved
	a.openLooseFiles()
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.docs) != 1 || len(restored.images) != 1 || len(restored.columns) != 2 || restored.docs[0].Text() != "# loose disk\n" {
		t.Fatal("loose metadata not restored", a.status)
	}
	if !restored.columns[0].tabs[0].SameBuffer(restored.columns[1].tabs[0]) {
		t.Fatal("restored loose views do not share buffer")
	}
}

func TestLooseFilesAvoidsFolderIOAndNativeCancelPreservesDraft(t *testing.T) {
	a, _, _, tt, pump := keyEditor(t)
	a.openLooseFiles()
	tt.Frame()
	d := newUntitledTest(t, a, tt)
	d.SetText("cancelled loose draft\n")
	f := a.fileSpace()
	a.openQuick()
	a.closeQuick()
	f.search.options.Query = "not a folder"
	a.scheduleSearch(f)
	tt.Frame()
	if f.tree.Loaded("") || f.indexing || f.search.running || f.gitMetadata != nil {
		t.Fatal("empty document owner scanned a directory")
	}
	a.saveFile(f, d)
	p := a.filePrompt
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return "", nil }
	a.browseSavePath(p)
	pump(func() bool { return !a.busy })
	a.cancelFileOperation()
	if !d.Untitled() || !d.Dirty() || d.Text() != "cancelled loose draft\n" {
		t.Fatal("cancelled save lost loose draft")
	}
	a.askFileAction(f, "New folder", "")
	p = a.filePrompt
	p.value = "must-not-create"
	a.runFileAction(p)
	if p.err == "" {
		t.Fatal("folder IO was allowed without a folder")
	}
	a.cancelFileOperation()
}
