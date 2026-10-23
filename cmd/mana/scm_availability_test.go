// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"mana/internal/mayoi/git"
	"testing"
)

func TestSCMBatchAvailabilityFollowsSnapshotSwitches(t *testing.T) {
	g := &scmState{}
	for _, tc := range []struct {
		name           string
		status         *git.Status
		stage, unstage bool
	}{
		{"nil", nil, false, false},
		{"clean", &git.Status{}, false, false},
		{"working", &git.Status{Entries: []git.Entry{{Path: "a", X: '.', Y: 'M'}}}, true, false},
		{"index", &git.Status{Entries: []git.Entry{{Path: "a", X: 'M', Y: '.'}}}, false, true},
		{"untracked", &git.Status{Entries: []git.Entry{{Path: "new", X: '?', Y: '?'}}}, true, false},
		{"conflict", &git.Status{Entries: []git.Entry{{Path: "conflict", X: 'U', Y: 'U'}}}, true, true},
		{"mixed", &git.Status{Entries: []git.Entry{{Path: "rename", Orig: "old", X: 'R', Y: 'M'}}}, true, true},
		{"clean-again", &git.Status{}, false, false},
		{"nil-again", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g.status = tc.status
			for range 3 {
				if got := g.batchAvailable(false); got != tc.stage {
					t.Fatalf("stage %t, want %t", got, tc.stage)
				}
				if got := g.batchAvailable(true); got != tc.unstage {
					t.Fatalf("unstage %t, want %t", got, tc.unstage)
				}
			}
		})
	}
}
