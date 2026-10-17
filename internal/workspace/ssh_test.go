package workspace

import (
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"strings"
	"testing"
)

func TestSSHIsolatedHunksRollbackAndOffline(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	gitOK(t, root, "init")
	gitOK(t, root, "config", "user.name", "MANA SSH test")
	gitOK(t, root, "config", "user.email", "ssh@mana.local")
	gitOK(t, root, "config", "core.autocrlf", "false")
	original := "first\n" + strings.Repeat("context\n", 10) + "last\n"
	if e := fileWrite(root+"/hello.txt", []byte(original), 0644); e != nil {
		t.Fatal(e)
	}
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "base")
	store, e := New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	a, e := store.Create(root, "remote A")
	if e != nil {
		t.Fatal(e)
	}
	b, e := store.Create(root, "remote B")
	if e != nil {
		t.Fatal(e)
	}
	changed := strings.ReplaceAll(strings.ReplaceAll(original, "first", "FIRST"), "last", "LAST")
	if e = fileWrite(a.Dir+"/hello.txt", []byte(changed), 0644); e != nil {
		t.Fatal(e)
	}
	req := request(t, store, a, UnstagedView, "Stage", 0)
	hp, e := store.PreviewHunk(a, req)
	if e != nil {
		t.Fatal(e)
	}
	gitdir := strings.TrimSpace(string(gitOK(t, a.Dir, "rev-parse", "--absolute-git-dir")))
	group, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = h.Conn.WriteFile(gitdir+"/MERGE_HEAD", []byte(a.Base.Head+"\n")); e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, group); e == nil || !strings.Contains(e.Error(), "merge") {
		t.Fatal("remote group ignored new operation metadata", e)
	}
	if e = store.ApplyHunk(a, hp); e == nil || !strings.Contains(e.Error(), "merge") {
		t.Fatal("remote hunk ignored new operation metadata", e)
	}
	if _, _, _, e = store.ReadLayers(a); e != nil {
		t.Fatal("remote active operation review failed", e)
	}
	if _, e = h.Conn.Run(nil, `rm -- "$1"`, gitdir+"/MERGE_HEAD"); e != nil {
		t.Fatal(e)
	}
	if _, e = h.Conn.WriteFile(gitdir+"/index.lock", []byte("external writer")); e != nil {
		t.Fatal(e)
	}
	if e = store.ApplyHunk(a, hp); e == nil {
		t.Fatal("foreign index lock ignored")
	}
	lock, e := h.Conn.ReadFile(gitdir+"/index.lock", 1024)
	if e != nil || string(lock) != "external writer" {
		t.Fatal("foreign index lock removed", e)
	}
	if _, e = h.Conn.Run(nil, `rm -- "$1"`, gitdir+"/index.lock"); e != nil {
		t.Fatal(e)
	}
	if e = fileWrite(a.Dir+"/hello.txt", []byte(changed+"external\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e = store.ApplyHunk(a, hp); e == nil {
		t.Fatal("stale remote hunk accepted")
	}
	if e = fileWrite(a.Dir+"/hello.txt", []byte(changed), 0644); e != nil {
		t.Fatal(e)
	}
	if !remote.Is(a.Dir) {
		t.Fatal("expected remote session")
	}
	operate(t, store, a, request(t, store, a, UnstagedView, "Stage", 0))
	if got := string(gitOK(t, a.Dir, "show", ":hello.txt")); got != strings.ReplaceAll(original, "first", "FIRST") {
		t.Fatal("remote stage affected other hunk")
	}
	operate(t, store, a, request(t, store, a, StagedView, "Unstage", 0))
	operate(t, store, a, request(t, store, a, UnstagedView, "Revert", 1))
	undo, e := store.Preview(a, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, undo); e != nil {
		t.Fatal(e)
	}
	p, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, p); e != nil {
		t.Fatal(e)
	}
	for _, dir := range []string{root, a.Dir, b.Dir} {
		data, e := vfs.ReadFile(dir + "/hello.txt")
		if e != nil || string(data) != original {
			t.Fatalf("remote isolation/rollback: %s %q %v", dir, data, e)
		}
	}
	undo, e = store.Preview(a, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, undo); e != nil {
		t.Fatal(e)
	}
	data, e := vfs.ReadFile(a.Dir + "/hello.txt")
	if e != nil || string(data) != changed {
		t.Fatal("remote rollback undo failed", e)
	}
	// Whole-file actions share the same remote token-owned index lock and
	// locally persisted recovery journal, including untracked binary files.
	binaryPath := a.Dir + "/literal[1].bin"
	binary := []byte("remote\x00binary without newline")
	if e = fileWrite(binaryPath, binary, 0644); e != nil {
		t.Fatal(e)
	}
	for _, act := range []string{"Stage", "Unstage", "Revert"} {
		view := UnstagedView
		if act == "Unstage" {
			view = StagedView
		}
		operate(t, store, a, HunkRequest{SessionID: a.ID, View: view, Path: "literal[1].bin", Action: act, Whole: true})
	}
	if _, e = vfs.ReadFile(binaryPath); e == nil {
		t.Fatal("remote untracked revert kept file")
	}
	undo, e = store.Preview(a, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, undo); e != nil {
		t.Fatal(e)
	}
	if data, e = vfs.ReadFile(binaryPath); e != nil || string(data) != string(binary) {
		t.Fatal("remote binary recovery failed", e)
	}
	p, e = store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	h.Conn.Disconnect()
	if e = store.Apply(a, p); e == nil {
		t.Fatal("offline rollback accepted")
	}
}
