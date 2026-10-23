// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/git"
)

func TestSCMLivePeriodicDiskChangesReuseManifestAndNewFilesRebuildIt(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	index, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	a, f, _, pump := commitHarness(t, root)
	a.openAllSCMChanges()
	pump(func() bool { return a.activeDiffTab() != nil })
	g := a.activeDiffTab().state
	shown := func(text string) bool {
		if g.review == nil || g.review.reviewLoading || g.review.reviewModel == nil {
			return false
		}
		for _, file := range g.review.reviewModel.Files {
			if file.Path == "code.txt" && file.Layer == "Unstaged" {
				return file.New == text
			}
		}
		return false
	}
	pump(func() bool { return g.live != nil && !g.live.listing && shown("disk\n") })
	base := f.sourceControl()
	refresh := func() {
		t.Helper()
		base.stale = true
		a.followSCM(f)
		pump(func() bool { return !base.running && g.statusRead == base.statusRead })
	}
	refresh()
	s := g.live
	files := &s.files[0]
	status := base.status
	for _, text := range []string{"first update\n", "second update\n"} {
		if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		refresh()
		pump(func() bool { return !s.listing && shown(text) })
		if base.status != status || g.live != s || &s.files[0] != files {
			t.Fatal("same status rebuilt the file manifest or lost the live comparison")
		}
	}
	path := filepath.Join(root, "new-manifest-entry.txt")
	if err := os.WriteFile(path, []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	refresh()
	pump(func() bool {
		for _, file := range s.files {
			if file.spec.entry.Path == path {
				return true
			}
		}
		return false
	})
	if &s.files[0] == files {
		t.Fatal("new Git entry did not replace the cached manifest")
	}
	after, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil || !bytes.Equal(index, after) {
		t.Fatal("read-only refresh changed the index", err)
	}
}

func TestSCMLiveUnchangedManifestRefreshesSavedContentsWithoutReplacingFiles(t *testing.T) {
	root := t.TempDir()
	entry := git.Entry{Path: filepath.Join(root, "file.txt"), X: '.', Y: 'M'}
	idle := &scmLiveFile{spec: liveSpec(root, entry, groupChanges, true), diskEpoch: 7, loaded: true}
	busy := &scmLiveFile{spec: liveSpec(root, git.Entry{Path: filepath.Join(root, "slow.txt"), X: '.', Y: 'M'}, groupChanges, true), diskEpoch: 7, running: true}
	status := &git.Status{Entries: []git.Entry{entry}}
	s := &scmLiveReview{listed: true, status: status, statusRead: 3, dirty: "[]", diskEpoch: 7, files: []*scmLiveFile{idle, busy}, byKey: map[string]*scmLiveFile{idle.spec.key: idle, busy.spec.key: busy}}
	f := &fileWorkspace{root: root}
	before, _ := liveToken(f, s, idle)
	inFlight, _ := liveToken(f, s, busy)
	files := &s.files[0]
	if !s.reuseManifest(status, 4, "[]") {
		t.Fatal("identical file set was not reusable")
	}
	after, _ := liveToken(f, s, idle)
	stillRunning, _ := liveToken(f, s, busy)
	if before == after || after.disk != 8 || stillRunning != inFlight || s.statusRead != 4 || &s.files[0] != files || s.byKey[idle.spec.key] != idle {
		t.Fatal("lost disk refresh, in-flight token or manifest identity")
	}
	if !s.reuseManifest(status, 4, "[]") || s.diskEpoch != 8 {
		t.Fatal("replayed read invalidated content again")
	}
	copy := *status
	if s.reuseManifest(&copy, 5, "[]") || s.reuseManifest(status, 5, "private-buffer-change") || s.diskEpoch != 8 {
		t.Fatal("status/private-buffer change bypassed manifest rebuild")
	}
	s.commit = &git.Commit{Hash: "immutable"}
	if s.reuseManifest(status, 5, "[]") || s.diskEpoch != 8 {
		t.Fatal("historical snapshot entered disk refresh path")
	}
}
