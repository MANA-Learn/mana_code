// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSCMLiveEpochPreservesReadCompletionCadence(t *testing.T) {
	for _, mode := range []string{"periodic", "head-change"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			repo, entry, _ := scmFixture(t, root)
			indexPath := filepath.Join(repo.Dir, "index")
			before, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			status, err := repo.Status()
			if err != nil {
				t.Fatal(err)
			}
			f := &fileWorkspace{root: root}
			g := f.sourceControl()
			g.repo, g.status = repo, status
			file := &scmLiveFile{spec: liveSpec(root, entry, groupChanges, true), diskEpoch: 1}
			s := &scmLiveReview{owner: g, repo: repo, head: status.Head, status: status, statusRead: 1, listed: true, dirty: "[]", diskEpoch: 1, files: []*scmLiveFile{file}, byKey: map[string]*scmLiveFile{file.spec.key: file}}
			g.live = s
			q := make(chan func(), 8)
			a := &application{dispatch: func(fn func()) { q <- fn }}
			t.Cleanup(func() {
				g.cancel()
				if file.timer != nil {
					file.timer.Stop()
				}
			})
			await := func() func() {
				t.Helper()
				select {
				case fn := <-q:
					return fn
				case <-time.After(10 * time.Second):
					t.Fatal("actual diff read did not finish")
					return nil
				}
			}
			a.readLiveSCM(f, s, file)
			publish := await()
			for read := uint64(2); read <= 4; read++ {
				if !s.reuseManifest(status, read, "[]") {
					t.Fatal("same manifest rejected")
				}
			}
			if file.diskEpoch != 1 || !file.running {
				t.Fatal("polls changed the pending read token")
			}
			if mode == "head-change" {
				s.gitEpoch++
			}
			publish()
			if file.running || s.running != 0 {
				t.Fatal("completed read still owns an IO slot")
			}
			if mode == "head-change" {
				if file.loaded {
					t.Fatal("old HEAD result published")
				}
			} else {
				if !file.loaded || file.input.New != "disk\n" {
					t.Fatal("periodic polling discarded a valid completed read", file.input.New)
				}
				tokenAfterCompletion, _ := liveToken(f, s, file)
				if tokenAfterCompletion != file.have {
					t.Fatal("polls collected during the busy read triggered another read without a new completed poll")
				}
				if err := os.WriteFile(entry.Path, []byte("newer disk\n"), 0600); err != nil {
					t.Fatal(err)
				}
				if !s.reuseManifest(status, 5, "[]") {
					t.Fatal("new periodic read was lost")
				}
				file.started = time.Now().Add(-time.Second)
				a.readLiveSCM(f, s, file)
				await()()
				if !file.loaded || file.input.New != "newer disk\n" {
					t.Fatal("idle read missed the latest disk epoch", file.input.New)
				}
			}
			after, err := os.ReadFile(indexPath)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("read-only diff changed the index", err)
			}
		})
	}
}
