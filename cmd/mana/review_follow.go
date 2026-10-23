package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"path/filepath"
	"strings"
)

type reviewSource struct {
	file          *review.File
	layer, commit string
}

// Only immutable model/snapshot data crosses the worker boundary. A newer
// model or note generation discards the result, never overwriting an edit.
func (a *application) ensureReviewAnchors(s *sessionView) {
	model := s.reviewModel
	if model == nil || s.reviewLoading || s.reviewNotesFollowing {
		return
	}
	if s.reviewOnly {
		if f := a.files[s.data.Dir]; f != nil && f.scm != nil && f.scm.reviewRunning {
			return
		}
	}
	r := a.reviewSpace(s.data.Dir)
	if s.reviewNotesBase == model && s.reviewNotesGen == r.gen {
		return
	}
	if len(r.notes) == 0 {
		s.reviewNotesBase, s.reviewNotesGen = model, r.gen
		return
	}
	notes := r.notes
	cloneNotes := func() {
		cloned := make([]*reviewnote.Note, len(notes))
		for i, n := range notes {
			cloned[i] = n.Clone()
		}
		notes = cloned
	}
	gen := r.gen
	s.reviewNotesFollowing = true
	// The worker only looks up paths belonging to these cloned notes. Keep
	// every version of those paths. The loaded model is immutable, so source
	// references retain it without copying whole file descriptions.
	sources := map[string][]reviewSource{}
	for _, n := range notes {
		sources[n.Path] = nil
	}
	for i, file := range model.Files {
		if _, wanted := sources[file.Path]; !wanted {
			continue
		}
		layer, commit := a.reviewLayer(s, file)
		sources[file.Path] = append(sources[file.Path], reviewSource{&model.Files[i], layer, commit})
	}
	dirty := map[string]ui.TextSnapshot{}
	if f := a.files[s.data.Dir]; f != nil {
		for _, d := range f.docs {
			if d.Dirty() {
				if rel, e := filepath.Rel(f.root, d.Path()); e == nil {
					dirty[filepath.ToSlash(rel)] = d.Snapshot()
				}
			}
		}
	}
	follow := func() {
		for _, n := range notes {
			if !n.Staged && n.Commit == "" && !n.OldSide {
				if snap, ok := dirty[n.Path]; ok {
					n.Found(reviewnote.RelocateIn(n.Lines, snap.LineCount(), func(i int) string { return strings.TrimSuffix(snap.Line(i), "\r") }, n.From))
					continue
				}
			}
			if lines, ok := reviewNoteSource(n, sources[n.Path]); ok {
				n.Follow(lines)
			}
		}
	}
	publish := func() {
		s.reviewNotesFollowing = false
		if s.reviewModel != model || r.gen != gen {
			return
		}
		changed := false
		for i, n := range notes {
			old := r.notes[i]
			if old.From != n.From || old.To != n.To || old.Outdated != n.Outdated {
				changed = true
				break
			}
		}
		if changed {
			r.notes = notes
			r.gen++
		}
		s.reviewNotesBase, s.reviewNotesGen = model, r.gen
	}
	// Like pinned Mayoi noteRows, finish small, already loaded comparisons
	// in this layout. Bound aggregate work per note (not per unique file),
	// and keep dirty snapshots and larger inputs on the existing worker.
	if inlineReviewNotes(notes, sources, dirty) {
		// Relocate is the read-only primitive used by pinned Follow/Found.
		// Only changed publications need the original independent note copies.
		changed := false
		for _, n := range notes {
			if lines, ok := reviewNoteSource(n, sources[n.Path]); ok {
				from, found := reviewnote.Relocate(n.Lines, lines, n.From)
				if n.Outdated != !found || (found && (from != n.From || from+len(n.Lines) != n.To)) {
					changed = true
					break
				}
			}
		}
		if changed {
			cloneNotes()
			follow()
		}
		publish()
		return
	}
	cloneNotes()
	go func() {
		follow()
		a.post(publish)
	}()
}

func reviewNoteSource(n *reviewnote.Note, sources []reviewSource) ([]string, bool) {
	for _, source := range sources {
		if source.file.Note == "" && noteInReview(n, source.layer, source.commit) {
			if n.OldSide {
				return source.file.OldLines, true
			}
			return source.file.NewLines, true
		}
	}
	return nil, false
}

func inlineReviewNotes(notes []*reviewnote.Note, sources map[string][]reviewSource, dirty map[string]ui.TextSnapshot) bool {
	if len(notes) > 256 {
		return false
	}
	linesLeft, bytesLeft := 4096, 64<<10
	consume := func(lines []string) bool {
		if len(lines) > linesLeft {
			return false
		}
		linesLeft -= len(lines)
		for _, line := range lines {
			if len(line) > bytesLeft {
				return false
			}
			bytesLeft -= len(line)
		}
		return true
	}
	for _, n := range notes {
		if !n.Staged && n.Commit == "" && !n.OldSide {
			if _, ok := dirty[n.Path]; ok {
				return false
			}
		}
		if lines, ok := reviewNoteSource(n, sources[n.Path]); ok {
			if !consume(n.Lines) || !consume(lines) {
				return false
			}
		}
	}
	return true
}

func reviewAnchorsReady(s *sessionView, r *reviewState) bool {
	return s.reviewNotesBase == s.reviewModel && s.reviewNotesGen == r.gen
}

func (a *application) reviewOrphanNotes(c *ui.Context, s *sessionView, file review.File) {
	r := a.reviewSpace(s.data.Dir)
	if !reviewAnchorsReady(s, r) {
		return
	}
	r.lineNotes(file.Path, false, -1)
	layer, commit := a.reviewLayer(s, file)
	for _, n := range r.indexFiles[file.Path] {
		if n.Outdated && noteInReview(n, layer, commit) {
			a.reviewNoteCard(c, s.data.Dir, r, n)
		}
	}
}

func (a *application) foldedReviewNotes(c *ui.Context, s *sessionView, file review.File, row review.Row) {
	r := a.reviewSpace(s.data.Dir)
	if !reviewAnchorsReady(s, r) {
		return
	}
	r.lineNotes(file.Path, false, -1)
	layer, commit := a.reviewLayer(s, file)
	for _, n := range r.indexFiles[file.Path] {
		start := row.New
		if n.OldSide {
			start = row.Old
		}
		if !n.Outdated && noteInReview(n, layer, commit) && start >= 0 && n.To-1 >= start && n.To-1 < start+row.N {
			a.reviewNoteCard(c, s.data.Dir, r, n)
		}
	}
}
