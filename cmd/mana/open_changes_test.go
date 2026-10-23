// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Scroll/target cases adapted from Mayoi git_test.go
// TestDiffScrollsToTheFileChosen and TestDiffTab at the UPSTREAM.md pin.
package main

import (
	"bytes"
	"fmt"
	"mana/internal/mayoi/review"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func requireChangesTab(t *testing.T, a *application) *scmState {
	t.Helper()
	tab := a.activeDiffTab()
	if tab == nil || a.scmVisible {
		t.Fatal("Open Changes did not select an editor diff tab")
	}
	return tab.state
}

func TestDiffScrollsToTheFileChosenUpstream(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	for i := range 30 {
		if e := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.txt", i)), []byte("one\ntwo\nthree\n"), 0644); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := workspace.Git(root, "add", "."); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "commit", "-m", "files"); e != nil {
		t.Fatal(e)
	}
	for i := range 30 {
		if e := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.txt", i)), []byte(fmt.Sprintf("one\n%d\nthree\n", i)), 0644); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := workspace.Git(root, "add", "f05.txt"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "f05.txt"), []byte("one\nfive\nthree\nfour\n"), 0644); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	var original *sessionView
	for _, name := range []string{"f25.txt", "f05.txt"} {
		a.openFile(f, filepath.Join(root, name))
		pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == name })
		if !a.runCommand("git.openChanges") {
			t.Fatal("missing Open Changes")
		}
		g := requireChangesTab(t, a)
		pump(func() bool {
			return !g.running && !g.reviewRunning && g.review != nil && !g.review.reviewLoading && g.review.reviewModel != nil && g.revealPath == "" && g.review.reviewRevealPath == ""
		})
		tt.Frame()
		if original == nil {
			original = g.review
		} else if original != g.review {
			t.Fatal("did not reuse changes view")
		}
		if len(g.review.reviewModel.Files) != 31 {
			t.Fatal("missing staged/unstaged sections", len(g.review.reviewModel.Files))
		}
		if name == "f25.txt" {
			if far := g.live.byKey["false\x00f02.txt"]; far == nil || far.loaded || far.running {
				t.Fatal("file far from reveal was eagerly read")
			}
		}
		rows := g.review.reviewRows()
		at := g.review.reviewCursor
		file := g.review.reviewModel.Files[rows[at].File]
		if rows[at].Kind != "file" || file.Path != name || file.Layer != "Unstaged" {
			t.Fatal("wrong preferred file/layer", name, file.Path, file.Layer)
		}
		first, last := g.review.reviewList.Visible()
		if at < first || at > last {
			t.Fatal("chosen file header outside viewport", at, first, last)
		}
	}
}

func TestOpenChangesRevealsActiveFileAndReturnsSelectedLinePreservingBuffer(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "z-file.txt")
	base := "one\ntwo\nthree\nfour\n"
	if e := os.WriteFile(path, []byte(base), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "add", "z-file.txt"); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "commit", "-m", "target"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("one\nTWO saved\nthree\nfour\n"), 0644); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	if e := tt.Click("Back to files"); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	unsaved := "one\nTWO unsaved\nthree\nfour\n"
	d.SetText(unsaved)
	for _, layout := range []string{"split", "inline"} {
		if !a.runCommand("git.openChanges") {
			t.Fatal("Open Changes unavailable from editor")
		}
		g := requireChangesTab(t, a)
		pump(func() bool {
			return !g.running && !g.reviewRunning && g.review != nil && !g.review.reviewLoading && g.review.reviewModel != nil && g.revealPath == "" && g.review.reviewRevealPath == ""
		})
		if a.scmVisible || a.activeDiffTab() == nil || !g.choice.all {
			t.Fatal("did not open all changes")
		}
		rows := g.review.reviewRows()
		if at := g.review.reviewCursor; at < 0 || at >= len(rows) || rows[at].Kind != "file" || g.review.reviewModel.Files[rows[at].File].Path != "z-file.txt" {
			t.Fatal("wrong file reveal", at)
		}
		setReviewLayout(g.review, layout)
		tt.Frame()
		if e := tt.Click("Select review new line z-file.txt:2 [Unstaged]"); e != nil {
			t.Fatal(e)
		}
		if !a.runCommand("git.openChanges") {
			t.Fatal("Open Changes unavailable from diff")
		}
		tt.Frame()
		if a.scmVisible || a.activeDiffTab() != nil || f.active != d || d.Text() != unsaved || !d.Dirty() || !strings.HasPrefix(d.Status(), "Ln 2, Col 1") {
			t.Fatal("did not return to preserved buffer/line", d.Status(), a.status)
		}
	}
	after, e := os.ReadFile(filepath.Join(r.Dir, "index"))
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("read navigation changed index", e)
	}
	if got, e := os.ReadFile(path); e != nil || string(got) != "one\nTWO saved\nthree\nfour\n" {
		t.Fatal("read navigation wrote buffer to disk", e)
	}
	// Even with no saved change, the dirty editor remains part of the diff.
	if e := os.WriteFile(path, []byte(base), 0644); e != nil {
		t.Fatal(e)
	}
	a.runCommand("git.openChanges")
	g := requireChangesTab(t, a)
	pump(func() bool {
		return !g.running && !g.reviewRunning && !g.review.reviewLoading && g.revealPath == "" && g.review.reviewRevealPath == ""
	})
	foundBuffer := false
	for _, in := range g.review.reviewModel.Files {
		if in.Path == "z-file.txt" && in.New == unsaved {
			foundBuffer = true
		}
	}
	if !foundBuffer || d.Text() != unsaved {
		t.Fatal("unsaved-only target vanished", a.status)
	}
}

func TestReviewFileAtDeletionRowsAndFileBoundaries(t *testing.T) {
	for _, split := range []bool{false, true} {
		inputs := []review.Input{
			{Path: "first.txt", Old: "a\nb\nc\nd\n", New: "a\nd\n", OldExists: true, NewExists: true},
			{Path: "second.txt", Old: "x\ny\n", New: "y\n", OldExists: true, NewExists: true},
			{Path: "removed.txt", Old: "gone\n", OldExists: true},
		}
		s := &sessionView{reviewModel: review.Build(inputs, true, nil), reviewLayoutKnown: true, reviewRenderedSplit: split}
		for i, row := range s.reviewRows() {
			path, line := reviewFileAt(s, i)
			f := s.reviewModel.Files[row.File]
			if !f.NewExists {
				if path != "" {
					t.Fatal("opened deleted file")
				}
				continue
			}
			if path != f.Path || line < 1 {
				t.Fatal("crossed file boundary", split, i, path, line)
			}
			if row.Kind == "line" && row.New < 0 && row.Old >= 0 {
				want := 1
				if f.Path == "first.txt" {
					want = 2
				}
				if line != want {
					t.Fatal("wrong deletion mapping", split, i, path, line, want)
				}
			}
		}
	}
}

func TestOpenChangesWaitsForReadAndRefusesForeignWorkspace(t *testing.T) {
	root := t.TempDir()
	s := newSCMReview(t.TempDir())
	s.reviewModel = review.Build([]review.Input{{Path: "outside.txt", New: "x", NewExists: true}}, true, nil)
	f := &fileWorkspace{root: root, scm: &scmState{review: s, reviewRunning: true}}
	a := &application{project: root, scmVisible: true, files: map[string]*fileWorkspace{root: f}}
	if a.openChangesAllowed() {
		t.Fatal("navigation allowed while selected versions are still loading")
	}
	f.scm.reviewRunning = false
	a.openChanges()
	if len(f.afterOpen) != 0 || !a.scmVisible {
		t.Fatal("foreign review navigated current workspace")
	}
	s.data.Dir = root
	s.reviewModel = review.Build([]review.Input{{Path: "../outside.txt", New: "x", NewExists: true}}, true, nil)
	a.openChanges()
	if len(f.afterOpen) != 0 || !a.scmVisible {
		t.Fatal("out-of-scope path navigated")
	}
	f.scm.revealPath = "old.txt"
	a.requestSCMReview(f, scmChoice{})
	if f.scm.revealPath != "" || f.scm.review != nil {
		t.Fatal("superseded reveal was retained")
	}
}

func TestSCMOverlappingSameSelectionDoesNotDiscardInflightRead(t *testing.T) {
	choice := scmChoice{all: true, key: "all"}
	f := &fileWorkspace{scm: &scmState{choice: choice, reviewRunning: true, reviewGeneration: 4}}
	a := &application{}
	for range 3 {
		a.requestSCMReview(f, choice)
	}
	if f.scm.reviewGeneration != 4 {
		t.Fatal("periodic refresh starves in-flight selection")
	}
	a.requestSCMReview(f, scmChoice{key: "different"})
	if f.scm.reviewGeneration != 5 || f.scm.choice.key != "different" {
		t.Fatal("new selection did not supersede old read")
	}
}

func TestSCMOpenAllSupersedesInflightFileSelection(t *testing.T) {
	root := t.TempDir()
	f := &fileWorkspace{root: root, scm: &scmState{choice: scmChoice{key: "one-file"}, reviewRunning: true, reviewGeneration: 4}}
	a := &application{project: root, files: map[string]*fileWorkspace{root: f}}
	a.openAllSCMChanges()
	if !f.scm.choice.all || f.scm.choice.key != "all" || f.scm.reviewGeneration != 5 {
		t.Fatal("Open All Changes did not supersede the in-flight single-file read")
	}
}

func TestOpenChangesMacroWaitsForModelAndReveal(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	if e := tt.Click("Back to files"); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("keep unsaved\n")
	startMacro(t, a, `["git.openChanges","git.openChanges"]`, placeEditor)
	pump(func() bool { return a.keys.chain == nil })
	if a.failures != 0 || a.scmVisible || a.activeDiffTab() != nil || f.active != d || d.Text() != "keep unsaved\n" || a.status != "Command macro complete" {
		t.Fatal("macro did not wait for diff model/target", a.status)
	}
}

func TestOpenChangesReusesUnlockedTabAndLeavesLockedReference(t *testing.T) {
	root := t.TempDir()
	_, entry, _ := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	open := func() *diffTab {
		t.Helper()
		a.openFile(f, entry.Path)
		pump(func() bool { return f.active != nil && a.activeDiffTab() == nil })
		if !a.runCommand("git.openChanges") {
			t.Fatal("Open Changes unavailable")
		}
		tab := a.activeDiffTab()
		if tab == nil {
			t.Fatal("no editor diff tab")
		}
		tt.Frame()
		pump(func() bool {
			g := tab.state
			return g.review != nil && !g.reviewRunning && !g.review.reviewLoading && g.revealPath == "" && g.review.reviewRevealPath == ""
		})
		return tab
	}
	first := open()
	locked := f.currentColumn()
	a.toggleColumnLock(f, locked)
	second := open()
	if first == second || f.currentColumn() == locked || locked.diff != first || !locked.diffActive || len(f.diffTabs) != 2 {
		t.Fatal("automatic reveal replaced a locked reference")
	}
	if third := open(); third != second || len(f.diffTabs) != 2 {
		t.Fatal("unlocked changes tab was not reused")
	}
}

func TestOpenChangesCleanFileReportsNoChangesWithoutWriting(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	path := filepath.Join(root, "clean.txt")
	if err := os.WriteFile(path, []byte("clean\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "clean.txt"}, {"commit", "-m", "clean target"}} {
		if _, err := workspace.Git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	if !a.runCommand("git.openChanges") {
		t.Fatal("Open Changes unavailable")
	}
	g := requireChangesTab(t, a)
	tt.Frame()
	pump(func() bool {
		return g.review != nil && !g.reviewRunning && g.revealPath == "" && g.review.reviewRevealPath == ""
	})
	if a.status != "No Git changes for clean.txt." || d.Dirty() || d.Text() != "clean\n" {
		t.Fatal("clean reveal changed buffer or misreported status", a.status)
	}
}

func TestOpenChangesMacroStopsWhenFolderIsNotARepository(t *testing.T) {
	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	a, _, _, _, pump := keyEditor(t)
	root := t.TempDir()
	path := filepath.Join(root, "plain.txt")
	if err := os.WriteFile(path, []byte("plain\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a.project = root
	f := a.fileSpace()
	defer f.close()
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	startMacro(t, a, `["git.openChanges","git.openChanges"]`, placeEditor)
	pump(func() bool { return a.keys.chain == nil })
	if a.failures == 0 || !strings.Contains(a.status, "Git state") {
		t.Fatal("non-repository reveal left macro waiting or hid the error", a.status)
	}
}
