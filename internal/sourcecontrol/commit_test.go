package sourcecontrol

import (
	"bytes"
	"encoding/json"
	"mana/internal/mayoi/git"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommitOutcomeMatchesDurableRecoveryAndReleasedIndex(t *testing.T) {
	m, r := fixture(t, true)
	before := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	write(t, r.Root, "a.txt", []byte("commit outcome"))
	run(t, r.Root, "add", "a.txt")
	plan, err := m.PreviewCommit(r, CommitRequest{Scope: r.Root, Message: "outcome"})
	if err != nil {
		t.Fatal(err)
	}
	made, err := m.CommitWithResult(r, plan)
	if err != nil {
		t.Fatal(err)
	}
	head, branch, err := r.HeadAndBranch()
	if err != nil || head == before || made.Head != head || made.Branch != branch || made.Recovery == "" {
		t.Fatal("commit identity was not frozen", made, head, branch, err)
	}
	data, err := os.ReadFile(made.Recovery)
	if err != nil {
		t.Fatal(err)
	}
	var record commitJournal
	if err = json.Unmarshal(data, &record); err != nil || !record.Complete || record.BeforeHead != before || record.AfterHead != made.Head || record.Branch != made.Branch {
		t.Fatal("outcome was not backed by completed recovery", record, err)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, "index.lock")); !os.IsNotExist(err) {
		t.Fatal("commit returned before releasing its index lock", err)
	}
}

func TestCommitAmendAndUndoKeepIndexWorkingFilesAndOtherSession(t *testing.T) {
	m, r := fixture(t, true)
	sourceHead := run(t, r.Root, "rev-parse", "HEAD")
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	other, e := store.Create(r.Root, "other agent")
	if e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "a.txt", []byte("staged\n"))
	run(t, r.Root, "add", "a.txt")
	write(t, r.Root, "a.txt", []byte("later disk work\n"))
	p, e := m.PreviewCommit(r, CommitRequest{Scope: r.Root, Message: "commit subject\n\ncommit body"})
	if e != nil {
		t.Fatal(e)
	}
	if p.Count() != 1 || p.Outside() != 0 {
		t.Fatal("wrong commit scope", p.Count(), p.Outside())
	}
	if _, e = m.Commit(r, p); e != nil {
		t.Fatal(e)
	}
	if got := run(t, r.Root, "show", "HEAD:a.txt"); got != "staged\n" {
		t.Fatal("commit included unstaged bytes", got)
	}
	if b, _ := os.ReadFile(r.Abs("a.txt")); string(b) != "later disk work\n" {
		t.Fatal("commit changed working file")
	}
	if got := run(t, r.Root, "log", "-1", "--format=%B"); !strings.Contains(got, "commit body") {
		t.Fatal("commit body lost", got)
	}
	originalCommitted := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	p, e = m.PreviewCommit(r, CommitRequest{Scope: r.Root, Message: "amended subject", Amend: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Commit(r, p); e != nil {
		t.Fatal(e)
	}
	amended := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	if amended == originalCommitted {
		t.Fatal("amend did not change commit")
	}
	if got := run(t, r.Root, "rev-parse", "HEAD^"); got != sourceHead {
		t.Fatal("amend added another parent", got)
	}
	idx, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	undo, e := m.PreviewUndoCommit(r)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoCommit(r, undo); e != nil {
		t.Fatal(e)
	}
	after, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || !bytes.Equal(idx.Data, after.Data) {
		t.Fatal("soft undo changed index", e)
	}
	if got := run(t, r.Root, "rev-parse", "HEAD"); got != sourceHead {
		t.Fatal("undo did not restore parent", got)
	}
	if b, _ := os.ReadFile(r.Abs("a.txt")); string(b) != "later disk work\n" {
		t.Fatal("undo changed newer working bytes")
	}
	if got := run(t, other.Dir, "rev-parse", "HEAD"); got != sourceHead {
		t.Fatal("other session HEAD changed")
	}
	if b, _ := os.ReadFile(filepath.Join(other.Dir, "a.txt")); string(b) != "base\n" {
		t.Fatal("other session content changed")
	}
}

func TestCommitScopeAndStaleProtection(t *testing.T) {
	for _, change := range []string{"index", "head", "branch", "lock", "checkpoint"} {
		t.Run(change, func(t *testing.T) {
			m, r := fixture(t, true)
			write(t, r.Root, "folder/new.txt", []byte("inside"))
			write(t, r.Root, "a.txt", []byte("outside"))
			run(t, r.Root, "add", ".")
			p, e := m.PreviewCommit(r, CommitRequest{Scope: r.Abs("folder"), Message: "scope review"})
			if e != nil {
				t.Fatal(e)
			}
			if p.Count() != 2 || p.Outside() != 1 {
				t.Fatal("outside-folder staged file not disclosed", p.Count(), p.Outside())
			}
			beforeHead := run(t, r.Root, "rev-parse", "HEAD")
			lock := filepath.Join(r.Dir, "index.lock")
			switch change {
			case "index":
				run(t, r.Root, "reset", "HEAD", "--", "a.txt")
			case "head":
				run(t, r.Root, "commit", "--allow-empty", "-m", "external")
			case "branch":
				run(t, r.Root, "switch", "-c", "another")
			case "lock":
				if e = os.WriteFile(lock, []byte("foreign"), 0600); e != nil {
					t.Fatal(e)
				}
			case "checkpoint":
				blocked := filepath.Join(t.TempDir(), "file")
				if e = os.WriteFile(blocked, nil, 0600); e != nil {
					t.Fatal(e)
				}
				m.Dir = blocked
			}
			if _, e = m.Commit(r, p); e == nil {
				t.Fatal("stale/unprotected commit accepted")
			}
			if change == "lock" {
				b, e := os.ReadFile(lock)
				if e != nil || string(b) != "foreign" {
					t.Fatal("foreign lock changed", e)
				}
				os.Remove(lock)
			}
			if change != "head" && run(t, r.Root, "rev-parse", "HEAD") != beforeHead {
				t.Fatal("refused commit moved HEAD")
			}
		})
	}
}

func TestInitialCommitUndoRetainsUnbornBranchAndStagedContents(t *testing.T) {
	m, r := fixture(t, false)
	run(t, r.Root, "add", ".")
	p, e := m.PreviewCommit(r, CommitRequest{Scope: r.Root, Message: "initial"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Commit(r, p); e != nil {
		t.Fatal(e)
	}
	undo, e := m.PreviewUndoCommit(r)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoCommit(r, undo); e != nil {
		t.Fatal(e)
	}
	head, branch, e := r.HeadAndBranch()
	if e != nil || head != "" || branch != "main" {
		t.Fatal("initial undo detached or lost branch", head, branch, e)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "base\n" {
		t.Fatal("initial undo lost staged bytes", got)
	}
}

func TestManagedSessionCommitRemainsDetachedAndGroupRollbackCompatible(t *testing.T) {
	m, source := fixture(t, true)
	base := run(t, source.Root, "rev-parse", "HEAD")
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	v, e := store.Create(source.Root, "committing agent")
	if e != nil {
		t.Fatal(e)
	}
	r, e := git.Open(v.Dir)
	if e != nil {
		t.Fatal(e)
	}
	write(t, v.Dir, "a.txt", []byte("session staged\n"))
	run(t, v.Dir, "add", "a.txt")
	write(t, v.Dir, "a.txt", []byte("session working\n"))
	p, e := m.PreviewCommit(r, CommitRequest{Scope: v.Dir, Message: "isolated commit"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Commit(r, p); e != nil {
		t.Fatal(e)
	}
	_, branch, e := r.HeadAndBranch()
	if e != nil || branch != "" {
		t.Fatal("managed session became a named branch", branch, e)
	}
	if run(t, source.Root, "rev-parse", "HEAD") != base {
		t.Fatal("session commit moved source branch")
	}
	group, e := store.Preview(v, false)
	if e != nil {
		t.Fatal("commit broke session ownership", e)
	}
	if e = store.Apply(v, group); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(r.Abs("a.txt")); string(b) != "base\n" {
		t.Fatal("group revert did not restore baseline")
	}
	undo, e := store.Preview(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(v, undo); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(r.Abs("a.txt")); string(b) != "session working\n" {
		t.Fatal("group recovery lost post-commit working bytes")
	}
}

func TestUndoCommitRejectsChangedHeadIndexAndForeignLock(t *testing.T) {
	for _, change := range []string{"head", "branch", "index", "lock"} {
		t.Run(change, func(t *testing.T) {
			m, r := fixture(t, true)
			write(t, r.Root, "a.txt", []byte("committed"))
			run(t, r.Root, "add", "a.txt")
			run(t, r.Root, "commit", "-m", "latest")
			p, e := m.PreviewUndoCommit(r)
			if e != nil {
				t.Fatal(e)
			}
			lock := filepath.Join(r.Dir, "index.lock")
			switch change {
			case "head":
				run(t, r.Root, "commit", "--allow-empty", "-m", "external")
			case "branch":
				run(t, r.Root, "switch", "-c", "external")
			case "index":
				write(t, r.Root, "a.txt", []byte("new stage"))
				run(t, r.Root, "add", "a.txt")
			case "lock":
				if e = os.WriteFile(lock, []byte("foreign"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := run(t, r.Root, "rev-parse", "HEAD")
			if _, e = m.UndoCommit(r, p); e == nil {
				t.Fatal("unsafe commit undo accepted")
			}
			if run(t, r.Root, "rev-parse", "HEAD") != before {
				t.Fatal("refused undo moved HEAD")
			}
			if change == "lock" {
				b, e := os.ReadFile(lock)
				if e != nil || string(b) != "foreign" {
					t.Fatal("foreign lock changed", e)
				}
				os.Remove(lock)
			}
		})
	}
}

func TestCommitUsesOwnedHookWithAlternateIndex(t *testing.T) {
	m, r := fixture(t, true)
	hooks := filepath.Join(r.Dir, "test-hooks")
	if e := os.MkdirAll(hooks, 0755); e != nil {
		t.Fatal(e)
	}
	script := "#!/bin/sh\nprintf 'hook content\\n' > hook-file.txt\ngit add -- hook-file.txt\n"
	if e := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	run(t, r.Root, "config", "core.hooksPath", hooks)
	write(t, r.Root, "a.txt", []byte("staged"))
	run(t, r.Root, "add", "a.txt")
	p, e := m.PreviewCommit(r, CommitRequest{Scope: r.Root, Message: "hooked commit"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Commit(r, p); e != nil {
		t.Fatal(e)
	}
	if got := run(t, r.Root, "show", "HEAD:hook-file.txt"); got != "hook content\n" {
		t.Fatal("commit hook did not use prepared index", got)
	}
	if got := run(t, r.Root, "diff", "--cached", "--name-only"); got != "" {
		t.Fatal("hook changes not published to actual index", got)
	}
}
