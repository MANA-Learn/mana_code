// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi scm.go openChange and diffview.go changesTab/showChanges.
package main

import (
	"bytes"
	"image/png"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"os"
	"path/filepath"
	"testing"
)

// UI assertions follow the displayed comparison, whether a retained editor
// tab or the legacy standalone review used by explicit lower-level fixtures.
func scmDisplayed(a *application, f *fileWorkspace) *scmState {
	if a.fileSpace() == f {
		if tab := a.activeDiffTab(); tab != nil {
			return tab.state
		}
	}
	return f.sourceControl()
}

func scmShownInput(a *application, f *fileWorkspace, layer string) (review.Input, bool) {
	if view := scmDisplayed(a, f).review; view != nil {
		for _, input := range view.reviewInputs {
			if input.Layer == layer {
				return input, true
			}
		}
	}
	return review.Input{}, false
}

func TestSCMFileRowsReuseChangesAndRevealExactIndexLayer(t *testing.T) {
	t.Run("local", func(t *testing.T) { checkSCMFileLayers(t, t.TempDir()) })
	t.Run("ssh", func(t *testing.T) { checkSCMFileLayers(t, sshtest.Start(t).Dir) })
}

func checkSCMFileLayers(t *testing.T, root string) {
	t.Helper()
	repo, _, _ := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	index, err := vfs.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	var retained *diffTab
	for _, choice := range []struct{ label, layer string }{{"Staged Changes: code.txt", "Staged"}, {"Changes: code.txt", "Unstaged"}, {"Staged Changes: code.txt", "Staged"}} {
		if err := tt.Click(choice.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		pump(func() bool {
			tab := a.activeDiffTab()
			return tab != nil && tab.state.review != nil && tab.state.review.reviewModel != nil && !tab.state.reviewRunning && tab.state.revealPath == "" && tab.state.review.reviewRevealPath == ""
		})
		tab := a.activeDiffTab()
		if !a.scmVisible || !f.scm.editor || len(f.diffTabs) != 1 || retained != nil && retained != tab || !tab.state.choice.all {
			t.Fatal("file selection created separate previews or hid SCM")
		}
		retained = tab
		view := tab.state.review
		rows := view.reviewRows()
		if view.reviewCursor < 0 || view.reviewCursor >= len(rows) {
			t.Fatal("selected file has no cursor")
		}
		file := view.reviewModel.Files[rows[view.reviewCursor].File]
		if file.Path != "code.txt" || file.Layer != choice.layer || !view.reviewOnly || a.hunkAllowed(view) {
			t.Fatal("selected index layer or mutation scope lost", file.Path, file.Layer, choice.layer)
		}
	}
	if out := os.Getenv("MANA_SCM_FILE_TABS_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	if err := tt.Click("Review all changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.activeDiffTab() != retained || len(f.diffTabs) != 1 {
		t.Fatal("all changes did not reuse the working Changes tab")
	}
	if after, err := vfs.ReadFile(filepath.Join(repo.Dir, "index")); err != nil || !bytes.Equal(after, index) {
		t.Fatal("browsing index layers wrote index", err)
	}
}
