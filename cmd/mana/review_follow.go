package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"path/filepath"
	"strings"
)

type reviewSource struct {
	file          review.File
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
	notes := make([]*reviewnote.Note, len(r.notes))
	for i, n := range r.notes {
		notes[i] = n.Clone()
	}
	gen := r.gen
	s.reviewNotesFollowing = true
	sources := map[string][]reviewSource{}
	for _, file := range model.Files {
		layer, commit := a.reviewLayer(s, file)
		sources[file.Path] = append(sources[file.Path], reviewSource{file, layer, commit})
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
	go func() {
		for _, n := range notes {
			if !n.Staged && n.Commit == "" && !n.OldSide {
				if snap, ok := dirty[n.Path]; ok {
					n.Found(reviewnote.RelocateIn(n.Lines, snap.LineCount(), func(i int) string { return strings.TrimSuffix(snap.Line(i), "\r") }, n.From))
					continue
				}
			}
			for _, source := range sources[n.Path] {
				if source.file.Note == "" && noteInReview(n, source.layer, source.commit) {
					lines := source.file.NewLines
					if n.OldSide {
						lines = source.file.OldLines
					}
					n.Follow(lines)
					break
				}
			}
		}
		a.post(func() {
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
		})
	}()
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
