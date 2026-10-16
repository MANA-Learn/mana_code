package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func gitOK(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	b, e := Git(dir, args...)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if e := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); e != nil {
		t.Fatal(e)
	}
}
func fixture(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "源 repository")
	if e := os.MkdirAll(root, 0755); e != nil {
		t.Fatal(e)
	}
	gitOK(t, root, "init")
	gitOK(t, root, "config", "user.name", "Test")
	gitOK(t, root, "config", "user.email", "test@example.com")
	gitOK(t, root, "config", "core.autocrlf", "false")
	put(t, root, "hello.txt", "original\r\n")
	put(t, root, "remove.txt", "keep\n")
	put(t, root, ".gitignore", "ignored.txt\n")
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "base")
	s, e := New(filepath.Join(dir, "state"))
	if e != nil {
		t.Fatal(e)
	}
	return s, root
}
func TestSessionRollbackIsolationAndUndo(t *testing.T) {
	store, root := fixture(t)
	// GUI launches can inherit shell Git overrides; these must not redirect index writes.
	t.Setenv("GIT_INDEX_FILE", filepath.Join(t.TempDir(), "foreign-index"))
	put(t, root, "hello.txt", "source staged\n")
	gitOK(t, root, "add", "hello.txt")
	put(t, root, "hello.txt", "source unstaged\n")
	put(t, root, "notes.txt", "my notes\n")
	before, e := Capture(root)
	if e != nil {
		t.Fatal(e)
	}
	a, e := store.Create(root, "Agent A")
	if e != nil {
		t.Fatal(e)
	}
	b, e := store.Create(root, "Agent B")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "agent A\r\n")
	put(t, b.Dir, "hello.txt", "agent B\n")
	put(t, a.Dir, "binary.dat", string([]byte{0, 1, 2, 255}))
	gitOK(t, a.Dir, "mv", "remove.txt", "renamed.txt")
	gitOK(t, a.Dir, "add", ".")
	gitOK(t, a.Dir, "commit", "-m", "agent commit")
	put(t, a.Dir, "new.txt", "untracked\n")
	put(t, a.Dir, "ignored.txt", "do not touch\n")
	changed, e := Capture(a.Dir)
	if e != nil {
		t.Fatal(e)
	}
	p, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if p.Files != 5 {
		t.Fatalf("changed files = %d, want 5", p.Files)
	}
	if e = store.Apply(a, p); e != nil {
		t.Fatal(e)
	}
	after, e := Capture(a.Dir)
	if e != nil {
		t.Fatal(e)
	}
	if digest(after) != digest(a.Base) {
		t.Fatal("rollback did not restore HEAD, index and files")
	}
	if f, e := os.ReadFile(filepath.Join(a.Dir, "ignored.txt")); e != nil || string(f) != "do not touch\n" {
		t.Fatal("ignored content changed")
	}
	source, e := Capture(root)
	if e != nil {
		t.Fatal(e)
	}
	if digest(source) != digest(before) {
		t.Fatal("source worktree changed")
	}
	bb, e := os.ReadFile(filepath.Join(b.Dir, "hello.txt"))
	if e != nil || string(bb) != "agent B\n" {
		t.Fatal("other session changed")
	}
	undo, e := store.Preview(a, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, undo); e != nil {
		t.Fatal(e)
	}
	restored, e := Capture(a.Dir)
	if e != nil {
		t.Fatal(e)
	}
	if digest(restored) != digest(changed) {
		t.Fatal("undo did not restore committed, indexed and untracked changes")
	}
	loaded, e := New(store.Root)
	if e != nil {
		t.Fatal(e)
	}
	if len(loaded.Sessions) != 2 || loaded.Sessions[0].Backup == "" {
		t.Fatal("sessions/checkpoints not persisted")
	}
}
func TestStalePreviewAndPostRollbackEdits(t *testing.T) {
	store, root := fixture(t)
	a, e := store.Create(root, "A")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "first\n")
	p, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "later\n")
	if e = store.Apply(a, p); e == nil || !strings.Contains(e.Error(), "changed since preview") {
		t.Fatalf("stale preview accepted: %v", e)
	}
	p, e = store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, p); e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "manual after rollback\n")
	if _, e = store.Preview(a, true); e == nil {
		t.Fatal("undo would overwrite later manual edits")
	}
}
func TestRejectBranchAndUnsafePaths(t *testing.T) {
	store, root := fixture(t)
	a, e := store.Create(root, "A")
	if e != nil {
		t.Fatal(e)
	}
	gitOK(t, a.Dir, "switch", "-c", "do-not-reset")
	if _, e = store.Preview(a, false); e == nil {
		t.Fatal("named branch rollback accepted")
	}
	for _, name := range []string{"../escape", ".git/config", "x/../../escape", "C:/outside", "x\\..\\escape"} {
		if _, e = safePath(root, name); e == nil {
			t.Fatalf("unsafe path accepted: %s", name)
		}
	}
}
func TestDiffIncludesCommittedAndUntracked(t *testing.T) {
	store, root := fixture(t)
	a, e := store.Create(root, "A")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "committed agent change\n")
	gitOK(t, a.Dir, "add", "hello.txt")
	gitOK(t, a.Dir, "commit", "-m", "change")
	put(t, a.Dir, "new file.txt", "new content\n")
	d, e := Diff(a)
	if e != nil {
		t.Fatal(e)
	}
	for _, text := range []string{"+committed agent change", "+++ New file: new file.txt", "+new content"} {
		if !strings.Contains(d, text) {
			t.Fatalf("missing %q in %s", text, d)
		}
	}
}
