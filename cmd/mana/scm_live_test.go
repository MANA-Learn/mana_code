// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Buffer/near-file scenarios extend Mayoi git_test.go TestDiffTab and
// TestDiffScrollsToTheFileChosen at the UPSTREAM.md pin.
package main

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSCMLiveUnsavedOnlyUndoKeepsDiskIndexAndGuards(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "only-buffer.txt")
	base := "one\ntwo\nthree\n"
	if err := os.WriteFile(path, []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "only-buffer.txt"}, {"commit", "-m", "buffer base"}} {
		if _, err := workspace.Git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	index, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("one\n未保存\nthree\n")
	if !a.runCommand("git.openChanges") {
		t.Fatal("Open Changes unavailable")
	}
	g := requireChangesTab(t, a)
	shown := func(text string) bool {
		if g.review == nil || g.review.reviewLoading || g.review.reviewModel == nil {
			return false
		}
		for _, in := range g.review.reviewModel.Files {
			if in.Path == "only-buffer.txt" && in.Layer == "Unstaged" {
				return in.New == text
			}
		}
		return false
	}
	pump(func() bool { return shown(d.Text()) && g.revealPath == "" && g.review.reviewRevealPath == "" })
	if a.sourceIndexAllowed(f) {
		t.Fatal("live buffer preview bypassed dirty-buffer mutation guard")
	}
	d.SetText("one\nlatest\nthree\n")
	tt.Frame()
	pump(func() bool { return shown("one\nlatest\nthree\n") })
	if !d.Undo() {
		t.Fatal("buffer edit was not undoable")
	}
	tt.Frame()
	pump(func() bool { return shown("one\n未保存\nthree\n") })
	if !d.Undo() {
		t.Fatal("original edit was not undoable")
	}
	tt.Frame()
	pump(func() bool {
		if d.Dirty() || g.live == nil || g.live.listing || g.review.reviewLoading {
			return false
		}
		for _, in := range g.review.reviewInputs {
			if in.Path == "only-buffer.txt" {
				return false
			}
		}
		return true
	})
	if after, err := os.ReadFile(path); err != nil || string(after) != base {
		t.Fatal("preview wrote buffer to disk", err)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(after, index) {
		t.Fatal("preview changed index", err)
	}
}

func TestSCMLiveDropsSupersededBufferAndClosedSelection(t *testing.T) {
	for _, mode := range []string{"version", "closed"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			r, entry, _ := scmFixture(t, root)
			d, err := editor.Open(root, entry.Path, func() {})
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			f := &fileWorkspace{root: root, docs: []*editor.Document{d}}
			g := f.sourceControl()
			defer g.cancel()
			file := &scmLiveFile{spec: liveSpec(root, entry, groupChanges, false)}
			s := &scmLiveReview{repo: r, files: []*scmLiveFile{file}, byKey: map[string]*scmLiveFile{file.spec.key: file}}
			g.live = s
			defer f.stopLiveSCM()
			q := make(chan func(), 16)
			a := &application{dispatch: func(fn func()) { q <- fn }}
			wait := func() {
				t.Helper()
				select {
				case fn := <-q:
					fn()
				case <-time.After(10 * time.Second):
					t.Fatal("lazy read timed out")
				}
			}
			d.SetText("old snapshot\n")
			a.readLiveSCM(f, s, file)
			var callback func()
			select {
			case callback = <-q:
			case <-time.After(10 * time.Second):
				t.Fatal("read timed out")
			}
			if mode == "version" {
				d.SetText("new snapshot\n")
			} else {
				f.stopLiveSCM()
			}
			callback()
			if file.loaded {
				t.Fatal("superseded buffer/closed view accepted a late read")
			}
			if mode == "version" {
				a.readLiveSCM(f, s, file)
				wait()
				if !file.loaded || file.input.New != "new snapshot\n" || d.Text() != "new snapshot\n" {
					t.Fatal("fresh snapshot did not publish")
				}
			}
		})
	}
}

func TestSCMLiveMoreThanTwoThousandFilesUsesViewportReads(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	const count = 2005
	for i := range count {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("many-%04d.txt", i)), []byte("new\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Review all changes"); err != nil {
		t.Fatal(err)
	}
	g := scmDisplayed(a, f)
	pump(func() bool {
		return g.live != nil && !g.reviewRunning && g.review != nil && !g.review.reviewLoading && g.review.reviewModel != nil && len(g.review.reviewModel.Files) == count+2
	})
	loaded := 0
	for _, file := range g.live.files {
		if file.loaded {
			loaded++
		}
	}
	if loaded > 64 || g.live.running > scmDiffReads {
		t.Fatal("eager/unbounded file reads", loaded, g.live.running)
	}
	far := g.live.byKey["false\x00many-2004.txt"]
	if far == nil || far.loaded || far.running {
		t.Fatal("far file was omitted or eagerly read")
	}
	for i, row := range g.review.reviewRows() {
		if row.Kind == "file" && g.review.reviewModel.Files[row.File].Path == "many-2004.txt" {
			g.review.reviewCursor = i
			g.review.reviewList.ScrollTo(i, ui.Start)
			break
		}
	}
	tt.Frame()
	a.openReviewFile(g.review)
	pump(func() bool { return f.active != nil && filepath.Base(f.active.Path()) == "many-2004.txt" })
	if !a.scmVisible || !f.scm.editor || f.active.Text() != "new\n" {
		t.Fatal("unloaded file header could not open its working file")
	}
}

func TestSCMLiveHistoricalCommitIsLazyAndImmutable(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	for i := range 40 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("history-%02d.txt", i)), []byte("historical\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "historical files"}} {
		if _, err := workspace.Git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	cm, err := r.CommitInfo("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	a.requestSCMReview(f, scmChoice{key: cm.Hash, group: groupCommits, commit: &cm})
	g := f.sourceControl()
	pump(func() bool { return g.live != nil && !g.reviewRunning && g.review.reviewModel != nil })
	s := g.live
	far := s.byKey["false\x00history-39.txt"]
	if far == nil || far.loaded || far.running {
		t.Fatal("historical files were eagerly read or omitted")
	}
	g.revealPath = "history-39.txt"
	tt.Frame()
	pump(func() bool { return far.loaded && !g.reviewRunning })
	if far.input.OldExists || far.input.New != "historical\n" {
		t.Fatal("historical parent sides", far.input)
	}
	before := far.have
	s.gitEpoch++
	if err := os.WriteFile(far.spec.entry.Path, []byte("working tree changed\n"), 0644); err != nil {
		t.Fatal(err)
	}
	token, snapshot := liveToken(f, s, far)
	if token != before || snapshot != nil {
		t.Fatal("immutable commit depends on working tree or HEAD")
	}
	a.refreshSCM()
	tt.Frame()
	pump(func() bool { return !g.running && !g.reviewRunning })
	if g.live != s || far.input.New != "historical\n" {
		t.Fatal("refresh replaced immutable historical contents")
	}
}

func TestSCMLivePeriodicManifestCoalescesInFlightDiskRead(t *testing.T) {
	root := t.TempDir()
	entry := git.Entry{Path: filepath.Join(root, "file.txt"), X: '.', Y: 'M'}
	file := &scmLiveFile{spec: liveSpec(root, entry, groupChanges, true), running: true, diskEpoch: 1}
	s := &scmLiveReview{diskEpoch: 1, byKey: map[string]*scmLiveFile{file.spec.key: file}}
	f := &fileWorkspace{root: root, scm: &scmState{live: s, status: &git.Status{Entries: []git.Entry{entry}}, choice: scmChoice{all: true, key: "all"}}}
	q := make(chan func(), 4)
	a := &application{dispatch: func(fn func()) { q <- fn }}
	a.listLiveSCM(f, s, nil, "[]")
	select {
	case fn := <-q:
		fn()
	case <-time.After(time.Second):
		t.Fatal("manifest timed out")
	}
	if s.diskEpoch == 1 || file.diskEpoch != 1 {
		t.Fatal("periodic status invalidated in-flight disk read")
	}
}

func TestSCMLiveLargeCRLFFileUsesUnicodeBufferWithoutOldLineCap(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	var text strings.Builder
	for i := range 100000 {
		fmt.Fprintf(&text, "row %06d\n", i)
	}
	base := text.String()
	path := filepath.Join(root, "large.txt")
	disk := strings.ReplaceAll(base, "\n", "\r\n")
	if err := os.WriteFile(path, []byte(disk), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "large.txt"}, {"commit", "-m", "large CRLF base"}} {
		if _, err := workspace.Git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	index, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	d := f.active
	changed := strings.Replace(base, "row 050000\n", "行 050000 🍀\n", 1)
	d.SetText(changed)
	started := time.Now()
	if !a.runCommand("git.openChanges") {
		t.Fatal("Open Changes unavailable")
	}
	g := requireChangesTab(t, a)
	pump(func() bool {
		if g.review == nil || g.review.reviewLoading || g.review.reviewModel == nil {
			return false
		}
		for _, file := range g.review.reviewModel.Files {
			if file.Path == "large.txt" {
				return file.Note == "" && file.New == changed && len(file.Hunks) == 1 && len(file.NewLines) == 100000
			}
		}
		return false
	})
	t.Logf("100k-line CRLF → Unicode buffer diff ready in %s", time.Since(started))
	if !d.Dirty() || !d.UsesCRLF() {
		t.Fatal("large preview changed buffer encoding/state")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != disk {
		t.Fatal("large preview wrote disk", err)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(after, index) {
		t.Fatal("large preview changed index", err)
	}
}
