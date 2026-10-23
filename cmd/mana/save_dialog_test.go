// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi main.go desktop.saveAs with MANA replacement guards.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/settings"
)

func TestSaveAsReplacementConfirmsAndPreservesSourceUndo(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("replacement text\n")
	target := filepath.Join(f.root, "target.txt")
	if err := os.WriteFile(target, []byte("original target\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.askDocumentSaveAs(f, d)
	p := a.filePrompt
	p.value = "target.txt"
	a.runFileAction(p)
	pump(func() bool { return !a.busy && p.overwrite != nil })
	if data, _ := os.ReadFile(target); string(data) != "original target\n" {
		t.Fatal("replacement happened before consent")
	}
	if d.Path() == target || !d.Dirty() {
		t.Fatal("preparation relocated source")
	}
	if err := tt.Click("Back to path"); err != nil {
		t.Fatal(err)
	}
	if p.overwrite != nil || !d.Dirty() {
		t.Fatal("back did not preserve source")
	}
	a.runFileAction(p)
	pump(func() bool { return !a.busy && p.overwrite != nil })
	if err := tt.Click("Replace file"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && a.filePrompt == nil })
	if d.Path() != target || d.Dirty() {
		t.Fatal("replacement did not complete relocation", a.status)
	}
	if data, _ := os.ReadFile(target); string(data) != "replacement text\n" {
		t.Fatal("wrong replacement bytes")
	}
	if data, _ := os.ReadFile(filepath.Join(f.root, "code.txt")); string(data) != "disk\n" {
		t.Fatal("replacement changed original source file")
	}
	if !d.Undo() || d.Text() != "disk\n" {
		t.Fatal("replacement cleared undo")
	}
}

func TestSaveAsReplacementRejectsChangedTargetAndOpenBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private draft\n")
	target := filepath.Join(f.root, "target.txt")
	os.WriteFile(target, []byte("target\n"), 0600)
	a.askDocumentSaveAs(f, d)
	p := a.filePrompt
	p.value = "target.txt"
	a.runFileAction(p)
	pump(func() bool { return !a.busy && p.overwrite != nil })
	os.WriteFile(target, []byte("external changed target\n"), 0600)
	if err := tt.Click("Replace file"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && p.err != "" })
	if data, _ := os.ReadFile(target); string(data) != "external changed target\n" {
		t.Fatal("replacement overwrote external change")
	}
	if !d.Dirty() || d.Text() != "private draft\n" || d.Path() == target || p.overwrite != nil {
		t.Fatal("failed replacement lost source or retained stale consent")
	}
	a.cancelFileOperation()
	a.openFile(f, target)
	pump(func() bool { return f.active != nil && f.active.Path() == target })
	opened := f.active
	opened.SetText("other private buffer\n")
	a.askDocumentSaveAs(f, d)
	p = a.filePrompt
	p.value = "target.txt"
	a.runFileAction(p)
	pump(func() bool { return !a.busy && p.err != "" })
	if !strings.Contains(p.err, "open") || !opened.Dirty() || !d.Dirty() {
		t.Fatal("open target not protected", p.err)
	}
}

func TestSaveAsNativePickerUsesOriginalDocumentAndCancelKeepsDraft(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	draft := newUntitledTest(t, a, tt)
	draft.SetText("picked draft\n")
	a.saveFile(f, draft)
	p := a.filePrompt
	tt.Frame()
	a.saveDialog = func(opts mygo.SaveDialogOptions) (string, error) {
		if filepath.Dir(opts.DefaultPath) != f.root || filepath.Base(opts.DefaultPath) != draft.Name() {
			t.Error("wrong native default", opts.DefaultPath)
		}
		return "", nil
	}
	if err := tt.Click("Browse save path…"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy })
	if a.filePrompt != p || !draft.Untitled() || !draft.Dirty() {
		t.Fatal("cancelled native picker lost draft")
	}
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(f.root, "picked.txt"), nil }
	if err := tt.Click("Browse save path…"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy && a.filePrompt == nil })
	if draft.Untitled() || draft.Dirty() {
		t.Fatal("native choice did not save draft", a.status)
	}
	if data, _ := os.ReadFile(draft.Path()); string(data) != "picked draft\n" {
		t.Fatal("native choice saved wrong bytes")
	}
}

func TestSaveAsNativePickerAllowsExplicitExternalFileAndRejectsLateResult(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private boundary\n")
	outside := filepath.Join(t.TempDir(), "outside.txt")
	a.askDocumentSaveAs(f, d)
	p := a.filePrompt
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return outside, nil }
	a.browseSavePath(p)
	pump(func() bool { return !a.busy })
	if p.err != "" || d.Path() != outside || d.Dirty() || d.Root != filepath.Dir(outside) {
		t.Fatal("explicit external choice was not saved", p.err)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "private boundary\n" {
		t.Fatal("external choice saved wrong bytes", err)
	}
	d.SetText("another private edit\n")
	a.askDocumentSaveAs(f, d)
	p = a.filePrompt
	// Cancelling the app prompt while its chooser is returning cannot reopen it.
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(f.root, "late.txt"), nil }
	a.browseSavePath(p)
	a.cancelFileOperation()
	pump(func() bool { return !a.busy })
	if a.filePrompt != nil || !d.Dirty() {
		t.Fatal("late native result restored cancelled prompt")
	}
	if _, err := os.Stat(filepath.Join(f.root, "late.txt")); !os.IsNotExist(err) {
		t.Fatal("late native result wrote a file", err)
	}
	tt.Frame()
}

func TestSaveAsExternalSurvivesSaveReopenAndRestart(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.settings.AutoSave = false
	outside := filepath.Join(t.TempDir(), "external.txt")
	d.SetText("first external save\n")
	a.askDocumentSaveAs(f, d)
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return outside, nil }
	a.browseSavePath(a.filePrompt)
	pump(func() bool { return !a.busy && a.filePrompt == nil })
	d.SetText("second external save\n")
	a.saveFile(f, d)
	pump(func() bool { return !d.Saving && !d.Dirty() })
	if data, err := os.ReadFile(outside); err != nil || string(data) != "second external save\n" {
		t.Fatal("subsequent save failed", err)
	}
	a.rememberClosedFile(f, d)
	a.discardFile(f, d)
	a.reopenClosed()
	pump(func() bool { return f.active != nil && f.active.Path() == outside })
	if f.active.Root != filepath.Dir(outside) || f.active.Text() != "second external save\n" {
		t.Fatal("external reopen failed")
	}
	f.active.SetText("PRIVATE EXTERNAL UNSAVED")
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	saved := settings.Load(a.settings.Path())
	state := saved.Sessions[f.root]
	if state == nil || len(state.Columns) == 0 || !state.Columns[0].Tabs[0].External {
		t.Fatal("external path not recorded", state)
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(a.settings.Path()), "state.json"))
	if err != nil || strings.Contains(string(data), "PRIVATE EXTERNAL") {
		t.Fatal("external text serialized", err)
	}
	f.close()
	delete(a.files, f.root)
	a.settings = saved
	restored := a.fileSpace()
	t.Cleanup(restored.close)
	a.beginFileLayout(restored)
	pump(func() bool { return restored.layout.loaded && !restored.layout.restoring })
	if len(restored.docs) != 1 || restored.active.Path() != outside || restored.active.Text() != "second external save\n" || restored.active.Root != filepath.Dir(outside) {
		t.Fatal("external layout not restored")
	}
}

func TestSaveAsNativePickerProtectsMetadataAndEditedCapability(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private\n")
	metadata := filepath.Join(t.TempDir(), ".git")
	if err := os.Mkdir(metadata, 0700); err != nil {
		t.Fatal(err)
	}
	a.askDocumentSaveAs(f, d)
	p := a.filePrompt
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(metadata, "config"), nil }
	a.browseSavePath(p)
	pump(func() bool { return !a.busy })
	if p.err == "" || !d.Dirty() {
		t.Fatal("metadata picker choice was accepted")
	}
	if _, err := os.Stat(filepath.Join(metadata, "config")); !os.IsNotExist(err) {
		t.Fatal("metadata was created", err)
	}
	// The chooser grant is for exactly one path; typing a different absolute
	// path afterwards must still pass ordinary workspace containment checks.
	p.err = ""
	p.nativePath = filepath.Join(t.TempDir(), "authorized.txt")
	p.nativeRoot = filepath.Dir(p.nativePath)
	p.nativeValue = filepath.ToSlash(p.nativePath)
	p.value = filepath.ToSlash(filepath.Join(p.nativeRoot, "not-authorized.txt"))
	a.runFileAction(p)
	pump(func() bool { return !a.busy })
	if p.err == "" {
		t.Fatal("edited path inherited native capability")
	}
}

func TestSaveAsRejectsPhysicalMetadataAlias(t *testing.T) {
	root := t.TempDir()
	metadata := filepath.Join(root, ".git")
	if err := os.Mkdir(metadata, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "innocent")
	if err := os.Symlink(metadata, alias); err != nil {
		t.Skip("directory symlink unavailable:", err)
	}
	if err := validateLocalFile(filepath.Join(alias, "config")); err == nil {
		t.Fatal("physical Git metadata alias accepted")
	}
}
