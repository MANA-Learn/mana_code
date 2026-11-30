// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi columns.go openFileIn/viewer_test.go for explicit local
// file choices, asynchronous ownership and MANA's existing write boundaries.
package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/settings"
)

func TestOpenFilesNativeMultiSelectPreservesDirtyBuffersAndExternalSave(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("original private buffer\n")
	outside := filepath.Join(t.TempDir(), "external.md")
	if err := os.WriteFile(outside, []byte("# external\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Multiple || opts.Directory || opts.DefaultPath != f.root {
			t.Error("wrong open options", opts)
		}
		return []string{d.Path(), outside}, nil
	}
	tt.Frame()
	if err := tt.Click("Files actions"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Open files…"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && !f.opening[outside] && len(f.docs) == 2 })
	if !d.Dirty() || d.Text() != "original private buffer\n" {
		t.Fatal("native open discarded existing buffer")
	}
	var opened = f.docs[0]
	for _, doc := range f.docs {
		if doc.Path() == outside {
			opened = doc
		}
	}
	if opened.Root != filepath.Dir(outside) || opened.Text() != "# external\n" {
		t.Fatal("outside read failed")
	}
	opened.SetText("# saved external\n")
	a.saveFile(f, opened)
	pump(func() bool { return !opened.Saving && !opened.Dirty() })
	if data, err := os.ReadFile(outside); err != nil || string(data) != "# saved external\n" {
		t.Fatal("outside save failed", err)
	}
	// Disk refresh must keep using the selected file's actual directory.
	if err := os.WriteFile(outside, []byte("# changed externally\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.checkDisk(f, opened, true)
	pump(func() bool { return !f.checking[opened.Primary()] && opened.Text() == "# changed externally\n" })
	if !d.Dirty() {
		t.Fatal("external refresh touched original buffer")
	}
}

func TestOpenFilesExternalImageSplitReopenAndLayout(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	d.SetText("keep text\n")
	path := filepath.Join(t.TempDir(), "external.png")
	writeImageFixture(t, path, 80, 60)
	// A prior ordinary open must fail containment, but must not permanently
	// prevent a later explicit native choice from granting access to this tab.
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && !f.activeImage.loading })
	if f.activeImage.err == "" || f.activeImage.image != nil {
		t.Fatal("ordinary image open escaped workspace")
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{path}, nil }
	a.chooseLocalFiles()
	pump(func() bool { return !a.busy && f.fileBatch == nil && f.activeImage != nil && !f.activeImage.loading })
	v := f.activeImage
	if v.image == nil || v.readRoot != filepath.Dir(path) {
		t.Fatal("external image failed", v.err)
	}
	a.splitImageRight(f, v)
	copy := f.activeImage
	if copy == v || copy.readRoot != v.readRoot || copy.image != v.image {
		t.Fatal("external split lost grant")
	}
	a.closeImageTab(f, copy)
	a.reopenClosed()
	pump(func() bool { return len(f.images) == 2 && f.activeImage != v })
	if f.activeImage.readRoot != filepath.Dir(path) {
		t.Fatal("reopen lost image grant")
	}
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	state := saved.Sessions[f.root]
	count := 0
	for _, col := range state.Columns {
		for _, tab := range col.Tabs {
			if tab.File == path && tab.External {
				count++
			}
		}
	}
	if count != 2 {
		t.Fatal("image metadata missing", count)
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.images) != 2 {
		t.Fatal("external images not restored")
	}
	for _, image := range restored.images {
		if image.readRoot != filepath.Dir(path) || image.image == nil {
			t.Fatal("restored image lost source")
		}
		a.loadImage(restored, image)
		pump(func() bool { return !image.loading })
		if image.err != "" {
			t.Fatal("external reload failed", image.err)
		}
	}
}

func TestOpenFilesRejectsMetadataDirectoryBinaryAndLateWorkspace(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	d.SetText("keep\n")
	root := t.TempDir()
	metadata := filepath.Join(root, ".git")
	os.Mkdir(metadata, 0700)
	config := filepath.Join(metadata, "config")
	os.WriteFile(config, []byte("private metadata\n"), 0600)
	bin := filepath.Join(root, "binary.dat")
	os.WriteFile(bin, []byte{0, 1, 2, 0}, 0600)
	for _, path := range []string{config, root, bin} {
		a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{path}, nil }
		a.chooseLocalFiles()
		pump(func() bool { return !a.busy && len(f.opening) == 0 })
		if len(f.docs) != 1 || len(f.images) != 0 || !d.Dirty() {
			t.Fatal("invalid file accepted", path)
		}
	}
	outside := filepath.Join(root, "ordinary.txt")
	os.WriteFile(outside, []byte("outside\n"), 0600)
	a.openFile(f, outside)
	pump(func() bool { return len(f.opening) == 0 })
	if len(f.docs) != 1 {
		t.Fatal("ordinary open bypassed workspace boundary")
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{outside}, nil }
	a.chooseLocalFiles()
	f.closed = true
	pump(func() bool { return !a.busy })
	f.closed = false
	for _, doc := range f.docs {
		if doc.Path() == outside {
			t.Fatal("late selection reopened closed workspace")
		}
	}
}

func TestOpenFilesExternalMarkdownUsesDocumentDirectory(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	root := physicalFixtureDir(t)
	path, linked := filepath.Join(root, "external.md"), filepath.Join(root, "linked.txt")
	os.WriteFile(path, []byte("# External\n\n[local](linked.txt)\n\n[escape](../secret.txt)\n\n[metadata](.git/config)\n"), 0600)
	os.WriteFile(linked, []byte("linked contents\n"), 0600)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{path}, nil }
	a.chooseLocalFiles()
	pump(func() bool { return !a.busy && f.active != nil && f.active.Path() == path })
	m := a.markdownState(f, f.active)
	m.enabled = true
	pump(func() bool { return m.preview != nil && !m.running })
	tt.Frame()
	if _, ok := tt.Find("Open link linked.txt"); !ok {
		t.Fatal("external Markdown local link lost its directory")
	}
	if _, ok := tt.Find("Open link ../secret.txt"); ok {
		t.Fatal("preview escaped explicit directory")
	}
	if _, ok := tt.Find("Open link .git/config"); ok {
		t.Fatal("preview exposed metadata")
	}
	if err := tt.Click("Open link linked.txt"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.active != nil && f.active.Path() == linked })
	if f.active.Root != root || f.active.Text() != "linked contents\n" {
		t.Fatal("local Markdown link did not retain its directory")
	}
}
