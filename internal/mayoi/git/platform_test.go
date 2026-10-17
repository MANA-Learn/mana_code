package git

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestWorktreeParserKeepsUnusualPaths(t *testing.T) {
	path := "/tmp/work tree\nquoted\"name"
	records := "worktree " + path + "\x00HEAD 123456\x00branch refs/heads/topic\x00\x00"
	if got := worktreeForBranch("/tmp", records, "topic"); got != path {
		t.Fatalf("NUL parser changed path %q", got)
	}
}

func TestRepositoryIgnoresInheritedWorktreeOverrides(t *testing.T) {
	first, _ := repo(t)
	second, _ := repo(t)
	write(t, first.Root, "a.txt", "change in first only\n")
	t.Setenv("GIT_DIR", second.Dir)
	t.Setenv("GIT_WORK_TREE", second.Root)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(second.Dir, "index"))
	r, e := Open(first.Root)
	if e != nil {
		t.Fatal(e)
	}
	status, e := r.Status()
	if e != nil || r.Root != first.Root || len(status.Entries) != 1 || status.Entries[0].Path != filepath.Join(first.Root, "a.txt") {
		t.Fatal("inherited metadata redirected SCM", r, status, e)
	}
}

func TestOpenContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := OpenContext(ctx, t.TempDir()); !errors.Is(e, context.Canceled) {
		t.Fatal("canceled owner started Git query", e)
	}
}

func TestHistoryCancellationIsNotReportedAsEmptyRepository(t *testing.T) {
	r, _ := repo(t)
	ctx, cancel := context.WithCancel(context.Background())
	owned, e := OpenContext(ctx, r.Root)
	if e != nil {
		t.Fatal(e)
	}
	cancel()
	if _, e = owned.Log(10, false); !errors.Is(e, context.Canceled) {
		t.Fatal("canceled history silently erased", e)
	}
}

func TestScopedStatusAndHistoryUseLiteralFolderAndKeepFullRootHistory(t *testing.T) {
	r, run := repo(t)
	write(t, r.Root, "scope[1]/in.txt", "inside\n")
	run("add", ".")
	run("commit", "-m", "inside")
	write(t, r.Root, "scope1/out.txt", "outside\n")
	run("add", ".")
	run("commit", "-m", "outside")
	run("commit", "--allow-empty", "-m", "empty")
	history, e := r.Log(10, false)
	if e != nil || len(history) != 4 || history[0].Subject != "empty" {
		t.Fatal("whole-root history lost empty commit", history, e)
	}
	folder := filepath.Join(r.Root, "scope[1]")
	history, e = r.LogWithin(10, false, folder)
	if e != nil || len(history) != 1 || history[0].Subject != "inside" {
		t.Fatal("scoped history escaped literal folder", history, e)
	}
	write(t, r.Root, "scope[1]/in.txt", "changed inside\n")
	write(t, r.Root, "scope1/out.txt", "changed outside\n")
	status, e := r.StatusWithin(folder)
	if e != nil || len(status.Entries) != 1 || status.Entries[0].Path != filepath.Join(folder, "in.txt") {
		t.Fatal("scoped status escaped literal folder", status, e)
	}
	if _, e = r.StatusWithin(t.TempDir()); e == nil {
		t.Fatal("outside folder accepted")
	}
}
