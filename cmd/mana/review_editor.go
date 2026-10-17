// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Editor hints/followNote are adapted from Mayoi review.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA uses immutable snapshots and
// generation checks so editor input never waits for relocation.
package main

import (
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/reviewnote"
	"path/filepath"
	"slices"
	"strings"
	"weak"
)

type reviewDocumentFollow struct {
	doc     weak.Pointer[editor.Document]
	version uint64
	gen     int
	running bool
	hints   []editor.ReviewHint
	open    func(string)
	add     func()
}

func (a *application) editorReviewHints(f *fileWorkspace, d *editor.Document) {
	r := a.reviewSpace(f.root)
	if r.documents == nil {
		r.documents = map[string]*reviewDocumentFollow{}
	}
	state := r.documents[d.Path()]
	if state == nil || state.doc.Value() != d {
		state = &reviewDocumentFollow{doc: weak.Make(d), version: ^uint64(0)}
		root := f.root
		state.open = func(id string) {
			for _, n := range a.reviewSpace(root).notes {
				if n.ID == id {
					a.startReviewDraft(root, n)
					break
				}
			}
		}
		state.add = a.addReviewComment
		r.documents[d.Path()] = state
	}
	rel, e := filepath.Rel(f.root, d.Path())
	if e != nil {
		return
	}
	rel = filepath.ToSlash(rel)
	relevant := func(n *reviewnote.Note) bool { return n.Path == rel && n.Commit == "" && !n.Staged && !n.OldSide }
	if !state.running && (state.version != d.Version() || state.gen != r.gen) {
		notes := []*reviewnote.Note{}
		for _, n := range r.notes {
			if relevant(n) {
				notes = append(notes, n.Clone())
			}
		}
		if len(notes) == 0 {
			state.hints = nil
			state.version, state.gen = d.Version(), r.gen
		} else {
			snap, version, gen := d.Snapshot(), d.Version(), r.gen
			state.running = true
			go func() {
				for _, n := range notes {
					n.Found(reviewnote.RelocateIn(n.Lines, snap.LineCount(), func(i int) string { return strings.TrimSuffix(snap.Line(i), "\r") }, n.From))
					n.Version = version
				}
				a.post(func() {
					state.running = false
					if f.closed || !slices.Contains(f.docs, d) || d.Version() != version || r.gen != gen {
						return
					}
					changed := false
					for _, n := range notes {
						for i, old := range r.notes {
							if old.ID == n.ID {
								if old.From != n.From || old.To != n.To || old.Outdated != n.Outdated {
									changed = true
								}
								r.notes[i] = n
								break
							}
						}
					}
					if changed {
						r.gen++
					}
					state.version, state.gen = version, r.gen
					state.hints = nil
					for _, n := range notes {
						if !n.Outdated {
							state.hints = append(state.hints, editor.ReviewHint{ID: n.ID, Text: reviewQuotePreview([]string{n.Text}), From: n.From, To: n.To})
						}
					}
				})
			}()
		}
	}
	hints := state.hints
	if state.version != d.Version() || state.gen != r.gen {
		hints = nil
	}
	d.SetReviewHints(hints, state.open, state.add)
}
