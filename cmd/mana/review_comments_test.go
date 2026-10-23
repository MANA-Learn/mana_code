package main

import (
	"image/png"
	"mana/internal/mayoi/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewDiffCommentsPersistCopyClearAndWorkspaceIsolation(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	click("Changes: code.txt")
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	if e := tt.RightClick("disk"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ChooseMenuItem("Add Review Comment"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	r := a.reviewSpace(root)
	if r.draft == nil || r.draft.Path != "code.txt" || r.draft.OldSide {
		t.Fatal("line context not captured")
	}
	click("Review comment text")
	tt.Type("请解释这个改动，并补充边界处理。")
	tt.Frame()
	click("Save review comment")
	if len(r.notes) != 1 || r.draft != nil {
		t.Fatal("comment was not saved")
	}
	loaded := settings.Load(filepath.Join(a.store.Root, "settings.json"))
	if e := loaded.ReadState(); e != nil {
		t.Fatal(e)
	}
	if s := loaded.Sessions[root]; s == nil || len(s.Review) != 1 || s.Review[0].Text != r.notes[0].Text {
		t.Fatal("comment not persisted")
	}
	click("Copy review comments")
	pump(func() bool { return !a.busy })
	for _, want := range []string{"code.txt:1", "+disk", "请解释这个改动"} {
		if !strings.Contains(tt.Clipboard(), want) {
			t.Fatal("review message missing", want, tt.Clipboard())
		}
	}
	click("Paste review to terminal")
	pump(func() bool { return !a.busy })
	if len(r.notes) != 1 || !strings.Contains(a.status, "comments kept") {
		t.Fatal("no-terminal fallback dropped comments", a.status)
	}
	if out := os.Getenv("MANA_REVIEW_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
	click("Clear review comments")
	if len(r.notes) != 0 {
		t.Fatal("clear failed")
	}
	click("Undo clear comments")
	if len(r.notes) != 1 {
		t.Fatal("clear undo failed")
	}
	click("Delete comment")
	if len(r.notes) != 0 {
		t.Fatal("delete failed")
	}
	click("Undo clear comments")
	if len(r.notes) != 1 {
		t.Fatal("delete recovery failed")
	}
	click("Close review comments")
	other := t.TempDir()
	scmFixture(t, other)
	a.activateFolder(other, true)
	a.openSCM()
	tt.Frame()
	f2 := a.fileSpace()
	t.Cleanup(f2.close)
	pump(func() bool { return f2.scm != nil && !f2.scm.running && f2.scm.status != nil })
	click("Review comments")
	if len(a.reviewSpace(other).notes) != 0 || tt.HasText("请解释这个改动") {
		t.Fatal("review comments leaked across workspaces")
	}
	if len(r.notes) != 1 {
		t.Fatal("switching erased original comments")
	}
}

func TestReviewEditorSelectionRelocatesAndClearRecentKeepsUnsentNotes(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	a.scmVisible = false
	a.showFiles = true
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	original := "one\ncode to review\nend\n"
	d.SetText(original)
	d.SelectKeepFocus(4, 19)
	tt.Frame()
	if e := tt.Click("Comment"); e != nil {
		t.Fatal(e)
	}
	r := a.reviewSpace(root)
	if r.draft == nil || r.draft.From != 1 || r.draft.To != 2 {
		t.Fatal("selection ending at next line start was not bounded", r.draft)
	}
	if e := tt.Click("Review comment text"); e != nil {
		t.Fatal(e)
	}
	tt.Type("修改这里")
	tt.Frame()
	if e := tt.Click("Save review comment"); e != nil {
		t.Fatal(e)
	}
	d.SetText("preface\n" + original)
	if e := tt.Click("Copy review comments"); e != nil {
		t.Fatal(e)
	}
	// Relocation may finish before the copy worker. It must not count as
	// a user editing the comments and discard an otherwise valid copy.
	r.gen++
	pump(func() bool { return !a.busy })
	if !strings.Contains(tt.Clipboard(), "code.txt:3") || !strings.Contains(tt.Clipboard(), "修改这里") {
		t.Fatal("note did not follow unsaved buffer", tt.Clipboard())
	}
	a.clearRecent()
	loaded := settings.Load(filepath.Join(a.store.Root, "settings.json"))
	if e := loaded.ReadState(); e != nil {
		t.Fatal(e)
	}
	if len(loaded.Recent) != 0 || loaded.Sessions[root] == nil || len(loaded.Sessions[root].Review) != 1 {
		t.Fatal("clearing recent history deleted unsent comments")
	}
	if !d.Dirty() || d.Text() != "preface\n"+original {
		t.Fatal("comment flow replaced unsaved buffer")
	}
	// Invalid state must remain available for repair; a failed save keeps draft.
	state := filepath.Join(a.store.Root, "state.json")
	if e := os.WriteFile(state, []byte("{ broken"), 0600); e != nil {
		t.Fatal(e)
	}
	a.startReviewDraft(root, r.notes[0])
	r.text = "new comment"
	a.saveReviewDraft(root)
	if r.draft == nil || r.notes[0].Text != "修改这里" {
		t.Fatal("failed state save lost original comment or draft")
	}
	if data, e := os.ReadFile(state); e != nil || string(data) != "{ broken" {
		t.Fatal("invalid state overwritten", e)
	}
}
