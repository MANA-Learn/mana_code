package sourcecontrol

import (
	"bytes"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSourceIndexSSHTransactionsRecoveryAndWorktreeIsolation(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.name", "SSH index test"}, {"config", "user.email", "source@mana.local"}, {"config", "core.autocrlf", "false"}} {
		run(t, root, args...)
	}
	file := filepath.Join(root, "code.txt")
	if _, e := vfs.WriteFile(file, []byte("base\n"), 0644); e != nil {
		t.Fatal(e)
	}
	run(t, root, "add", ".")
	run(t, root, "commit", "-m", "base")
	r, e := git.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	head := run(t, root, "rev-parse", "HEAD")
	before, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	other, e := store.Create(root, "untouched agent")
	if e != nil {
		t.Fatal(e)
	}
	otherBefore, e := workspace.Capture(other.Dir)
	if e != nil {
		t.Fatal(e)
	}
	m := &Manager{Dir: t.TempDir()}
	if _, e = vfs.WriteFile(file, []byte("changed\x00binary"), 0644); e != nil {
		t.Fatal(e)
	}
	req := Request{Scope: root, Paths: []string{file}}
	p, e := m.Preview(r, req)
	if e != nil {
		t.Fatal(e)
	}
	_, rawIndex, _ := remote.Split(filepath.Join(r.Dir, "index"))
	if _, e = h.Conn.WriteFile(rawIndex+".lock", []byte("foreign")); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Apply(r, p); e == nil {
		t.Fatal("remote foreign lock ignored")
	}
	if b, e := h.Conn.ReadFile(rawIndex+".lock", 1024); e != nil || string(b) != "foreign" {
		t.Fatal("remote foreign lock changed", e)
	}
	if _, e = h.Conn.Run(nil, `rm -- "$1"`, rawIndex+".lock"); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Apply(r, p); e != nil {
		t.Fatal(e)
	}
	if got := run(t, root, "show", ":code.txt"); got != "changed\x00binary" {
		t.Fatal("remote stage bytes", got)
	}
	if _, e = vfs.WriteFile(file, []byte("later saved work"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Undo(r); e != nil {
		t.Fatal(e)
	}
	after, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || !bytes.Equal(after.Data, before.Data) {
		t.Fatal("remote index undo failed", e)
	}
	if b, e := vfs.ReadFile(file); e != nil || string(b) != "later saved work" {
		t.Fatal("remote index undo changed disk", e)
	}
	if _, e = m.Undo(r); e != nil {
		t.Fatal(e)
	}
	req.Unstage = true
	apply(t, m, r, req)
	if got := run(t, root, "show", ":code.txt"); got != "base\n" {
		t.Fatal("remote unstage failed", got)
	}
	otherAfter, e := workspace.Capture(other.Dir)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(otherBefore, otherAfter) {
		t.Fatal("other agent worktree changed")
	}
	if run(t, root, "rev-parse", "HEAD") != head {
		t.Fatal("source index operation changed HEAD")
	}
	// Real OpenSSH must also preserve the Git index/worktree split when a
	// commit moves HEAD, and when that commit is undone with a ref CAS.
	apply(t, m, r, Request{Scope: root, Paths: []string{file}})
	commit, e := m.PreviewCommit(r, CommitRequest{Scope: root, Message: "SSH commit"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Commit(r, commit); e != nil {
		t.Fatal(e)
	}
	if got := run(t, root, "show", "HEAD:code.txt"); got != "later saved work" {
		t.Fatal("remote commit did not use index", got)
	}
	if _, e = vfs.WriteFile(file, []byte("work after remote commit"), 0644); e != nil {
		t.Fatal(e)
	}
	undo, e := m.PreviewUndoCommit(r)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoCommit(r, undo); e != nil {
		t.Fatal(e)
	}
	if run(t, root, "rev-parse", "HEAD") != head {
		t.Fatal("remote commit undo did not restore parent")
	}
	if b, e := vfs.ReadFile(file); e != nil || string(b) != "work after remote commit" {
		t.Fatal("remote commit undo changed working bytes", e)
	}
	if got, e := workspace.Capture(other.Dir); e != nil || !reflect.DeepEqual(otherBefore, got) {
		t.Fatal("remote commit changed another session", e)
	}
	discard, e := m.PreviewDiscard(r, root, file)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, discard); e != nil {
		t.Fatal(e)
	}
	if b, e := vfs.ReadFile(file); e != nil || string(b) != "later saved work" {
		t.Fatal("remote revert did not use index", e)
	}
	if _, e = m.UndoDiscard(r, root); e != nil {
		t.Fatal(e)
	}
	if b, e := vfs.ReadFile(file); e != nil || string(b) != "work after remote commit" {
		t.Fatal("remote file undo lost bytes", e)
	}
	if got, e := workspace.Capture(other.Dir); e != nil || !reflect.DeepEqual(otherBefore, got) {
		t.Fatal("remote revert changed another session", e)
	}
	_, rawDir, _ := remote.Split(r.Dir)
	if _, e = h.Conn.WriteFile(rawDir+"/MERGE_HEAD", []byte(head)); e != nil {
		t.Fatal(e)
	}
	if _, e = m.PreviewDiscard(r, root, file); e == nil {
		t.Fatal("remote active merge ignored")
	}
	if _, e = h.Conn.Run(nil, `rm -- "$1"`, rawDir+"/MERGE_HEAD"); e != nil {
		t.Fatal(e)
	}
	h.Conn.Disconnect()
	if _, e = m.Undo(r); e == nil {
		t.Fatal("offline undo accepted")
	}
}
