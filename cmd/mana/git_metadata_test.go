// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// External-commit mark checks adapted from Mayoi gitmarks_test.go
// TestGitMarksFollowEdits at the UPSTREAM.md pin; no explicit gitChanged.
package main

import (
	"bytes"
	"context"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The native host schedules c.After frames. Reproduce those frames while
// the existing test harness pumps the application's dispatch queue.
func metadataFrames(t *testing.T, a *application) {
	t.Helper()
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	go func() {
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				a.post(func() {})
			}
		}
	}()
}

func TestGitMetadataFollowsExternalCommitAndKeepsPeerWorktree(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "code.txt")
	if e := os.WriteFile(path, []byte("a\nb\nc\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "commit", "-am", "lines"); e != nil {
		t.Fatal(e)
	}
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	peer, e := store.Create(root, "other agent")
	if e != nil {
		t.Fatal(e)
	}
	peerRepo, e := git.Open(peer.Dir)
	if e != nil {
		t.Fatal(e)
	}
	peerIndex, e := os.ReadFile(filepath.Join(peerRepo.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("a\nB\nc\n"), 0644); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, root)
	metadataFrames(t, a)
	if e := tt.Click("Back to files"); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	pump(func() bool {
		_, hs, v := d.Changes()
		return len(hs) == 1 && v == d.Version() && f.gitMetadata != nil && f.gitMetadata.loaded && !f.gitMetadata.running
	})
	before := f.gitMetadata.stamp
	if _, e := workspace.Git(root, "-c", "user.name=External actor", "commit", "-am", "external change"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		base, hs, v := d.Changes()
		return base != nil && len(hs) == 0 && v == d.Version() && f.gitMetadata.stamp.head != before.head
	})
	if d.Dirty() || d.Text() != "a\nB\nc\n" {
		t.Fatal("external commit changed buffer")
	}
	d.SetText("a\nB\nkeep unsaved\n")
	d.GoTo(3, 1)
	tt.Frame()
	pump(func() bool { _, hs, v := d.Changes(); return len(hs) == 1 && v == d.Version() })
	before = f.gitMetadata.stamp
	if _, e := workspace.Git(root, "branch", "external-ref"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return f.gitMetadata.stamp.refs != before.refs && f.sourceControl().forceHistory })
	if !d.Dirty() || d.Text() != "a\nB\nkeep unsaved\n" {
		t.Fatal("metadata reload lost unsaved text")
	}
	if data, e := os.ReadFile(filepath.Join(peerRepo.Dir, "index")); e != nil || !bytes.Equal(data, peerIndex) {
		t.Fatal("peer index changed", e)
	}
	if got, e := os.ReadFile(filepath.Join(peer.Dir, "code.txt")); e != nil || string(got) != "a\nb\nc\n" {
		t.Fatal("peer file changed", e)
	}
	if current, e := git.Open(root); e != nil || current.Dir != r.Dir {
		t.Fatal("source repository moved", e)
	}
}

func TestGitMetadataDetectsNonMaximumTimestampAndDeletedRefs(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	fetch := filepath.Join(r.Common, "FETCH_HEAD")
	if e := os.WriteFile(fetch, []byte("future"), 0644); e != nil {
		t.Fatal(e)
	}
	future := time.Now().Add(time.Hour)
	if e := os.Chtimes(fetch, future, future); e != nil {
		t.Fatal(e)
	}
	before, e := readGitMetadata(context.Background(), r, root)
	if e != nil {
		t.Fatal(e)
	}
	index := filepath.Join(r.Dir, "index")
	past := time.Now().Add(-time.Hour)
	if e := os.Chtimes(index, past, past); e != nil {
		t.Fatal(e)
	}
	after, e := readGitMetadata(context.Background(), r, root)
	if e != nil || before.head == after.head {
		t.Fatal("non-maximum timestamp change missed", e)
	}
	packed := filepath.Join(r.Common, "packed-refs")
	if e := os.WriteFile(packed, []byte("# test\n"), 0644); e != nil {
		t.Fatal(e)
	}
	before, e = readGitMetadata(context.Background(), r, root)
	if e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(packed); e != nil {
		t.Fatal(e)
	}
	after, e = readGitMetadata(context.Background(), r, root)
	if e != nil || before.refs == after.refs {
		t.Fatal("deleted refs missed", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := readGitMetadata(ctx, r, root); e != context.Canceled {
		t.Fatal("canceled local scan", e)
	}
}

func TestGitMetadataRebindsNewNestedRepositoryWithDirtyBuffer(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "file.txt")
	if err := os.WriteFile(path, []byte("same\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "parent file"}} {
		if _, err := workspace.Git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, sub)
	metadataFrames(t, a)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("keep unsaved\n")
	tt.Frame()
	pump(func() bool {
		_, hs, v := d.Changes()
		return len(hs) == 1 && v == d.Version() && f.gitMetadata != nil && f.gitMetadata.loaded && !f.gitMetadata.running
	})
	if d.ChangeRepository() != root {
		t.Fatal("initial parent repository was not loaded")
	}
	for _, args := range [][]string{
		{"init", "-b", "nested"}, {"config", "user.name", "Nested author"}, {"config", "user.email", "nested@mana.local"},
		{"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", filepath.Join(t.TempDir(), "no-hooks")}, {"add", "file.txt"}, {"commit", "-m", "nested file"},
	} {
		if _, err := workspace.Git(sub, args...); err != nil {
			t.Fatal(err)
		}
	}
	pump(func() bool {
		return f.gitMetadata.repo != nil && f.gitMetadata.repo.Root == sub && !f.gitMetadata.running
	})
	pump(func() bool {
		base, _, v := d.Changes()
		return base != nil && v == d.Version() && d.ChangeRepository() == sub
	})
	a.openSCM()
	tt.Frame()
	g := f.sourceControl()
	pump(func() bool { return !g.running && g.status != nil })
	if g.repo.Root != sub || g.status.Branch != "nested" {
		t.Fatal("SCM retained parent repository", g.repo.Root, g.status.Branch)
	}
	if !d.Dirty() || d.Text() != "keep unsaved\n" {
		t.Fatal("repository rebinding lost unsaved text")
	}
	g.message, g.amend = "keep draft", true
	gitDir, retired := filepath.Join(sub, ".git"), filepath.Join(root, "retired-git")
	if !filepath.IsAbs(gitDir) || !filepath.IsAbs(retired) || !pathWithin(root, gitDir) || !pathWithin(root, retired) {
		t.Fatal("test repository move escapes its temporary root")
	}
	if err := os.Rename(gitDir, retired); err != nil {
		t.Fatal(err)
	}
	pump(func() bool {
		return f.gitMetadata.repo != nil && f.gitMetadata.repo.Root == root && !f.gitMetadata.running
	})
	pump(func() bool {
		return !g.running && g.repo != nil && g.repo.Root == root
	})
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool {
		base, _, v := d.Changes()
		return base != nil && v == d.Version() && d.ChangeRepository() == root
	})
	if !d.Dirty() || d.Text() != "keep unsaved\n" || g.message != "keep draft" || g.amend {
		t.Fatal("returning to parent repository lost buffer/draft or kept amend", g.message, g.amend)
	}
}

func TestSCMRejectsLateRepositoryLookupAfterRebind(t *testing.T) {
	for _, mode := range []string{"generation", "directory"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			r, _, _ := scmFixture(t, root)
			f := &fileWorkspace{root: root}
			q := make(chan func(), 16)
			a := &application{project: root, files: map[string]*fileWorkspace{root: f}, dispatch: func(fn func()) { q <- fn }}
			g := f.sourceControl()
			defer g.cancel()
			a.followSCM(f)
			var callback func()
			select {
			case callback = <-q:
			case <-time.After(10 * time.Second):
				t.Fatal("SCM read timed out")
			}
			if mode == "generation" {
				g.repoGeneration++
			} else {
				g.expectedGitDir = filepath.Join(r.Dir, "replacement")
			}
			callback()
			if g.repo != nil || g.status != nil || !g.stale || g.running {
				t.Fatal("late lookup restored superseded repository", mode)
			}
		})
	}
}

func TestGitMetadataParentObserverKeepsIndependentNestedScope(t *testing.T) {
	root := t.TempDir()
	parent := &git.Repo{Root: root, Dir: filepath.Join(root, ".git")}
	childRoot := filepath.Join(root, "independent")
	child := &git.Repo{Root: childRoot, Dir: filepath.Join(childRoot, ".git")}
	f := &fileWorkspace{root: root, scm: &scmState{repo: parent}}
	g := &scmState{repo: child, expectedGitDir: child.Dir, message: "nested draft", amend: true, review: newSCMReview(childRoot)}
	hidden := &fileWorkspace{root: childRoot, scm: g}
	a := &application{files: map[string]*fileWorkspace{root: f, childRoot: hidden}}
	view := g.review
	a.resetGitScopes(f, parent, parent)
	if g.repo != child || g.expectedGitDir != child.Dir || g.review != view || g.repoGeneration != 0 || !g.amend || g.message != "nested draft" {
		t.Fatal("parent observer rebound independent nested scope")
	}
}

func TestGitMetadataDropsLateResetResultAndDoesNotPollHiddenWorkspace(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	hidden := &fileWorkspace{root: t.TempDir()}
	f := &fileWorkspace{root: root}
	q := make(chan func(), 16)
	a := &application{project: root, files: map[string]*fileWorkspace{root: f, hidden.root: hidden}, dispatch: func(fn func()) { q <- fn }}
	t.Cleanup(func() {
		f.resetGitMetadata()
		if f.scm != nil {
			f.scm.cancel()
		}
	})
	tt := ui.NewTester(func(c *ui.Context) { a.followGitMetadata(c) }, 400, 200)
	tt.Frame()
	old := f.gitMetadata
	if old == nil || hidden.gitMetadata != nil {
		t.Fatal("observer was not scoped to active workspace")
	}
	var callback func()
	select {
	case callback = <-q:
	case <-time.After(10 * time.Second):
		t.Fatal("metadata read timed out")
	}
	f.resetGitMetadata()
	callback()
	if f.gitMetadata != nil || old.loaded || hidden.gitMetadata != nil {
		t.Fatal("late reset result applied")
	}
	// No metadata files or refs are read again while the state is running.
	f.gitMetadata = &gitMetadataState{root: root, running: true}
	tt.Frame()
	if len(q) != 0 {
		t.Fatal("overlapping metadata worker started")
	}
}

func TestMetadataStampSeparatesPathsWithNewlines(t *testing.T) {
	if strings.Contains(statStamp("a\nb", nil), "\n") {
		t.Fatal("unescaped path in metadata stamp")
	}
}
