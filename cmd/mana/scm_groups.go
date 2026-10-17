// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/scm.go groupStatus.
package main

import (
	"fmt"
	"mana/internal/mayoi/git"
	"slices"
	"strings"
)

func scmEntryKey(group scmGroup, path string) string { return fmt.Sprintf("file:%d:%s", group, path) }

// scmGroup is a group of the changes the source control view lists.
type scmGroup int

const (
	groupMerge scmGroup = iota // in conflict
	groupStaged
	groupChanges
	groupUntracked
	groupCommits // the last commits of HEAD
	groupCount
)

var groupNames = [groupCount]string{"Merge Changes", "Staged Changes", "Changes", "Untracked", "Commits"}

func groupStatus(st *git.Status) [groupCount][]git.Entry {
	var out [groupCount][]git.Entry
	if st == nil {
		return out
	}
	for _, e := range st.Entries {
		switch {
		case e.Conflicted():
			out[groupMerge] = append(out[groupMerge], e)
		case e.Untracked():
			out[groupUntracked] = append(out[groupUntracked], e)
		default:
			if e.Staged() {
				out[groupStaged] = append(out[groupStaged], e)
			}
			if e.Unstaged() {
				out[groupChanges] = append(out[groupChanges], e)
			}
		}
	}
	for i, es := range out {
		slices.SortFunc(es, func(x, y git.Entry) int { return strings.Compare(x.Path, y.Path) })
		out[i] = slices.Clip(es)
	}
	return out
}
