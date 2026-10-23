// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Scroll/layout restoration follows Mayoi columns.go restoreTab/splitRight
// at the UPSTREAM.md pin. MANA resolves a file/line anchor after lazy loading
// instead of persisting a row offset whose preceding files may be unloaded.
package main

import (
	"math"

	"mana/internal/mayoi/review"
	"mana/internal/mayoi/settings"
)

func captureDiffPosition(view *sessionView, row int, inset float64) *settings.DiffPosition {
	rows := view.reviewRows()
	if row < 0 || row >= len(rows) {
		return nil
	}
	r := rows[row]
	file := view.reviewModel.Files[r.File]
	return &settings.DiffPosition{Path: file.Path, Layer: file.Layer, Kind: r.Kind, Old: r.Old, New: r.New, Inset: inset}
}

func validDiffPosition(f *fileWorkspace, p *settings.DiffPosition) bool {
	return p != nil && layoutPath(f.root, p.Path) != "" && !math.IsNaN(p.Inset) && !math.IsInf(p.Inset, 0) && math.Abs(p.Inset) <= 1_000_000
}

func findDiffPosition(view *sessionView, p *settings.DiffPosition) (int, bool) {
	return findDiffPositionRows(view, view.reviewRows(), p)
}

func findDiffPositionRows(view *sessionView, rows []review.Row, p *settings.DiffPosition) (int, bool) {
	fallback := -1
	for i, r := range rows {
		file := view.reviewModel.Files[r.File]
		if file.Path != p.Path || file.Layer != p.Layer {
			continue
		}
		if r.Kind == "file" {
			fallback = i
		}
		if r.Kind == p.Kind && r.Old == p.Old && r.New == p.New {
			return i, true
		}
	}
	return fallback, false
}

func (a *application) restoreDiffPosition(f *fileWorkspace, tab *diffTab) {
	if tab.positionRestored {
		return
	}
	g := tab.state
	view := g.review
	if view == nil {
		return
	}
	if !validDiffPosition(f, tab.saved.DiffScroll) && !validDiffPosition(f, tab.saved.DiffCaret) {
		tab.positionRestored = true
		return
	}
	if !tab.positionRequested {
		p := tab.saved.DiffScroll
		if !validDiffPosition(f, p) {
			p = tab.saved.DiffCaret
		}
		g.revealPath = p.Path
		g.revealLayer = p.Layer
		tab.positionRequested = true
		return
	}
	if g.reviewRunning || view.reviewLoading || view.reviewModel == nil || g.revealPath != "" || view.reviewRevealPath != "" {
		return
	}
	if p := tab.saved.DiffScroll; validDiffPosition(f, p) {
		if row, exact := findDiffPosition(view, p); row >= 0 {
			inset := 0.0
			if exact {
				inset = p.Inset
			}
			view.reviewList.RestorePosition(row, inset)
		}
	}
	if p := tab.saved.DiffCaret; validDiffPosition(f, p) {
		if row, _ := findDiffPosition(view, p); row >= 0 {
			view.reviewCursor = row
		}
	}
	tab.positionRestored = true
}

func (a *application) trackDiffPosition(f *fileWorkspace, tab *diffTab) {
	g := tab.state
	view := g.review
	if !tab.positionRestored || view == nil || view.reviewModel == nil || view.reviewLoading || g.reviewRunning {
		return
	}
	row, inset, ok := view.reviewList.ViewPosition()
	if !ok {
		return
	}
	scroll, caret := captureDiffPosition(view, row, inset), captureDiffPosition(view, view.reviewCursor, 0)
	if scroll == nil || caret == nil {
		return
	}
	if !tab.positionTracked || tab.lastScroll != *scroll || tab.lastCaret != *caret {
		tab.positionTracked = true
		tab.lastScroll, tab.lastCaret = *scroll, *caret
		a.scheduleFileLayout(f)
	}
}
