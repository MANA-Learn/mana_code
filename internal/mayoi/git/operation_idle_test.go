package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureIdleDetectsAllMarkersAndMetadataErrors(t *testing.T) {
	r, _ := repo(t)
	for _, name := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply", "sequencer", "BISECT_START"} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(r.Dir, name)
			if e := os.WriteFile(file, []byte("marker"), 0600); e != nil {
				t.Fatal(e)
			}
			if e := r.EnsureIdle(); e == nil {
				t.Fatal("active operation ignored")
			}
			if e := os.Remove(file); e != nil {
				t.Fatal(e)
			}
		})
	}
	if e := r.EnsureIdle(); e != nil {
		t.Fatal(e)
	}
	copy := *r
	copy.Dir = filepath.Join(t.TempDir(), "missing")
	if e := copy.EnsureIdle(); e == nil {
		t.Fatal("metadata read failure treated as idle")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	copy = *r
	copy.ctx = ctx
	if e := copy.EnsureIdle(); e == nil {
		t.Fatal("cancellation ignored")
	}
}
