package main

import (
	"fmt"
	"mana/internal/changes"
	"mana/internal/workspace"
	"strings"
	"time"
)

func (a *application) startMonitor(s *sessionView) {
	if s.monitor != nil || a.watchContext == nil || a.workspaceClosed(s.data.Project, s.data.Dir) {
		return
	}
	s.watchGeneration++
	gen := s.watchGeneration
	s.watchRevision = 0
	m, e := changes.StartDetailed(a.watchContext, s.data.Dir, func() changes.Result {
		raw, layers, key, err := a.store.ReadLayers(s.data)
		return changes.Result{Diff: raw, Review: layers[workspace.SessionView], Layers: layers, Key: key, Err: err}
	}, func(r changes.Result) { a.post(func() { a.receiveDiff(s, gen, r) }) })
	if e != nil {
		s.diffError = e.Error()
		return
	}
	s.monitor = m
}
func (a *application) receiveDiff(s *sessionView, gen int, r changes.Result) {
	if gen != s.watchGeneration || r.Revision <= s.watchRevision {
		return
	}
	s.watchRevision = r.Revision
	if r.Err != nil {
		s.diffError = r.Err.Error()
		return
	}
	s.diffError = ""
	if r.Diff == s.diff && r.Key == s.reviewKey {
		return
	}
	s.reviewKey = r.Key
	s.reviewInputs = r.Review
	s.reviewLayers = r.Layers
	if s.reviewMode != "" {
		s.reviewInputs = r.Layers[s.reviewMode]
	}
	s.reviewBuild++ // Invalidate comparisons still running for an older revision.
	if !s.usesReviewModel() {
		s.reviewModel = nil
		s.reviewLoading = false
	}
	if s.usesReviewModel() {
		a.buildReview(s)
	}
	if f := a.files[s.data.Dir]; f != nil {
		a.scheduleSearch(f)
	}
	s.diff = r.Diff
	s.lines = strings.Split(r.Diff, "\n")
	s.rowKeys = diffKeys(s.lines)
	s.updated = time.Now()
	// A rollback preview is a promise about one version, never about later edits.
	if a.selected == s {
		a.preview = nil
		a.hunkPreview = nil
	}
}
func (a *application) refresh() {
	if a.selected != nil {
		a.refreshSession(a.selected)
	}
}
func (a *application) refreshSession(s *sessionView) {
	if a.workspaceClosed(s.data.Project, s.data.Dir) {
		return
	}
	if s.monitor == nil {
		a.startMonitor(s)
	}
	if s.monitor != nil {
		s.monitor.Request()
	}
}
func diffKeys(lines []string) []string {
	keys := make([]string, len(lines))
	file := "summary"
	seen := map[string]int{}
	for i, line := range lines {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "+++ New file: ") {
			file = line
		}
		base := file + "\x00" + line
		seen[base]++
		keys[i] = fmt.Sprintf("%s\x00%d", base, seen[base])
	}
	return keys
}
