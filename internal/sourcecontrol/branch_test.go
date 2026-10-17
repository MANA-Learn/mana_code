package sourcecontrol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceBranchRecoveryAndStaleProtection(t *testing.T) {
	m, r := fixture(t, true)
	p, e := m.PreviewBranch(r, "topic", true)
	if e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "a.txt", []byte("dirty staged\n"))
	run(t, r.Root, "add", "a.txt")
	if _, e = m.SwitchBranch(r, p); e == nil {
		t.Fatal("stale index accepted")
	}
	p, e = m.PreviewBranch(r, "topic", true)
	if e != nil {
		t.Fatal(e)
	}
	checkpoint, e := m.SwitchBranch(r, p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(checkpoint); e != nil {
		t.Fatal("recovery missing", e)
	}
	_, branch, e := r.HeadAndBranch()
	if e != nil || branch != "topic" {
		t.Fatal(branch, e)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "dirty staged\n" {
		t.Fatal("local staged edits lost")
	}
	// A checkpoint failure must precede the native Git branch operation.
	m.Dir = filepath.Join(t.TempDir(), "file")
	if e = os.WriteFile(m.Dir, []byte("block"), 0600); e != nil {
		t.Fatal(e)
	}
	p, e = m.PreviewBranch(r, "never-created", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.SwitchBranch(r, p); e == nil {
		t.Fatal("checkpoint failure ignored")
	}
	_, branch, e = r.HeadAndBranch()
	if e != nil || branch != "topic" {
		t.Fatal("HEAD moved despite checkpoint failure", branch, e)
	}
}
