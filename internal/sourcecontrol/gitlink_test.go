// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Gitlink fixture extends pinned Mayoi internal/git/git_test.go TestSubmodule;
// transactions exercise MANA's existing alternate-index and recovery boundary.
package sourcecontrol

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
)

func gitlinkIndexFixture(t *testing.T, root string, tracked bool) (*Manager, *git.Repo, string, string, string) {
	t.Helper()
	configure := func(dir string) {
		t.Helper()
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "gitlink test"}, {"config", "user.email", "gitlink@mana.local"}, {"config", "core.autocrlf", "false"}, {"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", "/nonexistent-mana-test-hooks"}} {
			run(t, dir, args...)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if _, err := vfs.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	configure(root)
	write(filepath.Join(root, "base.txt"), "parent\n")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "parent")
	sub := filepath.Join(root, "sub")
	if err := vfs.MkdirAll(sub); err != nil {
		t.Fatal(err)
	}
	configure(sub)
	write(filepath.Join(sub, "child.txt"), "first\n")
	run(t, sub, "add", ".")
	run(t, sub, "commit", "-qm", "first")
	first := strings.TrimSpace(run(t, sub, "rev-parse", "HEAD"))
	if tracked {
		run(t, root, "update-index", "--add", "--cacheinfo", "160000,"+first+",sub")
		run(t, root, "commit", "-qm", "track gitlink")
	}
	write(filepath.Join(sub, "child.txt"), "second\n")
	run(t, sub, "add", ".")
	run(t, sub, "commit", "-qm", "second")
	second := strings.TrimSpace(run(t, sub, "rev-parse", "HEAD"))
	write(filepath.Join(sub, "child.txt"), "uncommitted child\n")
	r, err := git.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return &Manager{Dir: t.TempDir()}, r, sub, first, second
}

func TestSourceIndexGitlinkStageUnstageUndoAndStaleChild(t *testing.T) {
	for _, tracked := range []bool{true, false} {
		t.Run(map[bool]string{true: "tracked", false: "nested-untracked"}[tracked], func(t *testing.T) {
			m, r, sub, first, second := gitlinkIndexFixture(t, t.TempDir(), tracked)
			verifyGitlinkIndexTransaction(t, m, r, sub, first, second, tracked)
		})
	}
}

func TestSourceIndexGitlinkSSHStageUnstageAndRecovery(t *testing.T) {
	h := sshtest.Start(t)
	m, r, sub, first, second := gitlinkIndexFixture(t, h.Dir, true)
	verifyGitlinkIndexTransaction(t, m, r, sub, first, second, true)
}

func verifyGitlinkIndexTransaction(t *testing.T, m *Manager, r *git.Repo, sub, first, second string, tracked bool) {
	t.Helper()
	index := filepath.Join(r.Dir, "index")
	before, err := vfs.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	parent := r.Head()
	childFile := filepath.Join(sub, "child.txt")
	childRepo, err := git.Open(sub)
	if err != nil {
		t.Fatal(err)
	}
	childIndexPath := filepath.Join(childRepo.Dir, "index")
	childIndex, err := vfs.ReadFile(childIndexPath)
	if err != nil {
		t.Fatal(err)
	}
	childIndexUnchanged := func(want []byte) {
		t.Helper()
		if data, err := vfs.ReadFile(childIndexPath); err != nil || !bytes.Equal(data, want) {
			t.Fatal("parent operation changed child index", err)
		}
	}
	req := Request{Scope: r.Root, Paths: []string{sub}, All: tracked}
	p, err := m.Preview(r, req)
	if err != nil {
		t.Fatal("preview gitlink", err)
	}
	// Saved child files are outside this parent-index publication. A file edit
	// with the same child HEAD must be preserved, not mistaken for gitlink data.
	if _, err := vfs.WriteFile(childFile, []byte("later private child\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Apply(r, p); err != nil {
		t.Fatal("stage gitlink", err)
	}
	childIndexUnchanged(childIndex)
	check := func(hash string, exists bool) {
		t.Helper()
		data, ok, err := r.ReadBlob("", sub, 128)
		if err != nil || ok != exists || exists && string(data) != "Subproject commit "+hash+"\n" {
			t.Fatal("parent gitlink differs", string(data), ok, err)
		}
	}
	check(second, true)
	if _, err := m.Undo(r); err != nil {
		t.Fatal("undo stage", err)
	}
	if after, err := vfs.ReadFile(index); err != nil || !bytes.Equal(before, after) {
		t.Fatal("undo did not restore exact parent index", err)
	}
	check(first, tracked)
	childIndexUnchanged(childIndex)
	apply(t, m, r, req)
	staged, err := vfs.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	unstage := Request{Scope: r.Root, Paths: []string{sub}, Unstage: true}
	u, err := m.Preview(r, unstage)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vfs.WriteFile(childFile, []byte("third\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run(t, sub, "add", ".")
	run(t, sub, "commit", "-qm", "third")
	third := strings.TrimSpace(run(t, sub, "rev-parse", "HEAD"))
	if _, err := vfs.WriteFile(childFile, []byte("preserved after third\n"), 0600); err != nil {
		t.Fatal(err)
	}
	childIndex, err = vfs.ReadFile(childIndexPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Apply(r, u); err != nil {
		t.Fatal("unstage must preserve later child changes", err)
	}
	check(first, tracked)
	childIndexUnchanged(childIndex)
	if _, err := m.Undo(r); err != nil {
		t.Fatal("undo unstage", err)
	}
	if after, err := vfs.ReadFile(index); err != nil || !bytes.Equal(staged, after) {
		t.Fatal("undo unstage did not restore parent index", err)
	}
	check(second, true)
	childIndexUnchanged(childIndex)
	p, err = m.Preview(r, req)
	if err != nil {
		t.Fatal(err)
	}
	run(t, sub, "add", ".")
	run(t, sub, "commit", "-qm", "fourth")
	fourth := strings.TrimSpace(run(t, sub, "rev-parse", "HEAD"))
	if third == fourth {
		t.Fatal("fixture child commit did not move")
	}
	if _, err := m.Apply(r, p); err == nil {
		t.Fatal("stale child HEAD was staged")
	}
	if after, err := vfs.ReadFile(index); err != nil || !bytes.Equal(staged, after) {
		t.Fatal("rejected stage changed parent index", err)
	}
	if r.Head() != parent || strings.TrimSpace(run(t, sub, "rev-parse", "HEAD")) != fourth {
		t.Fatal("index operation moved parent or child HEAD")
	}
	if body, err := vfs.ReadFile(childFile); err != nil || string(body) != "preserved after third\n" {
		t.Fatal("index operation changed child files", err)
	}
}

func TestSourceIndexGitlinkRejectsFinalDirectoryRedirection(t *testing.T) {
	m, r, sub, _, _ := gitlinkIndexFixture(t, t.TempDir(), true)
	outside := t.TempDir()
	// Preserve the owned child by renaming it within the same temporary root.
	if err := os.Rename(sub, sub+"-original"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		testfs.Junction(t, sub, outside)
	} else {
		if err := os.Symlink(outside, sub); err != nil {
			t.Skip("directory symlink unavailable", err)
		}
		t.Cleanup(func() { _ = os.Remove(sub) })
	}
	before, err := vfs.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	for _, unstage := range []bool{false, true} {
		if _, err := m.Preview(r, Request{Scope: r.Root, Paths: []string{sub}, Unstage: unstage}); err == nil {
			t.Fatal("redirected gitlink accepted", unstage)
		}
	}
	if after, err := vfs.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("rejected redirect changed parent index", err)
	}
}
