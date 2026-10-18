// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi git.go InProgress/Continue/Abort at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA adds checked state reads.
package git

import (
	"errors"
	"mana/internal/mayoi/vfs"
	"path/filepath"
	"strings"
)

func (r *Repo) OperationIndexPaths() ([]string, error) {
	out, err := r.run(nil, "ls-files", "--cached", "-z")
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

func (r *Repo) OperationTreePaths(commit string) ([]string, error) {
	out, err := r.run(nil, "ls-tree", "-rz", "--name-only", "--full-tree", commit)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

func (r *Repo) CurrentOperation() (Op, error) {
	if err := r.Context().Err(); err != nil {
		return "", err
	}
	entries, err := vfs.ReadDir(r.Dir)
	if err != nil {
		return "", err
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name] = true
	}
	switch {
	case names["rebase-merge"] || names["rebase-apply"]:
		return OpRebase, nil
	case names["CHERRY_PICK_HEAD"]:
		return OpCherryPick, nil
	case names["REVERT_HEAD"]:
		return OpRevert, nil
	case names["MERGE_HEAD"]:
		return OpMerge, nil
	case names["sequencer"]:
		data, err := vfs.ReadFileLimit(filepath.Join(r.Dir, "sequencer", "todo"), 16<<20)
		if err != nil {
			return "", err
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
				continue
			}
			switch fields[0] {
			case "pick":
				return OpCherryPick, nil
			case "revert":
				return OpRevert, nil
			default:
				return "", errors.New("unknown Git sequencer operation")
			}
		}
		return OpCherryPick, nil // An empty sequencer still needs native cleanup.
	}
	return "", nil
}

func (r *Repo) checkOperation(op Op) error {
	switch op {
	case OpMerge, OpRebase, OpCherryPick, OpRevert:
	default:
		return errors.New("unsupported Git operation")
	}
	current, err := r.CurrentOperation()
	if err != nil {
		return err
	}
	if current != op {
		return errors.New("Git operation changed; refresh before continuing or aborting")
	}
	return nil
}
