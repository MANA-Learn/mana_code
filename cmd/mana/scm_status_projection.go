// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff git.go setStatus:
// retain an unchanged status projection. MANA builds immutable rows on workers.
package main

import "mana/internal/mayoi/git"

func retainSCMStatus(previous, status *git.Status) *git.Status {
	if previous.Equal(status) {
		return previous
	}
	return status
}

func projectSCMStatus(root string, previous, status *git.Status, history []git.Commit, limit int, previousRows []scmRow, historyRead bool) ([]scmRow, bool) {
	same := previous.Equal(status)
	// History paging/refs can change while the status and HEAD remain equal.
	if !historyRead && previousRows != nil && same {
		return previousRows, same
	}
	return buildSCMRows(root, status, history, limit), same
}
