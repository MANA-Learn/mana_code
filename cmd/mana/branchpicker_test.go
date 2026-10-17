// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/git_test.go TestBranchPicker at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; adds session/buffer guards.
package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"testing"
)

func TestBranchPickerActualControlsSwitchCreateAndEscape(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	if _, e := workspace.Git(root, "branch", "topic"); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	if e := tt.Click("Branches"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return a.branches != nil && !a.branches.loading })
	if e := tt.Click("Switch Branch"); e != nil {
		t.Fatal(e)
	}
	tt.Type("top")
	tt.Frame()
	if !tt.HasText("topic") || !tt.HasText("Create branch top") {
		t.Fatal("branch fuzzy/create missing")
	}
	if out := os.Getenv("MANA_BRANCH_SHOT"); out != "" {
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
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	pump(func() bool { return !a.busy && !f.scm.running && f.scm.status.Branch == "topic" })
	if e := tt.Click("Branches"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.branches.loading })
	if e := tt.Click("Switch Branch"); e != nil {
		t.Fatal(e)
	}
	tt.Type("new-feature")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	pump(func() bool { return !a.busy && !f.scm.running && f.scm.status.Branch == "new-feature" })
	if e := tt.Click("Branches"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.branches.loading })
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.branches.open {
		t.Fatal("Escape did not close picker")
	}
}

func TestBranchPickerDetachedSessionAndSiblingOpeningGuard(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, _, _ := commitHarness(t, root)
	r := f.scm.repo
	a.files[filepath.Join(root, "sibling")] = &fileWorkspace{root: filepath.Join(root, "sibling"), opening: map[string]bool{filepath.Join(root, "sibling", "code.txt"): true}}
	if a.repositoryWriteAllowed(f, r) {
		t.Fatal("sibling opening buffer not protected")
	}
	delete(a.files, filepath.Join(root, "sibling"))
	a.sessions = append(a.sessions, &sessionView{data: &workspace.Session{Dir: root}})
	if a.repositoryWriteAllowed(f, r) {
		t.Fatal("managed detached session could switch branches")
	}
	if !branchNameExists([]string{"origin/feature"}, "feature") {
		t.Fatal("remote short name offered duplicate create")
	}
}
