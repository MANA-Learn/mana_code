// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/diffview.go openChanges/showChanges/lineAt
// at the UPSTREAM.md pin. MANA uses the existing scoped SCM reader and model.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/review"
	"path/filepath"
)

func (a *application) openChangesAllowed() bool {
	f := a.fileSpace()
	if f == nil || f.closed || a.settingsOpen || a.tabTerminal || f.editorStagePreview != nil {
		return false
	}
	if a.scmReviewVisible() || !a.showFiles || a.activeDiffTab() != nil {
		s := a.activeReview()
		g := reviewSCMState(f, s)
		return s != nil && !s.reviewLoading && s.reviewModel != nil && s.reviewRevealPath == "" && (g == nil || !g.reviewRunning && g.revealPath == "")
	}
	_, d := a.activeDocument()
	return d != nil && !d.Untitled() || f.activeImage != nil
}

func (a *application) openChanges() {
	if !a.openChangesAllowed() {
		return
	}
	if a.scmReviewVisible() || !a.showFiles || a.activeDiffTab() != nil {
		a.openReviewFile(a.activeReview())
		return
	}
	f, d := a.activeDocument()
	path := ""
	if d != nil {
		path = d.Path()
	} else if f.activeImage != nil {
		path = f.activeImage.path
	}
	if !pathWithin(f.root, path) {
		return
	}
	rel, err := filepath.Rel(f.root, path)
	if err != nil {
		return
	}
	if tab := a.openDiffTab(f, scmChoice{all: true, key: "all"}); tab != nil {
		tab.positionRestored = true // an explicit file reveal supersedes saved scroll
		f.sourceControl().stale = true
		tab.state.revealPath = filepath.ToSlash(rel)
		tab.state.revealLayer = ""
	}
}

// revealReviewPath is consumed only after the selected immutable read/model
// completes, so an old SCM preview cannot satisfy a new navigation request.
func (a *application) revealReviewPath(s *sessionView, rows []review.Row) {
	if s.reviewRevealPath == "" || s.reviewLoading {
		return
	}
	path := s.reviewRevealPath
	layer := s.reviewRevealLayer
	s.reviewRevealPath = ""
	s.reviewRevealLayer = ""
	target := -1
	for i, row := range rows {
		if row.Kind == "file" && s.reviewModel.Files[row.File].Path == path {
			if target < 0 {
				target = i
			}
			if layer != "" && s.reviewModel.Files[row.File].Layer == layer || layer == "" && s.reviewModel.Files[row.File].Layer == "Unstaged" {
				target = i
				break
			}
		}
	}
	if target >= 0 {
		s.reviewCursor = target
		s.reviewSelecting = false
		s.reviewList.ScrollTo(target, ui.Start)
		return
	}
	a.status = "No Git changes for " + path + "."
}

// reviewFileAt follows Mayoi's new-side mapping for an old-only row: use the
// line after the nearest preceding new-side line within the same file.
func reviewFileAt(s *sessionView, at int) (string, int) {
	rows := s.reviewRows()
	if at < 0 || at >= len(rows) {
		return "", 0
	}
	file := rows[at].File
	f := s.reviewModel.Files[file]
	if !f.NewExists || f.Note != "" {
		return "", 0
	}
	for i := at; i >= 0 && rows[i].File == file; i-- {
		if n := rows[i].New; n >= 0 {
			if i < at {
				n++
			}
			return f.Path, n + 1
		}
	}
	return f.Path, 1
}

func (a *application) openReviewFile(s *sessionView) {
	if s == nil || s.reviewLoading || s.reviewModel == nil {
		return
	}
	f := a.fileSpace()
	if f == nil || f.root != s.data.Dir {
		return
	}
	at := s.reviewCursor
	if _, _, selected := s.selectedReviewRange(); !selected {
		first, last := s.reviewList.Visible()
		if first <= last && (at < first || at > last) {
			at = first
		}
	}
	path, line := reviewFileAt(s, at)
	g := reviewSCMState(f, s)
	if path == "" && g != nil && g.live != nil {
		rows := s.reviewRows()
		if at >= 0 && at < len(rows) {
			input := s.reviewModel.Files[rows[at].File].Input
			staged := input.Layer == "Staged" || !g.choice.all && g.choice.group == groupStaged
			key := fmt.Sprintf("%t\x00%s", staged, input.Path)
			if file := g.live.byKey[key]; file != nil {
				exists := file.loaded && file.input.NewExists || liveDocument(f, file.spec.entry.Path) != nil
				if !file.loaded {
					indexSide := file.spec.group == groupStaged || file.spec.group == groupCommits
					exists = exists || indexSide && file.spec.entry.X != 'D' || !indexSide && file.spec.entry.Y != 'D'
				}
				if exists {
					path, line = input.Path, 1
				}
			}
		}
	}
	if path == "" {
		a.status = "No working file at the selected diff row."
		return
	}
	abs := filepath.Join(f.root, filepath.FromSlash(path))
	if !pathWithin(f.root, abs) {
		return
	}
	a.showSearch = false
	a.openAt(f, abs, func(d *editor.Document) { d.GoTo(line, 1) })
}
