// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts unchanged-state projection lifetime from pinned Mayoi
// 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/git.go setStatus.
// MANA keeps a separate disk-read generation for its asynchronous live diff.
package main

import "mana/internal/mayoi/git"

// An unchanged status and private-buffer set describe the same files. Reuse
// their manifest while invalidating saved contents after each completed read.
// A running read keeps its token, as in listLiveSCM; periodic polling must not
// repeatedly discard slow IO. Status/buffer/history changes still rebuild.
func (s *scmLiveReview) reuseManifest(status *git.Status, read uint64, signature string) bool {
	if !s.listed || s.commit != nil || status == nil || s.status != status || s.dirty != signature {
		return false
	}
	if s.statusRead != read {
		s.statusRead = read
		s.diskEpoch++
		for _, file := range s.files {
			if !file.running {
				file.diskEpoch = s.diskEpoch
			}
		}
	}
	return true
}
