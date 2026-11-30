package workspace

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func creationWorktrees(t *testing.T, root string) []string {
	t.Helper()
	var paths []string
	for _, line := range strings.Split(string(gitOK(t, root, "worktree", "list", "--porcelain")), "\n") {
		if path, ok := strings.CutPrefix(line, "worktree "); ok {
			paths = append(paths, filepath.Clean(filepath.FromSlash(path)))
		}
	}
	return paths
}

func TestSessionCreationRefusesUnsupportedHEADBeforeCheckout(t *testing.T) {
	for _, kind := range []string{"submodule", "symbolic link", "oversized file"} {
		t.Run(kind, func(t *testing.T) {
			store, root := fixture(t)
			peer, err := store.Create(root, "peer")
			if err != nil {
				t.Fatal(err)
			}
			peerBefore, err := Capture(peer.Dir)
			if err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "submodule":
				id := strings.TrimSpace(string(gitOK(t, root, "rev-parse", "HEAD")))
				gitOK(t, root, "update-index", "--add", "--cacheinfo", "160000,"+id+",nested")
			case "symbolic link":
				id := strings.TrimSpace(string(gitOK(t, root, "hash-object", "-w", "hello.txt")))
				gitOK(t, root, "update-index", "--add", "--cacheinfo", "120000,"+id+",link")
			case "oversized file":
				if err := os.WriteFile(filepath.Join(root, "large.bin"), make([]byte, (16<<20)+1), 0600); err != nil {
					t.Fatal(err)
				}
				gitOK(t, root, "add", "large.bin")
			}
			gitOK(t, root, "commit", "-m", "unsupported checkpoint")
			before := creationWorktrees(t, root)
			indexPath := filepath.Join(root, ".git", "index")
			index, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = store.Create(root, "refused"); err == nil {
				t.Fatal("unsupported HEAD accepted", kind)
			}
			if after := creationWorktrees(t, root); !reflect.DeepEqual(before, after) {
				t.Fatal("unsupported HEAD left an extra checkout", before, after, err)
			}
			if len(store.Sessions) != 1 || store.Sessions[0] != peer {
				t.Fatal("existing session registry changed")
			}
			if after, e := os.ReadFile(indexPath); e != nil || !bytes.Equal(index, after) {
				t.Fatal("source index changed", e)
			}
			peerAfter, e := Capture(peer.Dir)
			if e != nil || !reflect.DeepEqual(peerBefore, peerAfter) {
				t.Fatal("peer changed", e)
			}
		})
	}
}

func TestSessionCreationSaveFailureKeepsRegistryAndReportsRetainedWorktree(t *testing.T) {
	store, root := fixture(t)
	peer, err := store.Create(root, "peer")
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, "hello.txt", "source private changes\n")
	before, err := Capture(root)
	if err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(store.Root, "sessions.json")
	state, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	paths := creationWorktrees(t, root)
	if err := os.Mkdir(statePath+".tmp", 0700); err != nil {
		t.Fatal(err)
	}
	_, err = store.Create(root, "cannot save")
	if err == nil {
		t.Fatal("blocked state persistence succeeded")
	}
	if len(store.Sessions) != 1 || store.Sessions[0] != peer {
		t.Fatalf("unsaved session leaked into registry: %d; %v", len(store.Sessions), err)
	}
	if after, e := os.ReadFile(statePath); e != nil || !bytes.Equal(state, after) {
		t.Fatal("persisted sessions changed", e)
	}
	remaining := creationWorktrees(t, root)
	if len(remaining) != len(paths)+1 {
		t.Fatal("failed checkout should be retained for explicit recovery", remaining)
	}
	var retained string
	for _, path := range remaining {
		found := false
		for _, old := range paths {
			found = found || old == path
		}
		if !found {
			retained = path
		}
	}
	// Git reports physical paths on macOS (/private/var), while the store can
	// retain the equivalent /var spelling inherited from the temp directory.
	reported := strings.TrimPrefix(err.Error(), "session was not registered; worktree retained at ")
	reported, _, hasRecovery := strings.Cut(reported, " for recovery (no files removed): ")
	retainedInfo, retainedErr := os.Stat(retained)
	reportedInfo, reportedErr := os.Stat(reported)
	if retained == "" || !hasRecovery || retainedErr != nil || reportedErr != nil || !os.SameFile(retainedInfo, reportedInfo) {
		t.Fatal("missing retained worktree path", retained, err)
	}
	if data, e := os.ReadFile(filepath.Join(retained, "hello.txt")); e != nil || string(data) != "original\r\n" {
		t.Fatal("retained checkpoint missing or copied source dirt", e)
	}
	after, e := Capture(root)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("source worktree changed", e)
	}
	reloaded, e := New(store.Root)
	if e != nil || len(reloaded.Sessions) != 1 {
		t.Fatal("reloaded registry changed", e)
	}
}

func TestSessionCreationPostCheckoutFailureReportsRecoveryPath(t *testing.T) {
	store, root := fixture(t)
	before, err := Capture(root)
	if err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(root, ".git", "hooks")
	gitOK(t, root, "config", "core.hooksPath", hooks)
	// This hook affects only the new checkout's index, never the source index.
	hook := "#!/bin/sh\nprintf broken > \"$(git rev-parse --git-path index)\"\n"
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(hook), 0755); err != nil {
		t.Fatal(err)
	}
	paths := creationWorktrees(t, root)
	_, err = store.Create(root, "hook failure")
	if err == nil {
		t.Fatal("corrupt checkout index accepted")
	}
	remaining := creationWorktrees(t, root)
	if len(remaining) != len(paths)+1 || !strings.Contains(err.Error(), "retained") {
		t.Fatal("missing retained-checkout explanation", remaining, err)
	}
	if len(store.Sessions) != 0 {
		t.Fatal("failed checkpoint published a session")
	}
	after, e := Capture(root)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("hook failure changed source", e)
	}
}
