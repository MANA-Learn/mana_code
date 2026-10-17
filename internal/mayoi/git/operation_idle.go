// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// State names derive from Mayoi git.go InProgress at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA adds fail-closed reads
// for operations whose recovery format does not capture Git sequencer state.
package git

import (
	"fmt"
	"mana/internal/mayoi/vfs"
)

// EnsureIdle reads the directory itself, rather than treating failed stats as
// missing markers. Remote disconnects and metadata read failures are errors.
func (r *Repo) EnsureIdle() error {
	if e := r.Context().Err(); e != nil {
		return e
	}
	entries, e := vfs.ReadDir(r.Dir)
	if e != nil {
		return fmt.Errorf("cannot inspect Git operation state: %w", e)
	}
	for _, entry := range entries {
		var op string
		switch entry.Name {
		case "rebase-merge", "rebase-apply":
			op = "rebase"
		case "MERGE_HEAD":
			op = "merge"
		case "CHERRY_PICK_HEAD":
			op = "cherry-pick"
		case "REVERT_HEAD":
			op = "revert"
		case "sequencer":
			op = "sequencer operation"
		case "BISECT_START":
			op = "bisect"
		}
		if op != "" {
			return fmt.Errorf("%s is in progress; finish or abort it before this operation", op)
		}
	}
	return r.Context().Err()
}
