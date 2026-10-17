package git

import "testing"

func TestWorktreeParserKeepsUnusualPaths(t *testing.T) {
	path := "/tmp/work tree\nquoted\"name"
	records := "worktree " + path + "\x00HEAD 123456\x00branch refs/heads/topic\x00\x00"
	if got := worktreeForBranch("/tmp", records, "topic"); got != path {
		t.Fatalf("NUL parser changed path %q", got)
	}
}
