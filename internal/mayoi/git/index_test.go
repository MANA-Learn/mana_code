package git

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestAlternateIndexStageUsesLiteralPathsAndPreservesRealIndex(t *testing.T) {
	r, _ := repo(t)
	real := filepath.Join(r.Dir, "index")
	before, e := os.ReadFile(real)
	if e != nil {
		t.Fatal(e)
	}
	temp := filepath.Join(r.Dir, "index.mana-test")
	if e = os.WriteFile(temp, before, 0600); e != nil {
		t.Fatal(e)
	}
	work, e := r.InIndex(temp)
	if e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "literal[1].txt", "chosen")
	write(t, r.Root, "literal1.txt", "other")
	chosen := r.Abs("literal[1].txt")
	hash, e := r.WorkingHash(chosen)
	if e != nil || len(hash) != 40 {
		t.Fatal(hash, e)
	}
	if e = work.Stage(chosen); e != nil {
		t.Fatal(e)
	}
	if e = work.CheckIndex(); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(real); e != nil || !bytes.Equal(b, before) {
		t.Fatal("alternate staging changed actual index", e)
	}
	if b, ok, e := work.ReadBlob("", chosen, 1024); e != nil || !ok || string(b) != "chosen" {
		t.Fatal("alternate index did not stage chosen file", e)
	}
	if _, ok, e := work.ReadBlob("", r.Abs("literal1.txt"), 1024); e != nil || ok {
		t.Fatal("wildcard path expanded", e)
	}
	if e = work.Unstage(chosen); e != nil {
		t.Fatal(e)
	}
	if _, ok, e := work.ReadBlob("", chosen, 1024); e != nil || ok {
		t.Fatal("unstage did not target alternate index", e)
	}
	if _, e = r.InIndex(real); e == nil {
		t.Fatal("real index accepted as alternate")
	}
	if _, e = r.InIndex(filepath.Join(t.TempDir(), "index.mana-foreign")); e == nil {
		t.Fatal("foreign Git directory accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	canceled := *work
	canceled.ctx = ctx
	if e = canceled.Unstage(chosen); e == nil {
		t.Fatal("cancellation treated as unborn HEAD")
	}
}
