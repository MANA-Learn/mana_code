package workspace

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJunctionCheckpointRejectsRedirectedParents(t *testing.T) {
	for _, kind := range []string{"metadata", "outside", "inside"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "src")
			if kind == "metadata" {
				target = filepath.Join(root, ".git")
			}
			if kind == "outside" {
				target = filepath.Join(t.TempDir(), "outside")
			}
			if err := os.MkdirAll(target, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, "keep.txt"), []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(root, "alias")
			testfs.Junction(t, alias, target)
			if path, err := ResolvePath(root, "alias/keep.txt"); err == nil {
				t.Fatal("checkpoint traversed a redirected parent", kind, path)
			}
			if kind == "inside" {
				if _, err := ResolvePath(root, "src/keep.txt"); err != nil {
					t.Fatal("ordinary checkpoint path rejected", err)
				}
			}
			if data, err := os.ReadFile(filepath.Join(target, "keep.txt")); err != nil || string(data) != "preserved" {
				t.Fatal("target changed", err)
			}
		})
	}
}

func TestWindowsJunctionCannotRollbackAnotherManagedSession(t *testing.T) {
	store, source := fixture(t)
	peer, err := store.Create(source, "Peer")
	if err != nil {
		t.Fatal(err)
	}
	put(t, peer.Dir, "hello.txt", "peer private changes\n")
	beforePeer, err := Capture(peer.Dir)
	if err != nil {
		t.Fatal(err)
	}
	beforeSource, err := Capture(source)
	if err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(store.Root, "worktrees", "redirected")
	testfs.Junction(t, alias, peer.Dir)
	redirected := &Session{ID: "redirected", Name: "Redirected", Project: source, Dir: alias, Base: peer.Base}
	if _, err := store.Preview(redirected, false); err == nil {
		t.Fatal("redirected session preview accepted")
	}
	if err := store.Apply(redirected, Preview{SessionID: redirected.ID, Digest: digest(beforePeer)}); err == nil {
		t.Fatal("redirected session rollback accepted")
	}
	afterPeer, err := Capture(peer.Dir)
	if err != nil {
		t.Fatal(err)
	}
	afterSource, err := Capture(source)
	if err != nil {
		t.Fatal(err)
	}
	if digest(beforePeer) != digest(afterPeer) || digest(beforeSource) != digest(afterSource) {
		t.Fatal("rollback changed another session or the source")
	}
}
