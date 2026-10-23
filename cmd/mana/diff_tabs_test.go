// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Multiple retained diffs/column/restore scenarios adapt pinned Mayoi
// git_test.go TestDiffTab, columns_test.go and app_test.go closed-tab scenarios.
package main

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mana/internal/mayoi/settings"
)

func TestIndependentDiffTabsKeepModelsMoveCloseReopenAndGuards(t *testing.T) {
	root := t.TempDir()
	r, entry, head := scmFixture(t, root)
	index, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	a.openFile(f, entry.Path)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("unsaved in editor\n")
	a.openAllSCMChanges()
	tt.Frame()
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	if err := tt.Click("Keep diff in editor"); err != nil {
		t.Fatal(err)
	}
	first := a.activeDiffTab()
	if first == nil {
		t.Fatal("diff was not retained in editor")
	}
	if f.scm.live != nil || f.scm.reviewRunning {
		t.Fatal("hidden SCM preview kept reading")
	}
	tt.Frame()
	pump(func() bool {
		return first.state.review != nil && !first.state.reviewRunning && first.state.review.reviewModel != nil
	})
	firstView := first.state.review
	if !firstView.reviewOnly || a.hunkAllowed(firstView) || a.sourceIndexAllowed(f) {
		t.Fatal("independent read-only diff bypassed mutation guards")
	}
	if _, active := a.activeDocument(); active != nil || a.activeReview() != firstView {
		t.Fatal("diff command focus targeted hidden editor")
	}
	setReviewLayout(firstView, "split")
	firstView.reviewFull = true
	cm, err := r.CommitInfo(head)
	if err != nil {
		t.Fatal(err)
	}
	a.openSCM()
	a.requestSCMReview(f, scmChoice{key: "commit:" + cm.Hash, commit: &cm, group: groupCommits})
	tt.Frame()
	pump(func() bool { return !f.scm.reviewRunning && f.scm.review.reviewModel != nil })
	a.keepSCMDiffTab()
	second := a.activeDiffTab()
	tt.Frame()
	pump(func() bool {
		return second != nil && second.state.review != nil && !second.state.reviewRunning && second.state.review.reviewModel != nil
	})
	if second == first || second.state.live == first.state.live || second.state.review.data.ID == firstView.data.ID {
		t.Fatal("diff tabs shared cancellation/model identity")
	}
	if second.state.review.reviewInputs[0].New != "base\n" || first.state.review != firstView || firstView.reviewInputs[1].New != d.Text() {
		t.Fatal("SCM commit choice replaced retained working diff")
	}
	if layer, hash := a.reviewLayer(second.state.review, second.state.review.reviewModel.Files[0]); layer != "Commit" || hash != head {
		t.Fatal("historical comment lost its owning commit", layer, hash)
	}
	left := f.currentColumn()
	a.showDiffTab(f, left, first)
	if !a.runCommand("view.moveTabNext") {
		t.Fatal("diff could not move to next column")
	}
	if f.currentColumn() == left || a.activeDiffTab() != first || first.state.review != firstView {
		t.Fatal("moving diff replaced its state")
	}
	tt.Frame()
	if out := os.Getenv("MANA_DIFF_TABS_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if !a.runCommand("file.close") || !first.closed || first.state.live != nil || first.state.ctx.Err() == nil {
		t.Fatal("closing diff left workers active")
	}
	if !a.runCommand("file.reopenClosed") {
		t.Fatal("closed diff could not reopen")
	}
	reopened := a.activeDiffTab()
	if reopened == nil || reopened == first || !reopened.state.choice.all {
		t.Fatal("wrong diff reopened")
	}
	tt.Frame()
	pump(func() bool {
		return reopened.state.review != nil && !reopened.state.reviewRunning && reopened.state.review.reviewModel != nil
	})
	if !reopened.state.review.reviewSplit || !reopened.state.review.reviewFull {
		t.Fatal("reopen lost diff layout")
	}
	if disk, err := os.ReadFile(entry.Path); err != nil || string(disk) != "disk\n" {
		t.Fatal("preview wrote disk", err)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(after, index) {
		t.Fatal("preview wrote index", err)
	}
	if !d.Dirty() || d.Text() != "unsaved in editor\n" {
		t.Fatal("tab lifecycle replaced buffer")
	}
	// Cycling reaches both the retained commit and the existing text tab.
	a.activateColumn(f, left, false)
	a.cycleFile(1)
	a.cycleFile(1)
	if len(f.diffTabs) != 2 {
		t.Fatal("cycling changed tabs")
	}
}

func TestDiffTabStateRestoresWithoutReadingFilesOrLaunchingAgents(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.splitFileRight()
	col := f.currentColumn()
	hash := strings.Repeat("a", 40)
	wrap := true
	for _, ts := range []settings.Tab{{Diff: "mana:all", Layout: "inline"}, {Diff: "commit:" + hash, Layout: "split", Full: true, Wrap: &wrap}} {
		choice, ok := diffChoiceFromState(f, ts)
		if !ok {
			t.Fatal("valid diff state rejected")
		}
		tab := a.addDiffTab(f, col, choice, ts)
		a.showDiffTab(f, col, tab)
	}
	cols, active, _ := a.snapshotFileLayout(f)
	b := &application{project: f.root, showFiles: true, settings: a.settings}
	fresh := &fileWorkspace{root: f.root, layout: &fileLayout{}}
	b.files = map[string]*fileWorkspace{f.root: fresh}
	b.applyFileLayout(fresh, settings.Session{Columns: cols, Column: active}, nil, nil, 0)
	defer func() {
		for _, tab := range fresh.diffTabs {
			tab.close()
		}
	}()
	if len(fresh.diffTabs) != 2 || len(fresh.docs) != 0 || len(fresh.terminals) != 0 {
		t.Fatal("restore read content or launched a process")
	}
	if tab := b.activeDiffTab(); tab == nil || tab.state.choice.commit == nil || tab.state.choice.commit.Hash != hash || !tab.saved.Full || tab.saved.Layout != "split" {
		t.Fatal("active diff state not restored")
	}
	if tab := b.activeDiffTab(); tab.saved.Wrap == nil || !*tab.saved.Wrap || tab.viewState(fresh).Wrap == nil {
		t.Fatal("restoring a lazy diff lost its independent word wrap")
	}
	for _, ts := range []settings.Tab{{Diff: "commit:--help"}, {Diff: "commit:" + strings.Repeat("g", 40)}, {Diff: "index", File: "../escape"}} {
		if _, ok := diffChoiceFromState(f, ts); ok {
			t.Fatal("unsafe saved diff accepted", ts)
		}
	}
	legacy := &diffTab{saved: settings.Tab{Diff: "head", Split: true}, state: &scmState{choice: scmChoice{all: true}, review: newSCMReview(f.root)}}
	setReviewLayout(legacy.state.review, "")
	if saved := legacy.viewState(f); saved.Split || saved.Layout != "" {
		t.Fatal("legacy split flag overrode the user's automatic layout", saved)
	}
}

func TestIndependentDiffCloseRejectsAlreadyQueuedRead(t *testing.T) {
	root := t.TempDir()
	r, entry, head := scmFixture(t, root)
	f := &fileWorkspace{root: root}
	canonical := f.sourceControl()
	defer canonical.cancel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g := &scmState{ctx: ctx, cancel: cancel}
	spec := liveSpec(root, entry, groupChanges, false)
	file := &scmLiveFile{spec: spec}
	s := &scmLiveReview{owner: g, repo: r, head: head, byKey: map[string]*scmLiveFile{spec.key: file}}
	g.live = s
	q := make(chan func(), 1)
	a := &application{dispatch: func(fn func()) { q <- fn }}
	a.readLiveSCM(f, s, file)
	select {
	case publish := <-q:
		g.stopLive()
		publish()
	case <-time.After(10 * time.Second):
		t.Fatal("independent read did not finish")
	}
	if file.loaded || canonical.live != nil || g.live != nil {
		t.Fatal("closed independent read published into another owner")
	}
}
