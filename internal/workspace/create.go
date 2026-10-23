// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Check the committed tree rather than the source index or dirty files. Pin
// that same commit for checkout so a concurrent HEAD move cannot substitute
// an unchecked tree. Capture still checks the actual checkout after filters
// and hooks, whose output can differ from Git's immutable blob sizes.
func checkpointHead(root string) (string, error) {
	data, err := Git(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("isolated sessions require an initial commit: %w", err)
	}
	head := strings.TrimSpace(string(data))
	tree, err := Git(root, "ls-tree", "-r", "-l", "-z", "--full-tree", head)
	if err != nil {
		return "", err
	}
	var total int64
	for _, record := range bytes.Split(tree, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		meta, path, ok := strings.Cut(string(record), "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 {
			return "", errors.New("invalid committed tree metadata")
		}
		switch fields[0] {
		case "160000":
			return "", fmt.Errorf("cannot create isolated session: HEAD contains a submodule at %q; session checkpoints support regular files only; use repository Files/SCM instead", path)
		case "120000":
			return "", fmt.Errorf("cannot create isolated session: HEAD contains a symbolic link at %q; session checkpoints support regular files only; use repository Files/SCM instead", path)
		case "100644", "100755":
		default:
			return "", fmt.Errorf("session checkpoint does not support file mode %s at %q", fields[0], path)
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if fields[1] != "blob" || err != nil || size < 0 {
			return "", errors.New("invalid committed blob metadata")
		}
		if size > 16<<20 {
			return "", fmt.Errorf("session checkpoint file exceeds 16 MiB at %q; use repository Files/SCM instead", path)
		}
		total += size
		if total > 64<<20 {
			return "", errors.New("session checkpoint exceeds 64 MiB in HEAD; use repository Files/SCM instead")
		}
	}
	return head, nil
}

func retainedSessionWorktree(dir string, cause error) error {
	return fmt.Errorf("session was not registered; worktree retained at %s for recovery (no files removed): %w", dir, cause)
}
