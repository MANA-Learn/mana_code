// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi diffview.go showCommit/previewCommit and columnlock_test.go
// commit-preview scenarios to MANA's SCM list and retained workspaces.
package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func TestSCMCommitPreviewKeepsListReplacesSlotAndEnterRetains(t *testing.T) {
	a, f, doc, tt, pump := keyEditor(t)
	doc.SetText("private unsaved\n")
	if err := os.WriteFile(filepath.Join(f.root, "other.txt"), []byte("second\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(f.root, "add", "other.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(f.root, "commit", "-qm", "second"); err != nil {
		t.Fatal(err)
	}
	a.openSCM()
	pump(func() bool { return f.scm != nil && !f.scm.running && len(f.scm.history) >= 2 })
	g := f.scm
	index, err := os.ReadFile(filepath.Join(g.repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	var first *diffTab
	for i, cm := range g.history[:2] {
		if err := tt.Click("Commit " + cm.Short() + ": " + cm.Subject); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		t.Logf("commit click %d: choice=%s editor=%v tabs=%d", i, g.choice.key, g.editor, len(f.diffTabs))
		pump(func() bool {
			tab := a.activeDiffTab()
			return tab != nil && tab.state.choice.commit != nil && tab.state.choice.commit.Hash == cm.Hash && tab.state.review != nil && tab.state.review.reviewModel != nil && !tab.state.reviewRunning
		})
		tab := a.activeDiffTab()
		if !a.scmVisible || !g.editor || len(f.diffTabs) != 1 || f.currentColumn().transient.diff != tab || !tt.Focused("SCM entries") {
			t.Fatal("commit preview lost SCM list focus or did not replace its slot", i, a.scmVisible, g.editor, len(f.diffTabs), f.currentColumn().transient.diff == tab, tt.Focused("SCM entries"), g.focusList)
		}
		if a.activeReview() != tab.state.review || a.wrapReviewTarget() != tab.state.review || a.hunkAllowed(tab.state.review) {
			t.Fatal("commands reached a hidden review or allowed mutation")
		}
		// Refreshing adds/removes a sibling above the list. Its identity and
		// focus must remain stable, and the refresh must keep editor mode.
		g.stale = true
		a.followSCM(f)
		tt.Frame()
		if !tt.Focused("SCM entries") {
			t.Fatal("refresh progress changed the SCM list's focus identity")
		}
		pump(func() bool { return !g.running })
		if !g.editor || !tt.Focused("SCM entries") || a.activeDiffTab() != tab {
			t.Fatal("SCM refresh hid the editor preview or lost list focus")
		}
		if i == 0 {
			first = tab
		} else if first == tab || !first.closed || first.state.ctx.Err() == nil {
			t.Fatal("replaced commit preview retained its worker")
		}
	}
	if !a.runCommand("view.wordWrapTab") || !a.reviewWraps(a.activeReview()) {
		t.Fatal("SCM editor diff wrap command did not reach its visible tab")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	kept := a.activeDiffTab()
	if f.currentColumn().transient != (columnTab{}) || tt.Focused("SCM entries") || !a.scmVisible {
		t.Fatal("Enter did not retain and focus the commit tab beside SCM")
	}
	a.showCommitTab(f, g.history[0], false)
	pump(func() bool {
		tab := a.activeDiffTab()
		return tab != nil && tab.state.review != nil && tab.state.review.reviewModel != nil && !tab.state.reviewRunning
	})
	if len(f.diffTabs) != 2 || kept.closed {
		t.Fatal("new preview replaced a retained commit tab")
	}
	if out := os.Getenv("MANA_SCM_COMMIT_TABS_SHOT"); out != "" {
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
	if after, err := os.ReadFile(filepath.Join(g.repo.Dir, "index")); err != nil || !bytes.Equal(index, after) || doc.Text() != "private unsaved\n" || !doc.Dirty() {
		t.Fatal("commit preview changed index or private buffer", err)
	}
	// Existing retained commit is reused and never demoted by a preview click.
	a.showCommitTab(f, *kept.state.choice.commit, false)
	if a.activeDiffTab() != kept || f.currentColumn().transient.diff == kept {
		t.Fatal("retained commit was duplicated or demoted")
	}
	a.activateMixedTab(f, f.currentColumn(), columnTab{doc: doc})
	if !a.scmVisible || a.activeReview() != nil || !a.runCommand("view.wordWrapTab") || doc.WrapOverride(a.settings.WrapGen) == nil {
		t.Fatal("SCM editor text commands reached a hidden diff or lost the list")
	}
}

func TestSCMOpenWorkingFileKeepsSidebarAndPrivateBufferLocalAndSSH(t *testing.T) {
	for _, network := range []bool{false, true} {
		name := "local"
		if network {
			name = "ssh"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if network {
				root = sshtest.Start(t).Dir
			}
			repo, entry, head := scmFixture(t, root)
			indexPath := filepath.Join(repo.Dir, "index")
			index, err := vfs.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			a, f, tt, pump := commitHarness(t, root)
			commit, err := repo.CommitInfo(head)
			if err != nil {
				t.Fatal(err)
			}
			tab := a.showCommitTab(f, commit, false)
			pump(func() bool {
				return tab.state.review != nil && !tab.state.reviewRunning && tab.state.review.reviewModel != nil
			})
			open := func() {
				t.Helper()
				if tab := a.activeDiffTab(); tab != nil && tab.state.review != nil {
					if tab.state.review.reviewGeometry.width <= 0 {
						t.Fatal("cached diff did not reflow to its mounted viewport")
					}
				}
				if err := tt.Click("Open file"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				pump(func() bool { return f.active != nil && a.activeDiffTab() == nil })
				if !a.scmVisible || !f.scm.editor || f.active.Root != root || f.active.Path() != entry.Path {
					t.Fatal("Open file lost SCM or changed the document's IO root")
				}
				if f.scm.live != nil || f.scm.reviewRunning {
					t.Fatal("hidden standalone SCM review kept reading after Open file")
				}
			}
			open()
			doc := f.active
			if doc.Text() != "disk\n" {
				t.Fatal("commit Open file opened historical bytes instead of working file")
			}
			doc.SetText("private working buffer\n")
			a.showCommitTab(f, commit, true)
			tt.Frame()
			open()
			if f.active != doc || !doc.Dirty() || doc.Text() != "private working buffer\n" || !a.runCommand("view.wordWrapTab") {
				t.Fatal("return from commit lost the private buffer or editor commands")
			}
			// The existing single-file SCM review promotes to the same editor.
			a.requestSCMReview(f, scmChoice{key: scmEntryKey(groupChanges, entry.Path), entry: &entry, group: groupChanges})
			tt.Frame()
			pump(func() bool { return f.scm.review != nil && !f.scm.reviewRunning && f.scm.review.reviewModel != nil })
			open()
			if f.active != doc || doc.Text() != "private working buffer\n" {
				t.Fatal("single-file SCM open replaced the shared buffer")
			}
			if after, err := vfs.ReadFile(indexPath); err != nil || !bytes.Equal(index, after) {
				t.Fatal("browsing changed index", err)
			}
			if disk, err := vfs.ReadFile(entry.Path); err != nil || string(disk) != "disk\n" {
				t.Fatal("browsing changed disk", err)
			}
		})
	}
}

func TestSCMFileOpenLateReadDoesNotReopenSidebar(t *testing.T) {
	a, f, original, _, pump := keyEditor(t)
	path := filepath.Join(f.root, "later.txt")
	if err := os.WriteFile(path, []byte("later\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openSCM()
	a.openFile(f, path)
	// UI callbacks cannot run before the pump: this is a deterministic
	// navigation away while the document read is still outstanding.
	a.scmVisible = false
	pump(func() bool { return !f.opening[path] })
	if a.scmVisible || f.scm.editor || f.active.Path() != path || original.ViewClosed() {
		t.Fatal("late open changed the user's sidebar choice or another view")
	}
}

func TestSCMCommitPreviewRespectsLockedReferenceAndReplacesCleanText(t *testing.T) {
	a, f, doc, _, pump := keyEditor(t)
	a.openSCM()
	pump(func() bool { return f.scm != nil && !f.scm.running && len(f.scm.history) > 0 })
	commit := f.scm.history[0]
	locked := f.currentColumn()
	a.toggleColumnLock(f, locked)
	path := filepath.Join(f.root, "preview.txt")
	os.WriteFile(path, []byte("clean preview\n"), 0600)
	a.openFileRoot(f, path, "", true)
	pump(func() bool { return !f.opening[path] })
	owner := f.currentColumn()
	previous := owner.transient.doc
	if previous == nil || owner == locked {
		t.Fatal("fixture did not open a preview in the working column")
	}
	tab := a.showCommitTab(f, commit, false)
	if f.currentColumn() != owner || owner.transient.diff != tab || !previous.ViewClosed() || !locked.locked || locked.active != doc || doc.ViewClosed() || len(f.closedTabs) != 0 {
		t.Fatal("commit preview changed locked reference or retained clean text preview")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("replacing preview removed the file", err)
	}
}
