// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi diffview.go wrapsDiff/toggleDiffWrap/keepTopRow and
// columns.go ownWrap. MyGo RichText lays out the original styled text.
package main

type reviewGeometry struct {
	width, size, height float32
	font                string
	features            string
	weight              int
	split, wrap         bool
}

func (a *application) reviewWraps(s *sessionView) bool {
	if a.settings == nil {
		return false
	}
	if s.reviewWrap != nil && s.reviewWrapGen == a.settings.WrapGen {
		return *s.reviewWrap
	}
	return a.settings.WordWrap
}

func (a *application) wrapReviewTarget() *sessionView {
	if a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal {
		return nil
	}
	if a.scmReviewVisible() {
		if f := a.fileSpace(); f != nil && f.scm != nil {
			return f.scm.review
		}
		return nil
	}
	if tab := a.activeDiffTab(); tab != nil {
		return tab.state.review
	}
	if !a.showFiles {
		return a.selected
	}
	return nil
}

func (a *application) toggleReviewWrap(s *sessionView) {
	if s == nil {
		return
	}
	a.ensureSettings()
	row, inset, positioned := s.reviewList.ViewPosition()
	w := !a.reviewWraps(s)
	s.reviewWrap, s.reviewWrapGen = &w, a.settings.WrapGen
	if !s.usesReviewModel() {
		setReviewLayout(s, "inline")
	}
	if positioned {
		s.reviewList.RestorePosition(row, inset)
	}
	if f := a.fileSpace(); f != nil {
		a.scheduleFileLayout(f)
	}
}

func keepReviewGeometry(s *sessionView, geometry reviewGeometry) {
	if s.reviewGeometryKnown && s.reviewGeometry != geometry {
		if row, inset, ok := s.reviewList.ViewPosition(); ok {
			if p := captureDiffPosition(s, row, inset); p != nil && s.reviewGeometry.split != geometry.split {
				rows := s.reviewModel.Split
				if !geometry.split {
					rows = s.reviewModel.Unified
				}
				next, exact := findDiffPositionRows(s, rows, p)
				if !exact && p.Kind == "line" {
					for i, r := range rows {
						file := s.reviewModel.Files[r.File]
						if file.Path == p.Path && file.Layer == p.Layer && r.Kind == "line" && (p.New >= 0 && r.New == p.New || p.New < 0 && r.Old == p.Old) {
							next = i
							break
						}
					}
				}
				if next >= 0 {
					row = next
				}
			}
			s.reviewList.RestorePosition(row, inset)
		}
	}
	s.reviewGeometry, s.reviewGeometryKnown = geometry, true
}
