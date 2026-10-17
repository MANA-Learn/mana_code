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

func fixture(t *testing.T, commit bool) (*Manager, *git.Repo) {
	t.Helper()
	root := t.TempDir()
	run(t, root, "init", "-b", "main")
	run(t, root, "config", "user.name", "source control test")
	run(t, root, "config", "user.email", "source@mana.local")
	run(t, root, "config", "core.autocrlf", "false")
	run(t, root, "config", "commit.gpgsign", "false")
	run(t, root, "config", "core.hooksPath", filepath.Join(t.TempDir(), "no-hooks"))
	write(t, root, "a.txt", []byte("base\n"))
	if commit {
		run(t, root, "add", ".")
		run(t, root, "commit", "-m", "base")
	}
	r, e := git.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	return &Manager{Dir: t.TempDir()}, r
}
func run(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, e := workspace.Git(root, args...)
	if e != nil {
		t.Fatal(e)
	}
	return string(out)
}
func write(t *testing.T, root, path string, data []byte) {
	t.Helper()
	file := filepath.Join(root, path)
	if e := os.MkdirAll(filepath.Dir(file), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(file, data, 0644); e != nil {
		t.Fatal(e)
	}
}
func apply(t *testing.T, m *Manager, r *git.Repo, req Request) {
	t.Helper()
	p, e := m.Preview(r, req)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Apply(r, p); e != nil {
		t.Fatal(e)
	}
}
func TestSourceIndexScopedLiteralStagingAndUndoPreservesLaterDiskEdits(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "folder/literal[1].txt", []byte("chosen\x00bytes"))
	write(t, r.Root, "folder/literal1.txt", []byte("not chosen"))
	write(t, r.Root, "a.txt", []byte("other staged\n"))
	run(t, r.Root, "add", "a.txt")
	head := run(t, r.Root, "rev-parse", "HEAD")
	before, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	req := Request{Scope: r.Abs("folder"), Paths: []string{r.Abs("folder/literal[1].txt")}}
	apply(t, m, r, req)
	if got := run(t, r.Root, "show", ":folder/literal[1].txt"); got != "chosen\x00bytes" {
		t.Fatal("literal file not staged")
	}
	if _, ok, e := r.ReadBlob("", r.Abs("folder/literal1.txt"), 1024); e != nil || ok {
		t.Fatal("wildcard expanded", e)
	}
	write(t, r.Root, "folder/literal[1].txt", []byte("later disk content"))
	if _, e := m.Undo(r); e != nil {
		t.Fatal(e)
	}
	after, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || imageHash(after) != imageHash(before) {
		t.Fatal("raw index not recovered", e)
	}
	b, _ := os.ReadFile(r.Abs("folder/literal[1].txt"))
	if string(b) != "later disk content" {
		t.Fatal("index undo changed disk")
	}
	if run(t, r.Root, "rev-parse", "HEAD") != head {
		t.Fatal("HEAD changed")
	}
	// Undo is itself recorded, so the next undo restores the staged index only.
	if _, e := m.Undo(r); e != nil {
		t.Fatal(e)
	}
	if got := run(t, r.Root, "show", ":folder/literal[1].txt"); got != "chosen\x00bytes" {
		t.Fatal("index redo lost staged bytes")
	}
	if _, e = m.Preview(r, Request{Scope: r.Abs("folder"), Paths: []string{r.Abs("a.txt")}}); e == nil {
		t.Fatal("scope escape accepted")
	}
}
func TestSourceIndexStalePlanAndForeignLock(t *testing.T) {
	for _, change := range []string{"disk", "index", "head", "branch", "lock"} {
		t.Run(change, func(t *testing.T) {
			m, r := fixture(t, true)
			write(t, r.Root, "a.txt", []byte("agent output"))
			req := Request{Scope: r.Root, Paths: []string{r.Abs("a.txt")}}
			p, e := m.Preview(r, req)
			if e != nil {
				t.Fatal(e)
			}
			lock := filepath.Join(r.Dir, "index.lock")
			switch change {
			case "disk":
				write(t, r.Root, "a.txt", []byte("external"))
			case "index":
				run(t, r.Root, "add", "a.txt")
			case "head":
				run(t, r.Root, "commit", "--allow-empty", "-m", "external")
			case "branch":
				run(t, r.Root, "switch", "-c", "external")
			case "lock":
				if e = os.WriteFile(lock, []byte("foreign writer"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = m.Apply(r, p); e == nil {
				t.Fatal("stale/conflicting plan accepted")
			}
			if change == "lock" {
				b, e := os.ReadFile(lock)
				if e != nil || string(b) != "foreign writer" {
					t.Fatal("foreign lock changed", e)
				}
				os.Remove(lock)
			}
			leftovers, _ := filepath.Glob(filepath.Join(r.Dir, "index.mana-*"))
			if len(leftovers) != 0 {
				t.Fatal("temporary index leaked", leftovers)
			}
		})
	}
}
func TestSourceIndexUnbornUndoAndUnstageKeepsWorkingBytes(t *testing.T) {
	m, r := fixture(t, false)
	req := Request{Scope: r.Root, All: true}
	apply(t, m, r, req)
	if _, e := m.Undo(r); e != nil {
		t.Fatal(e)
	}
	if i, e := readIndex(filepath.Join(r.Dir, "index")); e != nil || i.Exists {
		t.Fatal("initial missing index not restored", e)
	}
	if _, e := m.Undo(r); e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "a.txt", []byte("later work\n"))
	req.Unstage = true
	apply(t, m, r, req)
	if got := run(t, r.Root, "ls-files"); got != "" {
		t.Fatal("unborn index not unstaged", got)
	}
	if b, _ := os.ReadFile(r.Abs("a.txt")); string(b) != "later work\n" {
		t.Fatal("unstage changed worktree")
	}
}
func TestSourceIndexStageAllIsFolderScopedAndSupportsLargeFiles(t *testing.T) {
	m, r := fixture(t, true)
	big := bytes.Repeat([]byte{0, 1, 2, 3}, (17<<20)/4)
	write(t, r.Root, "folder/big.bin", big)
	write(t, r.Root, "a.txt", []byte("outside"))
	apply(t, m, r, Request{Scope: r.Abs("folder"), All: true})
	if got := run(t, r.Root, "diff", "--cached", "--name-only"); strings.TrimSpace(got) != "folder/big.bin" {
		t.Fatal("stage all left scope", got)
	}
	if _, e := m.Undo(r); e != nil {
		t.Fatal(e)
	}
	if got := run(t, r.Root, "diff", "--cached", "--name-only"); got != "" {
		t.Fatal("large-file stage recovery failed", got)
	}
}
func TestSourceIndexUndoRefusesExternalIndexAndHead(t *testing.T) {
	for _, change := range []string{"index", "head", "branch"} {
		t.Run(change, func(t *testing.T) {
			m, r := fixture(t, true)
			write(t, r.Root, "a.txt", []byte("changed"))
			apply(t, m, r, Request{Scope: r.Root, All: true})
			switch change {
			case "index":
				run(t, r.Root, "reset", "HEAD", "--", "a.txt")
			case "head":
				run(t, r.Root, "commit", "-m", "new head")
			case "branch":
				run(t, r.Root, "switch", "-c", "another")
			}
			before, e := readIndex(filepath.Join(r.Dir, "index"))
			if e != nil {
				t.Fatal(e)
			}
			if _, e = m.Undo(r); e == nil {
				t.Fatal("external Git update overwritten")
			}
			after, e := readIndex(filepath.Join(r.Dir, "index"))
			if e != nil || imageHash(after) != imageHash(before) {
				t.Fatal("refused undo changed index", e)
			}
		})
	}
}

func TestSourceIndexCheckpointFailureAndCorruptRecoveryKeepActualIndex(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("changed"))
	req := Request{Scope: r.Root, All: true}
	before, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	blocked := filepath.Join(t.TempDir(), "blocked")
	if e = os.WriteFile(blocked, []byte("ordinary file"), 0600); e != nil {
		t.Fatal(e)
	}
	bad := &Manager{Dir: blocked}
	p, e := bad.Preview(r, req)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = bad.Apply(r, p); e == nil {
		t.Fatal("published without a durable checkpoint")
	}
	after, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || imageHash(after) != imageHash(before) {
		t.Fatal("failed checkpoint changed index", e)
	}
	apply(t, m, r, req)
	before, e = readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(m.journalPath(r))
	if e != nil {
		t.Fatal(e)
	}
	var j indexJournal
	if e = json.Unmarshal(data, &j); e != nil {
		t.Fatal(e)
	}
	j.Before = image{Exists: true, Data: []byte("not a Git index"), Mode: 0644}
	data, e = json.Marshal(j)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(m.journalPath(r), data, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Undo(r); e == nil {
		t.Fatal("corrupt recovery index published")
	}
	after, e = readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || imageHash(after) != imageHash(before) {
		t.Fatal("corrupt recovery changed index", e)
	}
}

func TestSourceIndexRejectsSymlinkScopeBeforeReadingOutsideFiles(t *testing.T) {
	m, r := fixture(t, true)
	outside := t.TempDir()
	write(t, outside, "outside.txt", []byte("outside content"))
	link := r.Abs("redirected")
	if e := os.Symlink(outside, link); e != nil {
		t.Skip("symlinks unavailable", e)
	}
	if _, e := m.Preview(r, Request{Scope: link, Paths: []string{filepath.Join(link, "outside.txt")}}); e == nil {
		t.Fatal("symlink workspace allowed")
	}
	if _, e := m.Preview(r, Request{Scope: r.Root, Paths: []string{filepath.Join(link, "outside.txt")}}); e == nil {
		t.Fatal("symlink parent allowed")
	}
}
