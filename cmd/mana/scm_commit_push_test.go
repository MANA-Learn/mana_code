// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi cmd/mayoi/git_test.go TestPushPullFetch and scm.go commit(push),
// with MANA recovery, source scope and project-switch assertions.
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/workspace"
)

func sourceBareRemote(t *testing.T, root string) string {
	t.Helper()
	if _, err := workspace.Git(root, "branch", "-M", "main"); err != nil {
		t.Fatal(err)
	}
	bare := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if out, err := exec.Command("git", "--git-dir", bare, "config", "core.hooksPath", filepath.Join(bare, "hooks")).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if _, err := workspace.Git(root, "remote", "add", "origin", bare); err != nil {
		t.Fatal(err)
	}
	return bare
}

func sourceRemoteHead(t *testing.T, bare string) string {
	t.Helper()
	out, err := exec.Command("git", "--git-dir", bare, "rev-parse", "refs/heads/main").CombinedOutput()
	if err != nil {
		t.Fatal(err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestCommitPushFollowsOriginalRepositoryAfterProjectSwitch(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	bare := sourceBareRemote(t, root)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	g.message = "commit and push original"
	tt.Frame()
	if err := tt.Click("Commit & Push"); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	scmFixture(t, other)
	a.addProject(other)
	a.selected = nil
	foreign := a.fileSpace()
	t.Cleanup(foreign.close)
	g.message = "keep this next draft"
	pump(func() bool { return !a.busy })
	if !strings.Contains(a.status, "Commit & Push complete") {
		t.Fatal("bound push failed", a.status)
	}
	head, err := workspace.Git(root, "rev-parse", "HEAD")
	if err != nil || sourceRemoteHead(t, bare) != strings.TrimSpace(string(head)) {
		t.Fatal("push was not bound to original repository", err, a.status)
	}
	if a.project != other || g.message != "keep this next draft" || g.commitPush || a.fileBusyRoot != "" {
		t.Fatal("completion changed active project/draft/lock", a.status)
	}
	bytes, _ := os.ReadFile(filepath.Join(root, "code.txt"))
	if string(bytes) != "disk\n" {
		t.Fatal("commit/push changed worktree")
	}
}

func TestCommitPushStageAllCancelAndPushFailureKeepLocalCommit(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	if _, err := workspace.Git(root, "reset"); err != nil {
		t.Fatal(err)
	}
	bare := sourceBareRemote(t, root)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	g.message = "stage then push"
	if !a.runCommand("git.commitPush") {
		t.Fatal("commit/push command unavailable")
	}
	pump(func() bool { return !a.busy && g.needsStage })
	if !g.commitPush {
		t.Fatal("stage-all lost push intent")
	}
	tt.Frame()
	if err := tt.Click("Cancel commit"); err != nil {
		t.Fatal(err)
	}
	if g.commitPush || g.needsStage {
		t.Fatal("cancel retained pending push")
	}
	a.prepareSourceCommitMode(f, false, true)
	pump(func() bool { return !a.busy && g.needsStage })
	tt.Frame()
	if err := tt.Click("Stage all, commit & push"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy })
	first := sourceRemoteHead(t, bare)
	if !strings.Contains(a.status, "Commit & Push complete") || g.message != "" {
		t.Fatal("stage all did not push", a.status)
	}
	// A local receive hook rejects the next push, without credentials/network.
	hook := filepath.Join(bare, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho rejected-for-test >&2\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "next.txt"), []byte("next"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "add", "next.txt"); err != nil {
		t.Fatal(err)
	}
	g.message = "keep local after rejection"
	a.prepareSourceCommitMode(f, false, true)
	pump(func() bool { return !a.busy })
	head, err := workspace.Git(root, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(head)) == first || sourceRemoteHead(t, bare) != first || !strings.Contains(a.status, "Commit saved locally. Push:") || g.message != "" || g.commitPush {
		t.Fatal("push failure lost or repeated local commit", err, a.status)
	}
}

func TestCommitPushRefusesDetachedSessionBeforeCommit(t *testing.T) {
	root := t.TempDir()
	_, _, base := scmFixture(t, root)
	if _, err := workspace.Git(root, "checkout", "--detach", base); err != nil {
		t.Fatal(err)
	}
	a, f, _, pump := commitHarness(t, root)
	g := f.sourceControl()
	g.message = "must not commit"
	a.prepareSourceCommitMode(f, true, true)
	pump(func() bool { return !a.busy })
	head, err := workspace.Git(root, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(head)) != base || g.message != "must not commit" || g.commitPush || !strings.Contains(a.status, "detached session cannot push") {
		t.Fatal("detached push mutated session", err, a.status)
	}
	index, err := workspace.Git(root, "show", ":code.txt")
	if err != nil || string(index) != "index\n" {
		t.Fatal("detached stage-all changed the index", string(index), err)
	}
}

func TestCommitPushCommitFailureDoesNotPushOrDiscardDraft(t *testing.T) {
	root := t.TempDir()
	r, _, base := scmFixture(t, root)
	bare := sourceBareRemote(t, root)
	if _, err := workspace.Git(root, "push", "-u", "origin", "main"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(t.TempDir(), "hooks")
	if err := os.MkdirAll(hooks, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\necho commit-rejected-for-test >&2\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "config", "core.hooksPath", hooks); err != nil {
		t.Fatal(err)
	}
	a, f, _, pump := commitHarness(t, root)
	g := f.sourceControl()
	g.message = "keep rejected draft"
	a.prepareSourceCommitMode(f, false, true)
	pump(func() bool { return !a.busy })
	head, err := workspace.Git(root, "rev-parse", "HEAD")
	after, readErr := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil || readErr != nil || strings.TrimSpace(string(head)) != base || sourceRemoteHead(t, bare) != base || g.message != "keep rejected draft" || g.commitPush || !bytes.Equal(before, after) || !strings.Contains(a.status, "Commit:") {
		t.Fatal("failed commit changed ref/index/draft or continued to push", err, readErr, a.status)
	}
}

func TestCommitPushOutsideFolderCancelAndConfirm(t *testing.T) {
	root := t.TempDir()
	_, _, base := scmFixture(t, root)
	bare := sourceBareRemote(t, root)
	if _, err := workspace.Git(root, "push", "-u", "origin", "main"); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "folder")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "inside.txt"), []byte("inside"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "add", "folder/inside.txt"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, folder)
	g := f.sourceControl()
	g.message = "review outside before push"
	a.prepareSourceCommitMode(f, false, true)
	pump(func() bool { return !a.busy && g.commitPreview != nil })
	if !g.commitPush || g.commitPreview.Outside() != 1 || sourceRemoteHead(t, bare) != base {
		t.Fatal("outside preview did not preserve push intent")
	}
	tt.Frame()
	if err := tt.Click("Cancel commit"); err != nil {
		t.Fatal(err)
	}
	if g.commitPreview != nil || g.commitPush || sourceRemoteHead(t, bare) != base {
		t.Fatal("cancel committed or pushed")
	}
	a.prepareSourceCommitMode(f, false, true)
	pump(func() bool { return !a.busy && g.commitPreview != nil })
	tt.Frame()
	if err := tt.Click("Confirm repository commit"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy })
	head, err := workspace.Git(root, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(head)) == base || sourceRemoteHead(t, bare) != strings.TrimSpace(string(head)) || g.message != "" || g.commitPush {
		t.Fatal("confirmed repository commit lost push", err, a.status)
	}
}
