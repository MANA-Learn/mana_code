// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Conflict fixtures adapted from Mayoi internal/git/git_test.go at the
// UPSTREAM.md pin; MANA adds checkpoint, stale, isolation and SSH coverage.
package sourcecontrol

import (
	"encoding/json"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Actual Git conflict fixtures adapted from Mayoi internal/git/git_test.go
// TestConflictContinueAbort/TestRebaseConflict, pinned in UPSTREAM.md.
func operationFixture(t *testing.T, op git.Op) (*Manager, *git.Repo, string) {
	t.Helper()
	m, r := fixture(t, true)
	return m, r, operationConflict(t, r, op)
}

func operationConflict(t *testing.T, r *git.Repo, op git.Op) string {
	t.Helper()
	put := func(text string) {
		t.Helper()
		if _, err := vfs.WriteFile(r.Abs("a.txt"), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	base := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	run(t, r.Root, "checkout", "-b", "topic")
	put("topic\n")
	run(t, r.Root, "commit", "-am", "topic")
	topic := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	run(t, r.Root, "checkout", "main")
	put("main\n")
	run(t, r.Root, "commit", "-am", "main")
	before := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	args := []string{string(op), "topic"}
	if op == git.OpRevert {
		// Reverting the topic change onto a different edit conflicts.
		args = []string{"revert", topic}
	} else if op == git.OpRebase {
		args = []string{"rebase", "--onto", "topic", base, "main"}
	}
	if _, err := workspace.Git(r.Root, args...); err == nil {
		t.Fatal("fixture did not conflict", args)
	}
	if got, err := r.CurrentOperation(); err != nil || got != op {
		t.Fatal("wrong operation", got, err)
	}
	return before
}

func TestSourceOperationRepeatedConflictAndOtherSession(t *testing.T) {
	m, r := fixture(t, true)
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Create(r.Root, "untouched agent")
	if err != nil {
		t.Fatal(err)
	}
	write(t, other.Dir, "a.txt", []byte("agent work\n"))
	run(t, r.Root, "checkout", "-b", "topic")
	for _, text := range []string{"topic one\n", "topic two\n"} {
		write(t, r.Root, "a.txt", []byte(text))
		run(t, r.Root, "commit", "-am", strings.TrimSpace(text))
	}
	run(t, r.Root, "checkout", "main")
	write(t, r.Root, "a.txt", []byte("main\n"))
	run(t, r.Root, "commit", "-am", "main")
	if _, err := workspace.Git(r.Root, "rebase", "main", "topic"); err == nil {
		t.Fatal("missing conflict")
	}
	write(t, r.Root, "a.txt", []byte("first resolved\n"))
	run(t, r.Root, "add", "a.txt")
	p, err := m.PreviewOperation(r, git.OpRebase, false, "")
	if err != nil {
		t.Fatal(err)
	}
	result, err := m.ApplyOperation(r, p)
	if err != nil || !result.Conflicts || result.Remaining != git.OpRebase {
		t.Fatal("next conflict not recognized", result, err)
	}
	data, _ := os.ReadFile(result.Recovery)
	var record operationJournal
	if err := json.Unmarshal(data, &record); err != nil || !record.Stopped || record.Complete {
		t.Fatal("wrong paused record", record, err)
	}
	write(t, r.Root, "a.txt", []byte("second resolved\n"))
	run(t, r.Root, "add", "a.txt")
	p, err = m.PreviewOperation(r, git.OpRebase, false, "")
	if err != nil {
		t.Fatal(err)
	}
	result, err = m.ApplyOperation(r, p)
	if err != nil || result.Remaining != "" {
		t.Fatal(result, err)
	}
	if got, _ := os.ReadFile(filepath.Join(other.Dir, "a.txt")); string(got) != "agent work\n" {
		t.Fatal("other session changed")
	}
}

func TestSourceOperationIgnoredCollisionCheckpointAndStale(t *testing.T) {
	m, r, _ := operationFixture(t, git.OpMerge)
	// Build a target tree containing a path absent from the current index.
	target := filepath.Join(t.TempDir(), "target")
	run(t, r.Root, "worktree", "add", "--detach", target, "HEAD")
	write(t, target, "ignored.bin", []byte("tracked in target\n"))
	run(t, target, "add", "ignored.bin")
	run(t, target, "commit", "-m", "target file")
	id := strings.TrimSpace(run(t, target, "rev-parse", "HEAD"))
	run(t, r.Root, "update-ref", "ORIG_HEAD", id)
	write(t, r.Dir, "info/exclude", []byte("ignored.bin\n"))
	write(t, r.Root, "ignored.bin", []byte("precious local bytes\n"))
	p, err := m.PreviewOperation(r, git.OpMerge, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(p.before.Files["ignored.bin"].Data); got != "precious local bytes\n" {
		t.Fatal("ignored collision omitted", got)
	}
	write(t, r.Root, "ignored.bin", []byte("late ignored edit\n"))
	if _, err := m.ApplyOperation(r, p); err == nil {
		t.Fatal("changed ignored collision accepted")
	}
	if got, _ := os.ReadFile(r.Abs("ignored.bin")); string(got) != "late ignored edit\n" {
		t.Fatal("refusal lost ignored content")
	}
}

func TestSourceOperationSSH(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.name", "operation test"}, {"config", "user.email", "source@mana.local"}, {"config", "core.autocrlf", "false"}, {"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", "/nonexistent-mana-hooks"}} {
		run(t, root, args...)
	}
	if _, err := vfs.WriteFile(filepath.Join(root, "a.txt"), []byte("base\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run(t, root, "add", ".")
	run(t, root, "commit", "-m", "base")
	r, err := git.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	before := operationConflict(t, r, git.OpMerge)
	m := &Manager{Dir: t.TempDir()}
	p, err := m.PreviewOperation(r, git.OpMerge, true, "")
	if err != nil {
		t.Fatal(err)
	}
	result, err := m.ApplyOperation(r, p)
	if err != nil || result.Remaining != "" || strings.TrimSpace(run(t, root, "rev-parse", "HEAD")) != before {
		t.Fatal(result, err)
	}
	if _, err := workspace.Git(root, "merge", "topic"); err == nil {
		t.Fatal("missing remote conflict")
	}
	if _, err := vfs.WriteFile(r.Abs("a.txt"), []byte("remote resolution\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run(t, root, "add", "a.txt")
	p, err = m.PreviewOperation(r, git.OpMerge, false, "SSH continued")
	if err != nil {
		t.Fatal(err)
	}
	result, err = m.ApplyOperation(r, p)
	if err != nil || result.Remaining != "" || strings.TrimSpace(run(t, root, "log", "-1", "--format=%B")) != "SSH continued" {
		t.Fatal(result, err)
	}
}

func TestSourceOperationContinueAbort(t *testing.T) {
	for _, op := range []git.Op{git.OpMerge, git.OpCherryPick, git.OpRevert, git.OpRebase} {
		for _, abort := range []bool{false, true} {
			name := string(op) + "/continue"
			if abort {
				name = string(op) + "/abort"
			}
			t.Run(name, func(t *testing.T) {
				m, r, before := operationFixture(t, op)
				if !abort {
					if _, err := m.PreviewOperation(r, op, false, ""); err == nil {
						t.Fatal("unresolved continuation allowed")
					}
					write(t, r.Root, "a.txt", []byte("resolved\n"))
					run(t, r.Root, "add", "a.txt")
				}
				message := "MANA resolved operation"
				p, err := m.PreviewOperation(r, op, abort, message)
				if err != nil {
					t.Fatal(err)
				}
				made, err := m.ApplyOperation(r, p)
				if err != nil || made.Remaining != "" || made.Recovery == "" {
					t.Fatal(made, err)
				}
				data, err := os.ReadFile(made.Recovery)
				var j operationJournal
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(data, &j); err != nil || !j.Ran || !j.Complete || j.Head != p.before.Head || j.Operation != op || j.Abort != abort || !j.Index.Exists || !j.Metadata["HEAD"].Exists {
					t.Fatal("incomplete checkpoint", j, err)
				}
				if abort {
					if got := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD")); got != before {
						t.Fatal("abort HEAD", got, before)
					}
					if got, _ := os.ReadFile(r.Abs("a.txt")); string(got) != "main\n" {
						t.Fatal("abort bytes", string(got))
					}
				} else {
					if got := run(t, r.Root, "show", "HEAD:a.txt"); got != "resolved\n" {
						t.Fatal("resolved content lost", got)
					}
					if op != git.OpRebase && strings.TrimSpace(run(t, r.Root, "log", "-1", "--format=%B")) != message {
						t.Fatal("custom continuation message lost")
					}
				}
			})
		}
	}
}

func TestSourceOperationStaleAndForeignLock(t *testing.T) {
	for _, change := range []string{"index", "file", "metadata", "autostash", "lock", "head"} {
		t.Run(change, func(t *testing.T) {
			m, r, _ := operationFixture(t, git.OpMerge)
			p, err := m.PreviewOperation(r, git.OpMerge, true, "")
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "file":
				write(t, r.Root, "a.txt", []byte("late edit\n"))
			case "index":
				write(t, r.Root, "a.txt", []byte("resolved\n"))
				run(t, r.Root, "add", "a.txt")
			case "metadata":
				write(t, r.Dir, "MERGE_MSG", []byte("later message\n"))
			case "autostash":
				write(t, r.Dir, "MERGE_AUTOSTASH", []byte(strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))+"\n"))
			case "lock":
				write(t, r.Dir, "index.lock", []byte("other process"))
			case "head":
				run(t, r.Root, "update-ref", "HEAD", "HEAD^")
			}
			if _, err := m.ApplyOperation(r, p); err == nil {
				t.Fatal("stale operation ran")
			}
			if op, err := r.CurrentOperation(); err != nil || op != git.OpMerge {
				t.Fatal("refusal mutated operation", op, err)
			}
			if change == "lock" {
				if data, _ := os.ReadFile(filepath.Join(r.Dir, "index.lock")); string(data) != "other process" {
					t.Fatal("foreign lock changed")
				}
			}
		})
	}
}

func TestSourceOperationRefusesUnboundedWorkingFile(t *testing.T) {
	m, r, _ := operationFixture(t, git.OpMerge)
	file, err := os.Create(r.Abs("large-local.bin"))
	if err != nil {
		t.Fatal(err)
	}
	err = file.Truncate((16 << 20) + 1)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	if _, err := m.PreviewOperation(r, git.OpMerge, true, ""); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatal("unbounded working file accepted", err)
	}
	if op, err := r.CurrentOperation(); err != nil || op != git.OpMerge {
		t.Fatal("refusal changed operation", op, err)
	}
}

func TestSourceOperationCheckpointFailureAndRepositoryBinding(t *testing.T) {
	m, r, before := operationFixture(t, git.OpMerge)
	p, err := m.PreviewOperation(r, git.OpMerge, true, "")
	if err != nil {
		t.Fatal(err)
	}
	_, other := fixture(t, true)
	if _, err := m.ApplyOperation(other, p); err == nil {
		t.Fatal("cross-repository operation")
	}
	blocked := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocked, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	m.Dir = blocked
	if _, err := m.ApplyOperation(r, p); err == nil {
		t.Fatal("ran without checkpoint")
	}
	if got := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD")); got != before {
		t.Fatal("HEAD changed")
	}
	if op, _ := r.CurrentOperation(); op != git.OpMerge {
		t.Fatal("operation changed")
	}
}
