// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Conflict controls adapted from Mayoi git_test.go at the UPSTREAM.md pin.
package main

import (
	"image/png"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func scmOperationFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	scmFixture(t, root)
	gitRun := func(args ...string) string {
		t.Helper()
		b, e := workspace.Git(root, args...)
		if e != nil {
			t.Fatal(e)
		}
		return strings.TrimSpace(string(b))
	}
	gitRun("reset", "--hard", "HEAD")
	gitRun("branch", "-M", "main")
	gitRun("checkout", "-b", "topic")
	if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte("topic\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun("commit", "-am", "topic")
	gitRun("checkout", "main")
	if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte("main\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun("commit", "-am", "main")
	head := gitRun("rev-parse", "HEAD")
	if _, err := workspace.Git(root, "merge", "topic"); err == nil {
		t.Fatal("missing conflict")
	}
	return root, head
}

func TestSCMOperationAbortConfirmCancelAndContinueControls(t *testing.T) {
	root, before := scmOperationFixture(t)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Abort Git operation…")
	pump(func() bool { return !a.busy && g.operationPreview != nil })
	if out := os.Getenv("MANA_OPERATION_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
	if !a.macroPromptOpen() {
		t.Fatal("confirmation not recognized")
	}
	click("Cancel Git operation action")
	if op, _ := g.repo.CurrentOperation(); op != git.OpMerge {
		t.Fatal("cancel aborted merge")
	}
	click("Continue Git operation")
	pump(func() bool { return !a.busy })
	if !strings.Contains(a.status, "resolve conflicts") {
		t.Fatal("unresolved continuation", a.status)
	}
	click("Abort Git operation…")
	pump(func() bool { return !a.busy && g.operationPreview != nil })
	click("Confirm abort operation")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Op == "" })
	if b, err := workspace.Git(root, "rev-parse", "HEAD"); err != nil || strings.TrimSpace(string(b)) != before {
		t.Fatal("abort head", err)
	}
	if a.sourceBusyScope != "" {
		t.Fatal("repository remained locked")
	}
	if _, err := workspace.Git(root, "merge", "topic"); err == nil {
		t.Fatal("missing conflict")
	}
	if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte("UI resolution\n"), 0644); err != nil {
		t.Fatal(err)
	}
	g.stale = true
	tt.Frame()
	pump(func() bool { return !g.running && g.status != nil && g.status.Op == git.OpMerge })
	click("Stage all SCM")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) > 0 && !g.status.Entries[0].Conflicted()
	})
	click("Commit Message")
	tt.Type("UI continued merge")
	tt.Frame()
	if !a.runCommand("git.continue") {
		t.Fatal("continue command missing")
	}
	// A new draft entered while the async completion is pending must survive.
	g.message = "new draft"
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Op == "" })
	if g.message != "new draft" {
		t.Fatal("completion cleared new draft")
	}
	if b, err := workspace.Git(root, "log", "-1", "--format=%B"); err != nil || strings.TrimSpace(string(b)) != "UI continued merge" {
		t.Fatal("wrong continuation message", string(b), err)
	}
}

func TestSCMOperationConfirmedActionStaysBoundAfterProjectSwitch(t *testing.T) {
	root, before := scmOperationFixture(t)
	a, f, _, pump := commitHarness(t, root)
	g := f.sourceControl()
	a.prepareSourceOperation(f, true)
	pump(func() bool { return !a.busy && g.operationPreview != nil })
	a.applySourceOperation(f, *g.operationPreview)
	other := t.TempDir()
	_, _, otherHead := scmFixture(t, other)
	a.addProject(other)
	a.selected = nil
	foreign := a.fileSpace()
	t.Cleanup(foreign.close)
	g.message = "keep new draft"
	pump(func() bool { return !a.busy })
	if a.project != other || g.message != "keep new draft" || a.sourceBusyScope != "" {
		t.Fatal("completion changed project/draft/lock", a.status)
	}
	for path, head := range map[string]string{root: before, other: otherHead} {
		b, err := workspace.Git(path, "rev-parse", "HEAD")
		if err != nil || strings.TrimSpace(string(b)) != head {
			t.Fatal("wrong repository target", path, err)
		}
	}
}

func TestSCMOperationSubfolderAndDirtySiblingGuards(t *testing.T) {
	root, _ := scmOperationFixture(t)
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	a, f, _, pump := commitHarness(t, child)
	g := f.sourceControl()
	a.prepareSourceOperation(f, true)
	pump(func() bool { return !a.busy && g.operationPreview != nil })
	if g.operationPreview.Repository() != root {
		t.Fatal("wrong repository disclosure")
	}
	d, err := editor.Open(root, filepath.Join(root, "code.txt"), nil)
	if err != nil {
		t.Fatal(err)
	}
	sibling := &fileWorkspace{root: root, docs: []*editor.Document{d}}
	a.files[root] = sibling
	d.SetText("unsaved sibling resolution")
	if a.sourceOperationAllowed() {
		t.Fatal("dirty sibling allowed")
	}
	a.applySourceOperation(f, *g.operationPreview)
	if a.busy {
		t.Fatal("dirty sibling launched abort")
	}
	delete(a.files, root)
	// A managed worktree is never released by source Git operation controls.
	a.sessions = append(a.sessions, &sessionView{data: &workspace.Session{Dir: root}})
	if a.sourceOperationAllowed() {
		t.Fatal("managed worktree allowed")
	}
	a.applySourceOperation(f, *g.operationPreview)
	if op, _ := g.repo.CurrentOperation(); op != git.OpMerge {
		t.Fatal("managed operation ran")
	}
}
