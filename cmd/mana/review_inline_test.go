package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewSessionFileCommentUsesEditorInsteadOfHiddenDiff(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	s := a.addSession(&workspace.Session{ID: "editor-review", Name: "Editor", Dir: root, Project: root})
	s.reviewModel = review.Build([]review.Input{{Path: "code.txt", Old: "base\n", New: "disk\n", OldExists: true, NewExists: true}}, false, nil)
	a.scmVisible = false
	a.showFiles = true
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("first\nactual editor line\nlast\n")
	d.SelectKeepFocus(6, 25)
	tt.Frame()
	if e := tt.Click("Comment"); e != nil {
		t.Fatal(e)
	}
	n := a.reviewSpace(root).draft
	if n == nil || n.Layer != "Working" || n.From != 1 || len(n.Lines) != 1 || n.Lines[0] != "actual editor line" {
		t.Fatal("hidden session diff replaced editor selection", n)
	}
}

func TestReviewCommentNextPreviousNavigateEditorPaths(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	if e := os.WriteFile(filepath.Join(root, "z.txt"), []byte("second\n"), 0644); e != nil {
		t.Fatal(e)
	}
	a, f, _, pump := commitHarness(t, root)
	first := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "first", Path: "code.txt", Layer: "Working", From: 0, To: 1, Lines: []string{"disk"}, Snippet: []string{"disk"}, Text: "first note"}}
	second := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "second", Path: "z.txt", Layer: "Working", From: 0, To: 1, Lines: []string{"second"}, Snippet: []string{"second"}, Text: "second note"}}
	if e := a.keepReview(root, []*reviewnote.Note{second, first}); e != nil {
		t.Fatal(e)
	}
	a.stepReviewComment(1)
	pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == "code.txt" })
	a.stepReviewComment(1)
	pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == "z.txt" })
	a.stepReviewComment(1)
	pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == "code.txt" })
	a.stepReviewComment(-1)
	pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == "z.txt" })
}

func TestReviewImmutableReferencesAndLayerSpecificInlineCards(t *testing.T) {
	root := t.TempDir()
	_, _, head := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	note := func(id, layer, text, line string, staged, old bool) *reviewnote.Note {
		return &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: id, Path: "code.txt", Layer: layer, Staged: staged, OldSide: old, From: 0, To: 1, Diff: true, Lines: []string{line}, Snippet: []string{line}, Text: text}}
	}
	staged := note("staged", workspace.StagedView, "staged-only note", "index", true, false)
	removed := note("removed", workspace.UnstagedView, "removed-only note", "index", false, true)
	history := note("history", "Commit", "historical note", "base", false, false)
	history.Commit = head
	if e := a.keepReview(root, []*reviewnote.Note{staged, removed, history}); e != nil {
		t.Fatal(e)
	}
	for _, n := range []*reviewnote.Note{staged, removed, history} {
		a.goToReviewNote(root, n)
		pump(func() bool {
			return !a.busy && scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil && scmDisplayed(a, f).review.reviewRevealID == "" && tt.HasText(n.Text)
		})
		for _, other := range []*reviewnote.Note{staged, removed, history} {
			if other != n && tt.HasText(other.Text) {
				t.Fatalf("comment leaked into another comparison %s/%s; status=%q modal=%q group=%v label=%q", n.ID, other.ID, a.status, a.reviewRoot, f.scm.choice.group, scmDisplayed(a, f).review.reviewLabel)
			}
		}
		if out := os.Getenv("MANA_INLINE_REVIEW_SHOT"); out != "" && n == staged {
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
	}
	if data, e := os.ReadFile(filepath.Join(root, "code.txt")); e != nil || string(data) != "disk\n" {
		t.Fatal("review navigation wrote working file", e)
	}
}

func TestReviewAnchorsMoveWithDiffAndKeepOutdatedSnippet(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "moving", Path: "code.txt", Layer: workspace.UnstagedView, From: 0, To: 1, Lines: []string{"disk"}, Snippet: []string{"+disk"}, Diff: true, Text: "anchored feedback"}}
	if e := a.keepReview(root, []*reviewnote.Note{n}); e != nil {
		t.Fatal(e)
	}
	if e := tt.Click("Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	g := f.sourceControl()
	r := a.reviewSpace(root)
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil && reviewAnchorsReady(scmDisplayed(a, f).review, r) && tt.HasText(n.Text)
	})
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("new first\ndisk\n"), 0644); e != nil {
		t.Fatal(e)
	}
	g.stale = true
	tt.Frame()
	pump(func() bool {
		return !g.running && !scmDisplayed(a, f).reviewRunning && r.notes[0].From == 1 && tt.HasText(n.Text)
	})
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("replacement\n"), 0644); e != nil {
		t.Fatal(e)
	}
	g.stale = true
	tt.Frame()
	pump(func() bool {
		return !g.running && !scmDisplayed(a, f).reviewRunning && r.notes[0].Outdated && tt.HasText("outdated") && tt.HasText("+disk")
	})
}

func TestReviewNavigationRevealsOnlyItsFoldedContext(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	var b strings.Builder
	for i := range 140 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	original := b.String()
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte(original), 0644); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"add", "code.txt"}, {"commit", "-m", "long file"}} {
		if _, e := workspace.Git(root, args...); e != nil {
			t.Fatal(e)
		}
	}
	changed := strings.Replace(original, "line 5\n", "changed 5\n", 1)
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte(changed), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "add", "code.txt"); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "folded", Path: "code.txt", Layer: workspace.StagedView, Staged: true, From: 80, To: 81, Lines: []string{"line 80"}, Snippet: []string{"line 80"}, Text: "folded feedback"}}
	if e := a.keepReview(root, []*reviewnote.Note{n}); e != nil {
		t.Fatal(e)
	}
	a.goToReviewNote(root, n)
	pump(func() bool {
		return !a.busy && scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil && scmDisplayed(a, f).review.reviewRevealID == "" && tt.HasText(n.Text)
	})
	opened := 0
	for _, v := range scmDisplayed(a, f).review.reviewOpen {
		if v {
			opened++
		}
	}
	if opened != 1 {
		t.Fatal("navigation expanded unrelated folds", opened)
	}
}

func TestReviewEditorMarkersFollowUnsavedTextAndOpenDraft(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	a.scmVisible = false
	a.showFiles = true
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	original := "one\nanchored editor line\nend\n"
	d.SetText(original)
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "editor-hint", Path: "code.txt", Layer: "Working", From: 1, To: 2, Lines: []string{"anchored editor line"}, Snippet: []string{"anchored editor line"}, Text: "editor feedback"}}
	if e := a.keepReview(root, []*reviewnote.Note{n}); e != nil {
		t.Fatal(e)
	}
	r := a.reviewSpace(root)
	tt.Frame()
	pump(func() bool { _, ok := tt.Find("Review comment marker editor-hint"); return ok })
	before, _ := tt.Find("Review comment marker editor-hint")
	if e := tt.Click("Review comment marker editor-hint"); e != nil {
		t.Fatal(e)
	}
	if r.draft == nil || r.draft.ID != n.ID || r.text != n.Text {
		t.Fatal("editor marker did not open its comment")
	}
	if e := tt.Click("Cancel review draft"); e != nil {
		t.Fatal(e)
	}
	if e := tt.Click("Close review comments"); e != nil {
		t.Fatal(e)
	}
	d.SetText("new first\n" + original)
	tt.Frame()
	pump(func() bool { _, ok := tt.Find("Review comment marker editor-hint"); return r.notes[0].From == 2 && ok })
	after, _ := tt.Find("Review comment marker editor-hint")
	if after.Y <= before.Y {
		t.Fatal("marker did not move with buffer", before, after)
	}
	d.SetText("no anchor here\n")
	tt.Frame()
	pump(func() bool { return r.notes[0].Outdated && !r.documents[d.Path()].running })
	if _, ok := tt.Find("Review comment marker editor-hint"); ok {
		t.Fatal("outdated marker attached to unrelated line")
	}
	if e := tt.RightClick("Editor code.txt"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ChooseMenuItem("Add Review Comment"); e != nil {
		t.Fatal(e)
	}
	if r.draft == nil || r.draft.Layer != "Working" {
		t.Fatal("native editor menu lost comment action")
	}
	if !d.Dirty() || d.Text() != "no anchor here\n" {
		t.Fatal("comment markers changed the unsaved document")
	}
}

func TestReviewDiffShiftRangeCopiesAndCommentsMixedLines(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("first\nold second\nthird\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "add", "code.txt"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("first\nnew second\nthird\n"), 0644); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	if e := tt.Click("Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	if e := tt.Click("Select review new line code.txt:1 [Unstaged]"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ClickWith(ui.Shift, "Select review new line code.txt:3 [Unstaged]"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if e := tt.RightClick("new second"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ChooseMenuItem("Copy Code Excerpt"); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"code.txt:1-3", " first", "-old second", "+new second", " third"} {
		if !strings.Contains(tt.Clipboard(), want) {
			t.Fatal("range excerpt lost data", want, tt.Clipboard())
		}
	}
	if len(a.reviewSpace(root).notes) != 0 {
		t.Fatal("copy excerpt persisted an empty comment")
	}
	if e := tt.RightClick("new second"); e != nil {
		t.Fatal(e)
	}
	if e := tt.ChooseMenuItem("Add Review Comment"); e != nil {
		t.Fatal(e)
	}
	r := a.reviewSpace(root)
	if r.draft == nil || r.draft.From != 0 || r.draft.To != 3 || r.draft.OldSide || r.draft.Layer != workspace.UnstagedView {
		t.Fatal("wrong selected range context", r.draft)
	}
	if e := tt.Click("Cancel review draft"); e != nil {
		t.Fatal(e)
	}
	if e := tt.Click("Close review comments"); e != nil {
		t.Fatal(e)
	}
	if e := tt.Click("Select review new line code.txt:1 [Unstaged]"); e != nil {
		t.Fatal(e)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Frame()
	if !strings.Contains(tt.Clipboard(), "code.txt:1-2") || !strings.Contains(tt.Clipboard(), "+new second") {
		t.Fatal("keyboard review range copy failed", tt.Clipboard())
	}
	tt.Key(0, ui.KeyC)
	tt.Frame()
	if r.draft == nil || r.draft.From != 0 || r.draft.To != 2 {
		t.Fatal("C did not comment on keyboard range", r.draft)
	}
}
