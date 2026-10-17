// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Selection/excerpt flow follows Mayoi review.go commentDiff/copyExcerpt at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; snapshot/layer binding is MANA.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
)

func (s *sessionView) reviewRows() []review.Row {
	if s.reviewModel == nil {
		return nil
	}
	if s.reviewLayoutKnown && !s.reviewRenderedSplit {
		return s.reviewModel.Unified
	}
	return s.reviewModel.Split
}
func (s *sessionView) selectedReviewRange() (int, int, bool) {
	rows := s.reviewRows()
	if !s.reviewSelecting || s.reviewModel == nil || s.reviewSelectedKey != s.reviewModel.Key || s.reviewSelectedSplit != s.reviewRenderedSplit || s.reviewSelectedN != len(rows) {
		return 0, 0, false
	}
	lo, hi := min(s.reviewAnchorRow, s.reviewCursor), max(s.reviewAnchorRow, s.reviewCursor)
	return lo, hi, lo >= 0 && hi < len(rows)
}
func selectReviewLine(s *sessionView, row int, mods ui.Modifiers) {
	rows := s.reviewRows()
	if row < 0 || row >= len(rows) || rows[row].Kind != "line" {
		return
	}
	_, _, valid := s.selectedReviewRange()
	if !valid || mods&ui.Shift == 0 {
		s.reviewAnchorRow = row
	}
	s.reviewSelecting = true
	s.reviewCursor = row
	s.reviewSelectedKey = s.reviewModel.Key
	s.reviewSelectedSplit = s.reviewRenderedSplit
	s.reviewSelectedN = len(rows)
}
func moveReviewSelection(s *sessionView, step int, extend bool) {
	rows := s.reviewRows()
	if len(rows) == 0 {
		return
	}
	at := s.reviewCursor
	if at < 0 || at >= len(rows) {
		at = 0
	}
	for next := at + step; next >= 0 && next < len(rows); next += step {
		if rows[next].Kind == "line" {
			mods := ui.Modifiers(0)
			if extend {
				mods = ui.Shift
			}
			selectReviewLine(s, next, mods)
			s.reviewList.ScrollIntoView(next)
			return
		}
	}
}

func (a *application) selectedReviewNote(s *sessionView) (*reviewnote.Note, error) {
	lo, hi, ok := s.selectedReviewRange()
	if !ok {
		return nil, nil
	}
	rows := s.reviewRows()
	fileIndex := rows[s.reviewCursor].File
	selected := []review.Row{}
	for _, row := range rows[lo : hi+1] {
		if row.File == fileIndex {
			selected = append(selected, row)
		}
	}
	file := s.reviewModel.Files[fileIndex]
	n, e := reviewnote.Excerpt(file, selected)
	if e == nil {
		n.Layer, n.Commit = a.reviewLayer(s, file)
		n.Staged = n.Layer == "Staged" && n.Commit == ""
	}
	return n, e
}
func (a *application) commentSelectedReview(s *sessionView) bool {
	n, e := a.selectedReviewNote(s)
	if e != nil {
		a.reportError(e.Error())
		return true
	}
	if n == nil {
		return false
	}
	a.startReviewDraft(s.data.Dir, n)
	return true
}
func (a *application) copyReviewExcerpt() {
	s := a.commentReviewView()
	if s == nil {
		return
	}
	n, e := a.selectedReviewNote(s)
	if e != nil {
		a.reportError(e.Error())
		return
	}
	if n == nil {
		a.status = "Choose diff rows with the gutter controls first"
		return
	}
	a.services.WriteClipboard(reviewnote.Format([]*reviewnote.Note{n}, func(p string) string { return p }))
	a.status = "Copied code excerpt"
}
