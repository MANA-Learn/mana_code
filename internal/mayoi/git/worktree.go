// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, internal/git/worktree.go.
// MANA adaptation: import namespace; platform differences recorded in UPSTREAM.md.
package git

import (
	"fmt"
	"path/filepath"
	"strings"

	"mana/internal/mayoi/remote"
)

// WorktreeInUse reports a branch checked out in another worktree.
type WorktreeInUse struct{ Branch, Path string }

func (e *WorktreeInUse) Error() string {
	return fmt.Sprintf("branch %q is checked out in %s", e.Branch, e.Path)
}

// WorktreeForBranch returns the checkout owning a local branch, in the same
// filesystem namespace as the repository. NUL records preserve unusual paths.
func (r *Repo) WorktreeForBranch(branch string) (string, error) {
	out, err := r.run(nil, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}
	path := worktreeForBranch(r.Root, string(out), branch)
	if path != "" && !remote.Is(r.Root) {
		path = filepath.Clean(path)
	}
	return remote.On(r.Root, path), nil
}

func worktreeForBranch(root, out, branch string) string {
	var path string
	for _, field := range strings.Split(out, "\x00") {
		switch {
		case field == "":
			path = ""
		case strings.HasPrefix(field, "worktree "):
			path = strings.TrimPrefix(field, "worktree ")
		case field == "branch refs/heads/"+branch && path != "":
			return path
		}
	}
	return ""
}

// PruneWorktrees forgets the worktrees whose folders are gone, which keep
// their branches checked out until it does.
func (r *Repo) PruneWorktrees() error {
	_, err := r.run(nil, "worktree", "prune")
	return err
}
