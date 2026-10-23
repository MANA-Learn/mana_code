// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi diffview.go commitTab/showCommit/previewCommit.
// MANA retains the SCM list beside its existing guarded editor columns.
package main

import (
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/settings"
	"path/filepath"
)

// showSCMChanges adapts Mayoi scm.go openChange and diffview.go showChanges:
// one working Changes tab, with file/index layer as navigation rather than
// another independently selected diff. Historical commits stay separate.
func (a *application) showSCMChanges(f *fileWorkspace, row *scmRow) *diffTab {
	if f == nil || f.closed {
		return nil
	}
	if row != nil && row.group == groupMerge {
		entry := row.entry
		f.sourceControl().choice = scmChoice{entry: &entry, group: row.group, key: row.key}
		a.openFile(f, row.entry.Path)
		return nil
	}
	g := f.sourceControl()
	choice := scmChoice{all: true, key: "all"}
	if row != nil {
		entry := row.entry
		choice = scmChoice{entry: &entry, group: row.group, key: row.key}
	}
	tab := a.openDiffTab(f, scmChoice{all: true, key: "all"})
	if tab == nil {
		return nil
	}
	g.reviewGeneration++
	g.reviewRunning = false
	g.choice, g.editor, g.focusList = choice, true, false
	a.scmVisible = true
	if row != nil {
		rel, err := filepath.Rel(f.root, row.entry.Path)
		if err == nil {
			tab.positionRestored = true
			tab.state.revealPath = filepath.ToSlash(rel)
			tab.state.revealLayer = "Unstaged"
			if row.group == groupStaged {
				tab.state.revealLayer = "Staged"
			}
		}
	} else {
		tab.state.revealPath, tab.state.revealLayer = "", ""
		if tab.state.review != nil {
			tab.state.review.reviewRevealPath, tab.state.review.reviewRevealLayer = "", ""
		}
	}
	return tab
}

func (a *application) scmReviewVisible() bool {
	if !a.scmVisible {
		return false
	}
	f := a.fileSpace()
	return f == nil || f.scm == nil || !f.scm.editor
}

func (a *application) showCommitTab(f *fileWorkspace, commit git.Commit, keep bool) *diffTab {
	if f == nil || f.closed {
		return nil
	}
	a.cancelLayoutRestore(f)
	g := f.sourceControl()
	g.stopLive()
	choice := scmChoice{key: "commit:" + commit.Hash, commit: &commit, group: groupCommits}
	var tab *diffTab
	var owner *fileColumn
	for _, col := range f.columns {
		if col.locked {
			continue
		}
		for _, candidate := range col.diffs {
			if !candidate.closed && candidate.state.choice.commit != nil && candidate.state.choice.commit.Hash == commit.Hash {
				tab, owner = candidate, col
				break
			}
		}
		if tab != nil {
			break
		}
	}
	if tab == nil {
		owner = a.imageOpenColumn(f)
		request := a.beginPreviewOpen(owner, choice.key, !keep)
		tab = a.addDiffTab(f, owner, choice, settings.Tab{})
		a.showDiffTab(f, owner, tab)
		a.finishPreviewOpen(f, owner, columnTab{diff: tab}, request)
	} else {
		owner.previewPending = nil
		if keep {
			a.keepPreviewTab(f, owner, columnTab{diff: tab})
		}
		a.showDiffTab(f, owner, tab)
	}
	g.choice, g.editor = choice, true
	g.selected = -1
	for i, row := range g.visibleRows() {
		if row.key == choice.key {
			g.selected = i
			break
		}
	}
	a.scmVisible = true
	g.focusList = !keep
	if !keep {
		a.clearColumnFocus(f)
	}
	return tab
}

func (a *application) chooseSCMRow(f *fileWorkspace, row scmRow, keep bool) {
	if row.header {
		return
	}
	if row.dir != "" {
		a.post(func() { a.toggleSCMDir(f, row) })
		return
	}
	if row.more {
		f.scm.limit += 50
		f.scm.stale = true
	} else if row.commit != nil {
		a.showCommitTab(f, *row.commit, keep)
	} else {
		a.showSCMChanges(f, &row)
	}
}
