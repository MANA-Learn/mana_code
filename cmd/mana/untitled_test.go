// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi columns.go newFile/saving.go flows for scoped MANA IO.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestUntitledRemoteFirstSaveUsesOriginalWorkspace(t *testing.T) {
	h := sshtest.Start(t)
	_, raw, _ := remote.Split(h.Dir)
	if _, err := h.Conn.Run(nil, `cd "$1" && git init`, raw); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, h.Dir)
	t.Cleanup(func() {
		for _, host := range a.sshHosts {
			host.unsubscribe()
		}
	})
	a.scmVisible, a.showFiles = false, true
	a.settings.AutoSave = false
	d := newUntitledTest(t, a, tt)
	d.SetText("remote scratch α\n")
	tt.Frame()
	a.saveFile(f, d)
	saveUntitledPrompt(t, a, tt, "remote-scratch.txt")
	pump(func() bool { return !a.busy && !d.Untitled() && a.filePrompt == nil })
	if !remote.Within(h.Dir, d.Path()) || d.Dirty() {
		t.Fatal("remote first save changed ownership")
	}
	if data, err := vfs.ReadFile(d.Path()); err != nil || string(data) != "remote scratch α\n" {
		t.Fatal("remote first save lost text", err)
	}
}

func newUntitledTest(t *testing.T, a *application, tt *ui.Tester) *editor.Document {
	t.Helper()
	if !a.runCommand("file.new") {
		t.Fatal("new file unavailable")
	}
	tt.Frame()
	_, d := a.activeDocument()
	if d == nil || !d.Untitled() {
		t.Fatal("new file did not create untitled")
	}
	return d
}
func saveUntitledPrompt(t *testing.T, a *application, tt *ui.Tester, value string) {
	t.Helper()
	tt.Frame()
	if a.filePrompt == nil || a.filePrompt.action != "Save as" {
		t.Fatal("save-as prompt missing")
	}
	if err := tt.Click("Workspace-relative path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(value)
	if err := tt.Click("Confirm Save as"); err != nil {
		t.Fatal(err)
	}
}

func TestUntitledUniqueSharedViewAndFirstSaveKeepUndo(t *testing.T) {
	a, f, old, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	first := newUntitledTest(t, a, tt)
	tt.Type("scratch α")
	second := newUntitledTest(t, a, tt)
	if first.Name() == second.Name() || first.Key() == second.Key() || first.SameBuffer(second) || first.Path() != "" || !first.Dirty() || second.Dirty() {
		t.Fatal("untitled identities/buffers are not independent")
	}
	a.showDocument(f, first)
	a.splitFileRight()
	tt.Frame()
	copy := f.active
	if copy == first || !copy.SameBuffer(first) || copy.Name() != first.Name() {
		t.Fatal("split did not share untitled buffer")
	}
	copy.SetText("shared scratch\n")
	tt.Frame()
	a.checkDisk(f, copy, false)
	a.autoSaveDoc(f, copy)
	if copy.Conflict || copy.Missing || a.filePrompt != nil || copy.ChangeRepository() != "" {
		t.Fatal("untitled entered disk/Git/automatic-save flow")
	}
	a.showDocument(f, second)
	a.saveFile(f, first)
	if a.filePrompt == nil || a.filePrompt.doc != first {
		t.Fatal("background save targeted active buffer")
	}
	saveUntitledPrompt(t, a, tt, "scratch.txt")
	pump(func() bool {
		return !a.busy && first.Path() == filepath.Join(f.root, "scratch.txt") && a.filePrompt == nil
	})
	if first.Untitled() || copy.Untitled() || first.Dirty() || copy.Name() != "scratch.txt" || old.Text() != "disk\n" || !second.Untitled() {
		t.Fatal("first save lost identity/other buffers")
	}
	if data, err := os.ReadFile(first.Path()); err != nil || string(data) != "shared scratch\n" {
		t.Fatal("first save wrote wrong bytes", err)
	}
	if !copy.Undo() || first.Text() != "scratch α" {
		t.Fatal("first save cleared shared undo", first.Text())
	}
}

func TestUntitledSaveAllSerializesPromptsAndCancelKeepsRemainingDraft(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	first := newUntitledTest(t, a, tt)
	first.SetText("first draft\n")
	second := newUntitledTest(t, a, tt)
	second.SetText("second draft\n")
	tt.Frame()
	if !a.runCommand("file.saveAll") {
		t.Fatal("save all unavailable")
	}
	if a.filePrompt == nil || a.filePrompt.doc != first {
		t.Fatal("save all did not start with first draft")
	}
	saveUntitledPrompt(t, a, tt, "first.txt")
	pump(func() bool { return !a.busy && a.filePrompt != nil && a.filePrompt.doc == second })
	if err := tt.Click("Cancel file operation"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.untitledSaves) != 0 || !second.Dirty() || !second.Untitled() || first.Dirty() {
		t.Fatal("cancel lost queued draft or continued prompts")
	}
	if _, err := os.Stat(filepath.Join(f.root, second.Name())); !os.IsNotExist(err) {
		t.Fatal("draft was materialized before choosing path", err)
	}
	a.runCommand("file.saveAll")
	if a.filePrompt == nil || a.filePrompt.doc != second {
		t.Fatal("retry did not target remaining draft")
	}
	saveUntitledPrompt(t, a, tt, "second.txt")
	pump(func() bool { return !a.busy && a.filePrompt == nil && len(a.untitledSaves) == 0 })
	if data, err := os.ReadFile(filepath.Join(f.root, "second.txt")); err != nil || string(data) != "second draft\n" {
		t.Fatal("retry saved wrong draft", err)
	}
}

func TestUntitledDirtyCloseRequiresPathAndDoesNotRememberText(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d := newUntitledTest(t, a, tt)
	d.SetText("PRIVATE UNSAVED DRAFT\n")
	tt.Frame()
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	state, err := os.ReadFile(filepath.Join(filepath.Dir(a.settings.Path()), "state.json"))
	if err != nil || bytes.Contains(state, []byte("PRIVATE UNSAVED DRAFT")) {
		t.Fatal("draft text leaked into layout metadata", err)
	}
	a.runCommand("file.close")
	tt.Frame()
	if f.pendingClose != d {
		t.Fatal("dirty draft closed without confirmation")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if a.filePrompt == nil || a.filePrompt.doc != d {
		t.Fatal("close save did not ask for path")
	}
	if err := tt.Click("Cancel file operation"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.ViewClosed() || !d.Dirty() {
		t.Fatal("cancel discarded draft")
	}
	if err := tt.Click("Discard buffer"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.ViewClosed() })
	for _, closed := range f.closedTabs {
		if closed.tab.File == "" {
			t.Fatal("untitled draft added to reopen metadata")
		}
	}
}

func TestUntitledScopeSaveCancelAndRetryPreserveWorkspace(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	first := newUntitledTest(t, a, tt)
	first.SetText("scope first\n")
	second := newUntitledTest(t, a, tt)
	second.SetText("scope second\n")
	tt.Frame()
	a.requestScopeClose(false)
	p := a.scopeClose
	if p == nil {
		t.Fatal("scope close prompt missing")
	}
	a.saveScopeAndClose(p)
	tt.Frame()
	if f.closed || a.filePrompt == nil || !p.saving {
		t.Fatal("scope close did not wait for draft path")
	}
	saveUntitledPrompt(t, a, tt, "scope-first.txt")
	pump(func() bool { return !a.busy && a.filePrompt != nil && a.filePrompt.doc == second })
	if err := tt.Click("Cancel file operation"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.closed || p.saving || !second.Dirty() || first.Dirty() {
		t.Fatal("cancelled scope save lost workspace")
	}
	a.saveScopeAndClose(p)
	tt.Frame()
	saveUntitledPrompt(t, a, tt, "scope-second.txt")
	pump(func() bool { return f.closed && !a.busy })
	for _, file := range []struct{ name, text string }{{"scope-first.txt", "scope first\n"}, {"scope-second.txt", "scope second\n"}} {
		data, err := os.ReadFile(filepath.Join(f.root, file.name))
		if err != nil || string(data) != file.text {
			t.Fatal("scope close did not preserve draft", file.name, err)
		}
	}
}
