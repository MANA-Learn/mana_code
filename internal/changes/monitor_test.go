package changes

import (
	"context"
	"fmt"
	"mana/internal/mayoi/review"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDetailedRefreshPublishesChangesBeyondRawPreview(t *testing.T) {
	root := t.TempDir()
	gitOK(t, root, "init")
	write(t, filepath.Join(root, "x.txt"), "x")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := make(chan Result, 8)
	var version atomic.Int64
	version.Store(1)
	m, e := StartDetailed(ctx, root, func() Result {
		v := version.Load()
		return Result{Diff: "same truncated raw preview", Key: fmt.Sprint(v), Review: []review.Input{{Path: "x.txt", New: fmt.Sprint(v), NewExists: true}}}
	}, func(r Result) { results <- r })
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	first := await(t, results, "same truncated")
	version.Store(2)
	m.Request()
	next := await(t, results, "same truncated")
	if next.Revision <= first.Revision || next.Key != "2" || next.Review[0].New != "2" {
		t.Fatal("structured change was suppressed by raw diff deduplication")
	}
}

func gitOK(t *testing.T, dir string, args ...string) {
	t.Helper()
	if _, e := workspace.Git(dir, args...); e != nil {
		t.Fatal(e)
	}
}
func await(t *testing.T, results <-chan Result, want string) Result {
	t.Helper()
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	for {
		select {
		case r := <-results:
			if r.Err != nil {
				t.Fatal(r.Err)
			}
			if strings.Contains(r.Diff, want) {
				return r
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for diff %q", want)
			return Result{}
		}
	}
}
func write(t *testing.T, path, text string) {
	t.Helper()
	if e := os.WriteFile(path, []byte(text), 0644); e != nil {
		t.Fatal(e)
	}
}
func TestMonitorTracksFileLifecycleAndCommitsWithoutIdleGit(t *testing.T) {
	root := t.TempDir()
	gitOK(t, root, "init")
	gitOK(t, root, "config", "user.name", "Test")
	gitOK(t, root, "config", "user.email", "test@local")
	write(t, filepath.Join(root, "a.txt"), "base\n")
	write(t, filepath.Join(root, ".gitignore"), "ignored/\n")
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "base")
	store, e := workspace.New(filepath.Join(t.TempDir(), "state"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := store.Create(root, "watch")
	if e != nil {
		t.Fatal(e)
	}
	empty := filepath.Join(s.Dir, "empty")
	if e = os.MkdirAll(filepath.Join(empty, "nested"), 0755); e != nil {
		t.Fatal(e)
	}
	result := make(chan Result, 32)
	var reads atomic.Int32
	m, e := Start(context.Background(), s.Dir, func() (string, error) { reads.Add(1); return store.ReadDiff(s) }, func(r Result) { result <- r })
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		m.Close()
		select {
		case <-m.Done():
		case <-time.After(3 * time.Second):
			t.Error("monitor did not stop")
		}
	}()
	await(t, result, "No changes")
	// A quiet worktree must not spawn a Git read on a polling interval.
	count := reads.Load()
	time.Sleep(1200 * time.Millisecond)
	if reads.Load() != count {
		t.Fatal("idle monitor re-read Git")
	}
	write(t, filepath.Join(s.Dir, "a.txt"), "modified\n")
	await(t, result, "+modified")
	// A directory that was empty at startup still catches its first late file.
	file := filepath.Join(empty, "nested", "new.txt")
	write(t, file, "late file\n")
	await(t, result, "+late file")
	renamed := filepath.Join(empty, "nested", "renamed.txt")
	if e = os.Rename(file, renamed); e != nil {
		t.Fatal(e)
	}
	await(t, result, "+++ New file: empty/nested/renamed.txt")
	gitOK(t, s.Dir, "add", ".")
	gitOK(t, s.Dir, "commit", "-m", "agent commit")
	write(t, filepath.Join(s.Dir, "a.txt"), "after commit\n")
	await(t, result, "+after commit")
	if e = os.Remove(filepath.Join(s.Dir, "a.txt")); e != nil {
		t.Fatal(e)
	}
	await(t, result, "deleted file mode")
	// Newly created nested directories and atomic-save replacements must also work.
	dir := filepath.Join(s.Dir, "new", "deeper")
	if e = os.MkdirAll(dir, 0755); e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(dir, "new.txt"), "new nested\n")
	await(t, result, "+new nested")
	temp := filepath.Join(s.Dir, "replacement.tmp")
	write(t, temp, "atomic save\n")
	if e = os.Rename(temp, filepath.Join(s.Dir, "a.txt")); e != nil {
		t.Fatal(e)
	}
	await(t, result, "+atomic save")
	// An explicit refresh with identical content does not publish another UI update.
	for len(result) > 0 {
		<-result
	}
	m.Request()
	time.Sleep(700 * time.Millisecond)
	if len(result) > 0 {
		t.Fatal("unchanged diff unnecessarily republished")
	}
}
func TestWatchSetPrunesIgnoredDirectories(t *testing.T) {
	dir := t.TempDir()
	gitOK(t, dir, "init")
	write(t, filepath.Join(dir, ".gitignore"), "node_modules/\n")
	if e := os.MkdirAll(filepath.Join(dir, "node_modules", "large", "nested"), 0755); e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(dir, "node_modules", "large", "nested", "x"), "x")
	visible := filepath.Join(dir, "src", "empty")
	if e := os.MkdirAll(visible, 0755); e != nil {
		t.Fatal(e)
	}
	dirs, _, e := watchDirs(dir)
	if e != nil {
		t.Fatal(e)
	}
	if !dirs[visible] {
		t.Fatal("visible empty directory omitted")
	}
	for p := range dirs {
		if strings.Contains(p, "node_modules") {
			t.Fatalf("watching ignored dependency tree: %s", p)
		}
	}
}
