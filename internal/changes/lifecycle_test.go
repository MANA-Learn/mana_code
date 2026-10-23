// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package changes

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mana/internal/workspace"
)

func stopMonitor(t *testing.T, m *Monitor) {
	t.Helper()
	m.Close()
	select {
	case <-m.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("watcher did not release after close")
	}
}

// Bounded repeated use with real filesystem notifications and Git worktrees.
// This is not a substitute for multi-day use or a process memory-leak proof.
func TestRepeatedSessionMonitorsFollowExternalSavesAndKeepSource(t *testing.T) {
	root := t.TempDir()
	gitOK(t, root, "init")
	gitOK(t, root, "config", "user.name", "Lifecycle test")
	gitOK(t, root, "config", "user.email", "lifecycle@local")
	write(t, filepath.Join(root, "code.txt"), "committed baseline\n")
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "baseline")
	// Dirty source content must not be imported into either isolated session.
	write(t, filepath.Join(root, "code.txt"), "source private changes\n")
	sourceIndex, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	sourceHead, err := workspace.Git(root, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sessions := make([]*workspace.Session, 2)
	for i := range sessions {
		sessions[i], err = store.Create(root, fmt.Sprintf("lifecycle-%d", i))
		if err != nil {
			t.Fatal(err)
		}
	}
	var sessionIndexPaths [2]string
	var sessionIndexes, sessionHeads [2][]byte
	for i, session := range sessions {
		indexPath, err := workspace.Git(session.Dir, "rev-parse", "--git-path", "index")
		if err != nil {
			t.Fatal(err)
		}
		path := strings.TrimSpace(string(indexPath))
		if !filepath.IsAbs(path) {
			path = filepath.Join(session.Dir, path)
		}
		sessionIndexPaths[i] = path
		sessionIndexes[i], err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sessionHeads[i], err = workspace.Git(session.Dir, "rev-parse", "HEAD")
		if err != nil {
			t.Fatal(err)
		}
	}
	var reads atomic.Int64
	for cycle := 0; cycle < 12; cycle++ {
		var monitors [2]*Monitor
		var results [2]chan Result
		for i, session := range sessions {
			results[i] = make(chan Result, 64)
			out := results[i]
			monitors[i], err = Start(context.Background(), session.Dir, func() (string, error) {
				reads.Add(1)
				return store.ReadDiff(session)
			}, func(r Result) { out <- r })
			if err != nil {
				t.Fatal(err)
			}
			m := monitors[i]
			t.Cleanup(m.Close)
			initial := "No changes"
			if cycle > 0 {
				initial = fmt.Sprintf("session-%d-cycle-%d", i, cycle-1)
			}
			await(t, out, initial)
		}
		for i, session := range sessions {
			otherPath := filepath.Join(sessions[1-i].Dir, "code.txt")
			otherBefore, err := os.ReadFile(otherPath)
			if err != nil {
				t.Fatal(err)
			}
			marker := fmt.Sprintf("session-%d-cycle-%d", i, cycle)
			// An external editor's replace-on-save, followed by request bursts.
			temp := filepath.Join(session.Dir, "external-save.tmp")
			write(t, temp, marker+"\n")
			if err := os.Rename(temp, filepath.Join(session.Dir, "code.txt")); err != nil {
				t.Fatal(err)
			}
			if cycle%3 == 0 {
				dir := filepath.Join(session.Dir, fmt.Sprintf("nested-%d", cycle))
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				write(t, filepath.Join(dir, "new.txt"), marker+" nested\n")
			}
			await(t, results[i], marker)
			// Verify the filesystem event before explicit refreshes, so the
			// burst cannot hide a lost automatic notification.
			for n := 0; n < 20; n++ {
				monitors[i].Request()
			}
			otherAfter, err := os.ReadFile(otherPath)
			if err != nil || !bytes.Equal(otherBefore, otherAfter) {
				t.Fatal("peer session modified", err)
			}
		}
		for _, m := range monitors {
			stopMonitor(t, m)
			m.Request()
			m.Close()
		}
		count := reads.Load()
		// A request after Done must not revive the closed monitor.
		for _, m := range monitors {
			m.Request()
		}
		if reads.Load() != count {
			t.Fatal("closed monitor resumed")
		}
	}
	if data, err := os.ReadFile(filepath.Join(root, "code.txt")); err != nil || string(data) != "source private changes\n" {
		t.Fatal("source contents changed", err)
	}
	if data, err := os.ReadFile(filepath.Join(root, ".git", "index")); err != nil || !bytes.Equal(data, sourceIndex) {
		t.Fatal("source index changed", err)
	}
	if head, err := workspace.Git(root, "rev-parse", "HEAD"); err != nil || !bytes.Equal(head, sourceHead) {
		t.Fatal("source HEAD changed", err)
	}
	for i, session := range sessions {
		if data, err := os.ReadFile(sessionIndexPaths[i]); err != nil || !bytes.Equal(data, sessionIndexes[i]) {
			t.Fatal("session index changed", i, err)
		}
		if head, err := workspace.Git(session.Dir, "rev-parse", "HEAD"); err != nil || !bytes.Equal(head, sessionHeads[i]) {
			t.Fatal("session HEAD changed", i, err)
		}
	}
	t.Logf("12 cycles, 24 monitor lifetimes, 24 external saves, 480 refresh requests; reads=%d", reads.Load())
}

func TestCloseDuringReadSuppressesLatePublication(t *testing.T) {
	root := t.TempDir()
	gitOK(t, root, "init")
	started, release := make(chan struct{}), make(chan struct{})
	results := make(chan Result, 1)
	m, err := Start(context.Background(), root, func() (string, error) {
		close(started)
		<-release
		return "late read", nil
	}, func(r Result) { results <- r })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	select {
	case <-started:
	case <-time.After(8 * time.Second):
		close(release)
		t.Fatal("read never started")
	}
	m.Close()
	close(release)
	stopMonitor(t, m)
	select {
	case result := <-results:
		t.Fatal("closed monitor published late result", strings.TrimSpace(result.Diff))
	default:
	}
}
