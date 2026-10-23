// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Fixture and assertions adapt pinned Mayoi internal/git/git_test.go
// TestSubmodule; UI extends cmd/mayoi/diffview.go refreshDiffFile behavior.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/testfs"
	"mana/internal/workspace"
)

func TestSCMSubprojectRemoteBoundedReadPreservesParentAndChild(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	repo, _, _ := scmFixture(t, root)
	sub := filepath.Join(root, "sub")
	if err := vfs.MkdirAll(sub); err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) string {
		t.Helper()
		flags := []string{"-c", "user.name=remote subproject", "-c", "user.email=subproject@mana.local", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/nonexistent-mana-test-hooks"}
		out, err := workspace.Git(dir, append(flags, args...)...)
		if err != nil {
			t.Fatalf("remote git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run(sub, "init", "-q", "-b", "main")
	run(sub, "config", "core.autocrlf", "false")
	file := filepath.Join(sub, "child.txt")
	write := func(text string) {
		t.Helper()
		if _, err := vfs.WriteFile(file, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("first\n")
	run(sub, "add", ".")
	run(sub, "commit", "-qm", "first")
	first := run(sub, "rev-parse", "HEAD")
	run(root, "update-index", "--add", "--cacheinfo", "160000,"+first+",sub")
	write("second\n")
	run(sub, "add", ".")
	run(sub, "commit", "-qm", "second")
	second := run(sub, "rev-parse", "HEAD")
	write("uncommitted remote child\n")
	status, err := repo.Status()
	if err != nil {
		t.Fatal(err)
	}
	var entry *git.Entry
	for i := range status.Entries {
		if status.Entries[i].Path == sub {
			entry = &status.Entries[i]
		}
	}
	if entry == nil || !entry.Submodule() || !entry.Dirty() {
		t.Fatal("remote submodule fixture lacks working changes")
	}
	indexPath := filepath.Join(repo.Dir, "index")
	before, err := vfs.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	in := readSCMEntry(root, repo, sub, sub, "@index", "", true, nil, 64<<20, 0, entry)
	if in.Note != "" || !in.OldExists || !in.NewExists || in.Old != "Subproject commit "+first+"\n" || in.New != "Subproject commit "+second+"-dirty\n" {
		t.Fatalf("remote submodule preview: %+v", in)
	}
	if after, err := vfs.ReadFile(indexPath); err != nil || !bytes.Equal(before, after) {
		t.Fatal("remote preview changed parent index", err)
	}
	if text, err := vfs.ReadFile(file); err != nil || string(text) != "uncommitted remote child\n" {
		t.Fatal("remote preview changed child working files", err)
	}
	if got := run(sub, "rev-parse", "HEAD"); got != second {
		t.Fatal("remote preview moved child HEAD")
	}
}

func TestSCMSubprojectRejectsRedirectedFinalDirectory(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	repo, _, _ := scmFixture(t, root)
	peer, _, head := scmFixture(t, outside)
	alias := filepath.Join(root, "sub")
	if runtime.GOOS == "windows" {
		testfs.Junction(t, alias, outside)
	} else {
		if err := os.Symlink(outside, alias); err != nil {
			t.Skip("directory symlink unavailable", err)
		}
		t.Cleanup(func() { _ = os.Remove(alias) })
	}
	if text, exists, err := readSCMWorkSubproject(root, repo, alias, false); err == nil || exists || text != "" {
		t.Fatal("redirected child was read as this workspace's submodule", text, exists, err)
	}
	if peer.Head() != head {
		t.Fatal("rejected preview moved peer HEAD")
	}
	if data, err := os.ReadFile(filepath.Join(outside, "code.txt")); err != nil || string(data) != "disk\n" {
		t.Fatal("rejected preview changed peer working files", err)
	}
}

func TestSCMSubprojectStagedWorkingHistoricalAndLivePreviewKeepWorktrees(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	inner := t.TempDir()
	hooks := filepath.Join(t.TempDir(), "no-hooks")
	run := func(dir string, args ...string) string {
		t.Helper()
		flags := []string{"-c", "user.name=subproject test", "-c", "user.email=subproject@mana.local", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=" + hooks}
		out, err := workspace.Git(dir, append(flags, args...)...)
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run(inner, "init", "-q", "-b", "main")
	run(inner, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(inner, "file.txt"), []byte("first\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run(inner, "add", ".")
	run(inner, "commit", "-qm", "first")
	first := run(inner, "rev-parse", "HEAD")
	run(root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", inner, "sub")
	run(root, "commit", "-qm", "add submodule")
	parent := run(root, "rev-parse", "HEAD")
	sub := filepath.Join(root, "sub")
	file := filepath.Join(sub, "file.txt")
	if err := os.WriteFile(file, []byte("second\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run(sub, "add", ".")
	run(sub, "commit", "-qm", "second")
	second := run(sub, "rev-parse", "HEAD")
	run(root, "add", "sub")
	if err := os.WriteFile(file, []byte("private uncommitted child\n"), 0644); err != nil {
		t.Fatal(err)
	}
	status, err := repo.Status()
	if err != nil {
		t.Fatal(err)
	}
	var entry *git.Entry
	for i := range status.Entries {
		if status.Entries[i].Path == sub {
			entry = &status.Entries[i]
		}
	}
	if entry == nil || !entry.Submodule() || !entry.Dirty() {
		t.Fatal("fixture lacks a staged and dirty working submodule")
	}
	indexPath := filepath.Join(repo.Dir, "index")
	index, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	read := func(oldRev, newRev string, working bool, old, newer string) {
		t.Helper()
		in := readSCMEntry(root, repo, sub, sub, oldRev, newRev, working, nil, 64<<20, 0, entry)
		if in.Note != "" || !in.OldExists || !in.NewExists || in.Old != old || in.New != newer {
			t.Fatalf("submodule comparison %q/%q: %+v", oldRev, newRev, in)
		}
	}
	read(parent, "@index", false, "Subproject commit "+first+"\n", "Subproject commit "+second+"\n")
	read("@index", "", true, "Subproject commit "+second+"\n", "Subproject commit "+second+"-dirty\n")
	if after, err := os.ReadFile(indexPath); err != nil || !bytes.Equal(index, after) {
		t.Fatal("read-only submodule comparison wrote parent index", err)
	}
	run(root, "commit", "-qm", "advance submodule")
	commit := run(root, "rev-parse", "HEAD")
	read(parent, commit, false, "Subproject commit "+first+"\n", "Subproject commit "+second+"\n")
	index, err = os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	a, f, _, pump := commitHarness(t, root)
	a.openAllSCMChanges()
	pump(func() bool { return a.activeDiffTab() != nil })
	g := a.activeDiffTab().state
	pump(func() bool {
		if g.review == nil || g.review.reviewLoading || g.review.reviewModel == nil {
			return false
		}
		for _, file := range g.review.reviewModel.Files {
			if file.Path == "sub" && file.Layer == "Unstaged" {
				return file.Note == "" && file.Old == "Subproject commit "+second+"\n" && file.New == "Subproject commit "+second+"-dirty\n" && len(file.Hunks) == 1
			}
		}
		return false
	})
	if f.closed {
		t.Fatal("submodule preview closed its parent workspace")
	}
	if after, err := os.ReadFile(indexPath); err != nil || !bytes.Equal(index, after) {
		t.Fatal("live submodule preview wrote parent index", err)
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != "private uncommitted child\n" {
		t.Fatal("preview changed child working files", err)
	}
	if got := run(sub, "rev-parse", "HEAD"); got != second {
		t.Fatal("preview moved child HEAD")
	}
}
