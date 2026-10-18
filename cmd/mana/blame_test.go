// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/git_test.go TestBranchesAndBlame at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, with MANA view/lifecycle checks.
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
	"time"
)

func TestInlineBlameActualViewDirtyLinesToggleAndRefresh(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	if _, err := workspace.Git(root, "reset", "--hard", "HEAD"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.Focus()
	tt.Frame()
	pump(func() bool { return f.blame != nil && f.blame.done })
	if !strings.Contains(f.blame.text, " · base") {
		t.Fatal("no committed attribution", f.blame.text)
	}
	if out := os.Getenv("MANA_BLAME_SHOT"); out != "" {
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
	d.SetText("uncommitted line\n")
	d.Select(0, 0)
	tt.Frame()
	pump(func() bool { return f.blame.done && f.blame.version == d.Version() })
	if f.blame.text != "" || !d.Dirty() {
		t.Fatal("unsaved line attributed", f.blame.text)
	}
	d.Undo()
	d.Focus()
	tt.Frame()
	pump(func() bool { return f.blame.done && f.blame.version == d.Version() })
	if f.blame.text == "" {
		t.Fatal("unchanged attribution not restored")
	}
	if !a.runCommand("git.blame") || a.settings.Blame {
		t.Fatal("blame command did not toggle")
	}
	tt.Frame()
	if f.blame.text != "" || f.blame.running {
		t.Fatal("disabled blame retained metadata")
	}
	a.runCommand(vscodeCommands["gitlens.toggleLineBlame"])
	if !a.settings.Blame {
		t.Fatal("GitLens alias not connected")
	}
	d.Focus()
	tt.Frame()
	pump(func() bool { return f.blame.done })
	if _, err := workspace.Git(root, "commit", "--amend", "-m", "new summary"); err != nil {
		t.Fatal(err)
	}
	a.refreshRepositoryViews(root)
	d.Focus()
	tt.Frame()
	pump(func() bool { return f.blame.done })
	if !strings.Contains(f.blame.text, " · new summary") {
		t.Fatal("repository refresh kept stale blame", f.blame.text)
	}
}

func TestInlineBlameRejectsLateVersionClosedViewAndWorkspace(t *testing.T) {
	for _, change := range []string{"version", "path", "view", "workspace", "generation", "disabled"} {
		t.Run(change, func(t *testing.T) {
			root := t.TempDir()
			scmFixture(t, root)
			store, err := workspace.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			q := make(chan func(), 32)
			a := &application{store: store, dispatch: func(fn func()) { q <- fn }}
			a.ensureSettings()
			a.addProject(root)
			f := a.fileSpace()
			t.Cleanup(f.close)
			d, err := editor.Open(root, filepath.Join(root, "code.txt"), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(d.Close)
			a.blameLine(f, d, 0, d.Version(), true)
			f.blame.since = time.Now().Add(-blamePause)
			a.blameLine(f, d, 0, d.Version(), true)
			if !f.blame.running {
				t.Fatal("no background read")
			}
			switch change {
			case "version":
				d.SetText("late buffer")
			case "path":
				d.Relocate(root, filepath.Join(root, "renamed.txt"))
			case "view":
				d.CloseView()
			case "workspace":
				f.close()
			case "generation":
				f.invalidateBlame()
			case "disabled":
				a.settings.Blame = false
			}
			deadline := time.NewTimer(15 * time.Second)
			defer deadline.Stop()
			for f.blame.running {
				select {
				case fn := <-q:
					fn()
				case <-deadline.C:
					t.Fatal("blame read did not finish")
				}
			}
			if f.blame.done || f.blame.text != "" {
				t.Fatal("late read published", f.blame.text)
			}
		})
	}
}

func TestBlameTextAndAge(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		age  time.Duration
		want string
	}{{-time.Hour, "just now"}, {time.Second, "just now"}, {time.Minute, "1 minute ago"}, {2 * time.Minute, "2 minutes ago"}, {time.Hour, "1 hour ago"}, {24 * time.Hour, "1 day ago"}, {31 * 24 * time.Hour, "1 month ago"}, {366 * 24 * time.Hour, "1 year ago"}} {
		if got := ago(now.Add(-tc.age), now); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	if blameText(git.Blame{Author: "Nobody"}, now) != "" {
		t.Fatal("uncommitted line named")
	}
	if got := blameText(git.Blame{Commit: "abc", Author: "Author", Time: now, Summary: "subject"}, now); got != "Author, just now · subject" {
		t.Fatal(got)
	}
}

func TestInlineBlameCRLFBuffer(t *testing.T) {
	for _, autocrlf := range []string{"false", "true"} {
		t.Run(autocrlf, func(t *testing.T) {
			root := t.TempDir()
			scmFixture(t, root)
			if _, err := workspace.Git(root, "config", "core.autocrlf", autocrlf); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte("first\r\nsecond\r\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := workspace.Git(root, "add", "code.txt"); err != nil {
				t.Fatal(err)
			}
			if _, err := workspace.Git(root, "commit", "-m", "CRLF base"); err != nil {
				t.Fatal(err)
			}
			a, f, tt, pump := commitHarness(t, root)
			if err := tt.Click("Back to files"); err != nil {
				t.Fatal(err)
			}
			a.openFile(f, filepath.Join(root, "code.txt"))
			pump(func() bool { return f.active != nil })
			d := f.active
			d.Focus()
			tt.Frame()
			pump(func() bool { return f.blame != nil && f.blame.done })
			if !strings.Contains(f.blame.text, " · CRLF base") {
				t.Fatal("unchanged CRLF line lost attribution", f.blame.text)
			}
		})
	}
}
