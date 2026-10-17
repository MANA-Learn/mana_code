package sourcecontrol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceRecoveryRefusesNewOperationMetadata(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("staged\n"))
	apply(t, m, r, Request{Scope: r.Root, All: true})
	if e := os.WriteFile(filepath.Join(r.Dir, "MERGE_HEAD"), []byte(run(t, r.Root, "rev-parse", "HEAD")), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := m.Undo(r); e == nil {
		t.Fatal("index recovery ignored a new merge")
	}
	if _, e := m.PreviewUndoCommit(r); e == nil {
		t.Fatal("commit recovery ignored a new merge")
	}
	if _, e := m.PreviewBranch(r, "topic", true); e == nil {
		t.Fatal("branch creation/switch ignored a new merge")
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "staged\n" {
		t.Fatal("refused recovery changed index")
	}
}
