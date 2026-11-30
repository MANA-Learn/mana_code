// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi scm.go scmFileMenu/openLabel/toggleStaged and
// internal/git/git_test.go TestSubmodule with MANA ownership/recovery guards.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

// Folder opening resolves physical paths. Use the same spelling in these
// fixtures so macOS /var -> /private/var aliases do not turn success into a
// timeout; the assertions still require the exact owning project.
func scmGitlinkTempDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func scmGitlinkMenuFixture(t *testing.T, root string) (*git.Repo, string, string, string, func(string, ...string) string) {
	t.Helper()
	repo, _, _ := scmFixture(t, root)
	if out, err := workspace.Git(root, "commit", "-qm", "settle parent index"); err != nil {
		t.Fatalf("settle fixture parent index: %v: %s", err, out)
	}
	sub := filepath.Join(root, "sub")
	if err := vfs.MkdirAll(sub); err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) string {
		t.Helper()
		flags := []string{"-c", "user.name=gitlink UI", "-c", "user.email=gitlink@mana.local", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=" + filepath.Join(t.TempDir(), "no-hooks")}
		out, err := workspace.Git(dir, append(flags, args...)...)
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run(sub, "init", "-q", "-b", "main")
	child := filepath.Join(sub, "child.txt")
	if _, err := vfs.WriteFile(child, []byte("first\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run(sub, "add", ".")
	run(sub, "commit", "-qm", "first")
	first := run(sub, "rev-parse", "HEAD")
	run(root, "update-index", "--add", "--cacheinfo", "160000,"+first+",sub")
	run(root, "commit", "-qm", "track gitlink")
	if _, err := vfs.WriteFile(child, []byte("second\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run(sub, "add", ".")
	run(sub, "commit", "-qm", "second")
	second := run(sub, "rev-parse", "HEAD")
	if _, err := vfs.WriteFile(child, []byte("private child\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return repo, sub, first, second, run
}

func TestSCMGitlinkDiffHeaderOpensWorkingFolderForLiveAndCommit(t *testing.T) {
	for _, historical := range []bool{false, true} {
		t.Run(map[bool]string{false: "working", true: "commit"}[historical], func(t *testing.T) {
			root := scmGitlinkTempDir(t)
			repo, sub, _, second, run := scmGitlinkMenuFixture(t, root)
			a, f, tt, pump := commitHarness(t, root)
			file := filepath.Join(root, "code.txt")
			a.openFile(f, file)
			pump(func() bool { return f.active != nil && f.active.Path() == file })
			doc := f.active
			doc.SetText("private across folder header\n")
			if historical {
				cm, err := repo.CommitInfo(repo.Head())
				if err != nil {
					t.Fatal(err)
				}
				a.showCommitTab(f, cm, true)
			} else {
				a.openAllSCMChanges()
			}
			pump(func() bool {
				tab := a.activeDiffTab()
				if tab == nil || tab.state.review == nil || tab.state.review.reviewLoading || tab.state.review.reviewModel == nil {
					return false
				}
				for _, in := range tab.state.review.reviewModel.Files {
					if in.Path == "sub" && in.NewExists && in.Note == "" {
						return true
					}
				}
				return false
			})
			label := "Open folder"
			if historical {
				label = "Open file" // The commit name-status entry has no mode.
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			pump(func() bool { return !a.busy && a.project == sub })
			if doc.Text() != "private across folder header\n" || !doc.Dirty() || f.closed || run(sub, "rev-parse", "HEAD") != second {
				t.Fatal("diff header lost parent data or checked out the historical child commit")
			}
			t.Cleanup(func() {
				for _, space := range a.files {
					space.close()
				}
			})
		})
	}
}

func TestSCMGitlinkMenuStageUnstageAndOpenFolderKeepPrivateParent(t *testing.T) {
	root := scmGitlinkTempDir(t)
	repo, sub, first, second, run := scmGitlinkMenuFixture(t, root)
	child := filepath.Join(sub, "child.txt")
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	for _, step := range []struct{ row, action, want string }{{"Changes: sub", "Stage Changes", second}, {"Staged Changes: sub", "Unstage Changes", first}} {
		if err := tt.RightClick(step.row); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.ChooseMenuItem(step.action); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		pump(func() bool {
			if a.busy || g.running || g.status == nil {
				return false
			}
			for _, entry := range g.status.Entries {
				if entry.Path == sub {
					return entry.Staged() == (step.want == second)
				}
			}
			return false
		})
		data, ok, err := repo.ReadBlob("", sub, 128)
		if err != nil || !ok || string(data) != "Subproject commit "+step.want+"\n" {
			t.Fatal("menu changed wrong gitlink", string(data), err)
		}
	}
	if !a.sourceIndexManager().HasUndo(repo) {
		t.Fatal("gitlink operation lost index recovery record")
	}
	parentFile := filepath.Join(root, "code.txt")
	a.openFile(f, parentFile)
	pump(func() bool { return f.active != nil && f.active.Path() == parentFile })
	doc := f.active
	doc.SetText("private unsaved parent\n")
	if a.sourceIndexAllowed(f) {
		t.Fatal("gitlink support bypassed dirty-buffer protection")
	}
	index, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tt.RightClick("Changes: sub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Open Folder"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pump(func() bool { return !a.busy && a.project == sub })
	if a.files[root] != f || !doc.Dirty() || doc.Text() != "private unsaved parent\n" || f.closed {
		t.Fatal("opening child folder changed the parent private buffer/owner")
	}
	if after, err := os.ReadFile(filepath.Join(repo.Dir, "index")); err != nil || !bytes.Equal(index, after) {
		t.Fatal("opening child changed parent index", err)
	}
	if after, err := os.ReadFile(child); err != nil || string(after) != "private child\n" || run(sub, "rev-parse", "HEAD") != second {
		t.Fatal("parent index actions changed child worktree", err)
	}
	if scmOpenPathLabel(git.Entry{}) != "Open File" {
		t.Fatal("ordinary SCM file lost its open action")
	}
}

func TestSCMGitlinkRemoteOpenFolderKeepsConnectionAndParentBuffer(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	_, sub, _, _, _ := scmGitlinkMenuFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	v := a.watchSSH(remote.HostOf(root))
	t.Cleanup(func() {
		for _, space := range a.files {
			space.close()
		}
		for _, watched := range a.sshHosts {
			watched.unsubscribe()
			waitPickerRelease(t, watched.released)
		}
	})
	file := filepath.Join(root, "code.txt")
	a.openFile(f, file)
	pump(func() bool { return f.active != nil && f.active.Path() == file })
	doc := f.active
	doc.SetText("private remote parent\n")
	if err := tt.RightClick("Changes: sub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Open Folder"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pump(func() bool { return !a.busy && a.project == sub })
	if a.files[root] != f || !doc.Dirty() || doc.Text() != "private remote parent\n" || v.conn != h.Conn {
		t.Fatal("opening child replaced parent buffer or SSH connection")
	}
	f.close()
	if state, err := h.Conn.State(); state != remote.Connected || err != nil {
		t.Fatal("closing parent workspace disconnected child", state, err)
	}
}

func TestSCMGitlinkOpenFolderIgnoresClosedOrChangedOwner(t *testing.T) {
	root := scmGitlinkTempDir(t)
	_, sub, _, _, _ := scmGitlinkMenuFixture(t, root)
	a, f, _, pump := commitHarness(t, root)
	other := t.TempDir()
	a.openSCMEntryPath(f, git.Entry{Path: sub, Sub: "SC.."})
	a.project = other
	f.close()
	pump(func() bool { return !a.busy })
	if a.project != other {
		t.Fatal("stale folder-open result changed active workspace")
	}
	a.openSCMEntryPath(f, git.Entry{Path: sub, Sub: "SC.."})
	if a.busy || a.project != other {
		t.Fatal("closed owner started a folder-open job")
	}
}
