package sourcecontrol

import (
	"mana/internal/mayoi/remote"
	"testing"
)

func TestCommitScopeDoesNotHideCaseDifferentRemoteStagedPaths(t *testing.T) {
	root := remote.Path("host", "/repo/Foo")
	if SameScope(root, remote.Path("host", "/repo/foo/code.txt")) {
		t.Fatal("outside staged path would be hidden by Windows case folding")
	}
	if !SameScope(root, remote.Path("host", "/repo/Foo/code.txt")) {
		t.Fatal("inside staged path was rejected")
	}
	if SameScope(root, root) || !WithinScope(root, root) {
		t.Fatal("file and worktree containment confused")
	}
}
