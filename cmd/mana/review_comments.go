// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Review drafts, editor excerpts, persistence and copy/paste flow adapted from
// Mayoi cmd/mayoi/review.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// MANA binds every action to its workspace and keeps disk/SSH IO off the UI.
package main

import (
	"errors"
	"fmt"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

type reviewState struct {
	notes             []*reviewnote.Note
	draft             *reviewnote.Note
	text              string
	gen               int
	revision          int // User edits only; background relocation changes gen.
	cleared           []*reviewnote.Note
	indexGen          int
	index             map[reviewAnchor][]*reviewnote.Note
	indexFiles        map[string][]*reviewnote.Note
	focusID, cursorID string
	documents         map[string]*reviewDocumentFollow
}

type reviewAnchor struct {
	path string
	old  bool
	line int
}

func (a *application) commentReviewView() *sessionView {
	if a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.showSearch {
		return nil
	}
	if a.scmVisible || a.activeDiffTab() != nil {
		return a.activeReview()
	}
	if !a.showFiles {
		return a.selected
	}
	return nil
}

func (r *reviewState) lineNotes(path string, old bool, line int) []*reviewnote.Note {
	if r.index == nil || r.indexGen != r.gen {
		r.index = map[reviewAnchor][]*reviewnote.Note{}
		r.indexFiles = map[string][]*reviewnote.Note{}
		for _, n := range r.notes {
			k := reviewAnchor{n.Path, n.OldSide, n.To - 1}
			r.index[k] = append(r.index[k], n)
			r.indexFiles[n.Path] = append(r.indexFiles[n.Path], n)
		}
		r.indexGen = r.gen
	}
	return r.index[reviewAnchor{path, old, line}]
}

func (a *application) reviewSpace(root string) *reviewState {
	a.ensureSettings()
	if a.reviews == nil {
		a.reviews = map[string]*reviewState{}
	}
	if r := a.reviews[root]; r != nil {
		return r
	}
	r := &reviewState{}
	if s := a.settings.Sessions[root]; s != nil {
		r.notes = reviewnote.Restore(s.Review)
	}
	seen := map[string]bool{}
	for _, n := range r.notes {
		if n.ID == "" || seen[n.ID] {
			n.ID = workspace.ID()
		}
		seen[n.ID] = true
	}
	a.reviews[root] = r
	return r
}

func (a *application) keepReview(root string, next []*reviewnote.Note) error {
	a.ensureSettings()
	old := a.settings.Sessions
	copyMap := maps.Clone(old)
	if copyMap == nil {
		copyMap = map[string]*settings.Session{}
	}
	s := settings.Session{}
	if previous := old[root]; previous != nil {
		s = *previous
	}
	s.Review = nil
	for _, n := range next {
		k := n.ReviewNote
		k.Lines, k.Snippet = slices.Clone(k.Lines), slices.Clone(k.Snippet)
		s.Review = append(s.Review, k)
	}
	copyMap[root] = &s
	a.settings.Sessions = copyMap
	if e := a.settings.PersistState(); e != nil {
		a.settings.Sessions = old
		return e
	}
	r := a.reviewSpace(root)
	r.notes = next
	r.gen++
	r.revision++
	return nil
}

func (a *application) openReviewComments() {
	if root := a.fileRoot(); root != "" {
		a.reviewSpace(root)
		a.reviewRoot = root
	}
}

func (a *application) closeReviewComments() {
	a.cancelCommandMacro()
	root := a.reviewRoot
	a.reviewRoot = ""
	if f, d := a.activeDocument(); d != nil && f != nil && f.root == root && a.commentReviewView() == nil && !a.tabTerminal {
		d.Focus()
	}
}

func (a *application) clearReviewComments(root string) {
	if a.busy {
		return
	}
	r := a.reviewSpace(root)
	gone := slices.Clone(r.notes)
	if e := a.keepReview(root, nil); e != nil {
		a.reportError("Clear review: " + e.Error())
		return
	}
	r.cleared = gone
}
func (a *application) startReviewDraft(root string, n *reviewnote.Note) {
	r := a.reviewSpace(root)
	for _, old := range r.notes {
		if old.Same(n) {
			n = old
			break
		}
	}
	if n.ID == "" {
		n.ID = workspace.ID()
	}
	r.draft, r.text = n.Clone(), n.Text
	a.reviewRoot = root
}
func (a *application) saveReviewDraft(root string) {
	r := a.reviewSpace(root)
	if r.draft == nil || strings.TrimSpace(r.text) == "" || a.busy {
		return
	}
	if len(r.text) > 1<<20 {
		a.status = "Review comment exceeds 1 MiB"
		return
	}
	n := r.draft.Clone()
	n.Text = strings.TrimSpace(r.text)
	next := slices.Clone(r.notes)
	found := false
	for i, old := range next {
		if old.ID == n.ID {
			next[i] = n
			found = true
			break
		}
	}
	if !found {
		next = append(next, n)
	}
	if e := a.keepReview(root, next); e != nil {
		a.reportError("Save review: " + e.Error())
		return
	}
	r.draft, r.text = nil, ""
	a.status = "Review comment saved"
}

func (a *application) addReviewComment() {
	if a.busy {
		return
	}
	if s := a.commentReviewView(); s != nil && s.reviewModel != nil {
		if a.commentSelectedReview(s) {
			return
		}
		rows := s.reviewModel.Split
		if s.reviewLayoutKnown && !s.reviewRenderedSplit {
			rows = s.reviewModel.Unified
		}
		i := s.reviewCursor
		if i < 0 || i >= len(rows) || rows[i].Kind != "line" {
			i = slices.IndexFunc(rows, func(r review.Row) bool { return r.Kind == "line" && r.Changed })
		}
		if i >= 0 {
			r := rows[i]
			a.commentReviewLine(s, s.reviewModel.Files[r.File], r, r.New < 0)
			return
		}
	}
	f, d := a.activeDocument()
	if d == nil || f == nil {
		return
	}
	snap := d.Snapshot()
	lo, hi := d.Selection()
	lo, hi = min(lo, snap.Len()), min(hi, snap.Len())
	from, to := snap.LineAt(lo), snap.LineAt(hi)
	if to > from {
		if start, _ := snap.LineRange(to); start == hi {
			to--
		}
	}
	if to-from+1 > 20000 {
		a.status = "Review selection exceeds 20,000 lines"
		return
	}
	rel, e := filepath.Rel(f.root, d.Path())
	if e != nil || !sourcecontrol.SameScope(f.root, d.Path()) {
		return
	}
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{Path: filepath.ToSlash(rel), Layer: "Working", From: from, To: to + 1}, Version: d.Version()}
	for i := from; i <= to; i++ {
		start, end := snap.LineRange(i)
		n.Lines = append(n.Lines, strings.TrimRight(snap.Slice(start, end), "\r\n"))
	}
	total := 0
	for _, line := range n.Lines {
		total += len(line)
	}
	if total > 1<<20 {
		a.status = "Review excerpt exceeds 1 MiB"
		return
	}
	n.Snippet = slices.Clone(n.Lines)
	a.startReviewDraft(f.root, n)
}

func (a *application) commentReviewLine(s *sessionView, file review.File, row review.Row, old bool) {
	if old && !row.Changed && row.New >= 0 {
		old = false
	}
	line, lines, prefix := row.New, file.NewLines, " "
	if old {
		line, lines = row.Old, file.OldLines
	}
	if line < 0 || line >= len(lines) {
		return
	}
	if row.Changed {
		if old {
			prefix = "-"
		} else {
			prefix = "+"
		}
	}
	layer := file.Layer
	if layer == "" {
		layer = s.reviewMode
	}
	if layer == "" {
		layer = workspace.SessionView
	}
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{Path: file.Path, Layer: layer, Staged: layer == workspace.StagedView, OldSide: old, From: line, To: line + 1, Diff: true, Lines: []string{lines[line]}, Snippet: []string{prefix + lines[line]}}}
	if s.reviewOnly {
		if g := reviewSCMState(a.files[s.data.Dir], s); g != nil {
			if g.choice.commit != nil {
				n.Commit, n.Layer, n.Staged = g.choice.commit.Hash, "Commit", false
			} else if g.choice.entry != nil {
				n.Staged = g.choice.group == groupStaged
				if n.Staged {
					n.Layer = workspace.StagedView
				} else {
					n.Layer = workspace.UnstagedView
				}
			}
		}
	}
	a.startReviewDraft(s.data.Dir, n)
}

func reviewNotePath(root string, n *reviewnote.Note) (string, error) {
	if filepath.IsAbs(n.Path) || remote.Is(n.Path) {
		if !sourcecontrol.SameScope(root, n.Path) {
			return "", errors.New("review path is outside workspace")
		}
		return n.Path, nil
	}
	return workspace.ResolvePath(root, n.Path)
}

func (a *application) reviewMessage(root string, send bool) {
	r := a.reviewSpace(root)
	if a.busy || len(r.notes) == 0 {
		return
	}
	notes := make([]*reviewnote.Note, len(r.notes))
	for i, n := range r.notes {
		notes[i] = n.Clone()
	}
	revision := r.revision
	snaps := map[string]ui.TextSnapshot{}
	for _, f := range a.files {
		for _, d := range f.docs {
			if sourcecontrol.SameScope(root, d.Path()) {
				snaps[d.Path()] = d.Snapshot()
			}
		}
	}
	var target *sessionView
	var term *terminal.Terminal
	var generation int
	if s := a.currentTerminal(); send && s != nil && s.data.Dir == root && s.running {
		target, term, generation = s, s.term, s.generation
	}
	a.job("Preparing review comments…", func() (func(), error) {
		for _, n := range notes {
			if n.Commit != "" || n.Staged {
				continue
			}
			path, e := reviewNotePath(root, n)
			if e != nil {
				n.Outdated = true
				continue
			}
			if snap, ok := snaps[path]; ok {
				n.Found(reviewnote.RelocateIn(n.Lines, snap.LineCount(), func(i int) string { return strings.TrimSuffix(snap.Line(i), "\r") }, n.From))
				continue
			}
			data, e := vfs.ReadFileLimit(path, 64<<20)
			if e != nil {
				n.Outdated = true
				continue
			}
			n.Follow(strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"))
		}
		text := reviewnote.Format(notes, filepath.ToSlash)
		return func() {
			if r.revision != revision {
				a.status = "Comments changed while preparing; try again."
				return
			}
			r.notes = notes
			r.gen++
			if !send || term == nil || !a.knownTerminal(target) || target.term != term || target.generation != generation || !target.running {
				a.services.WriteClipboard(text)
				a.status = fmt.Sprintf("Copied %d review comments", len(notes))
				if send {
					a.status += "; no matching live terminal, comments kept"
				}
				return
			}
			if !term.PasteDraft(text) {
				a.services.WriteClipboard(text)
				a.status = "Terminal did not accept a bracketed draft; copied review, comments kept"
				return
			}
			if e := a.keepReview(root, nil); e != nil {
				a.reportError("Pasted review; comments kept because saving failed: " + e.Error())
				return
			}
			a.selected = target
			if target.standalone {
				a.selected = target.owner
			}
			a.project = target.data.Project
			a.tabTerminal = true
			a.showFiles = false
			a.scmVisible = false
			if f := a.files[target.data.Dir]; f != nil {
				a.terminalToPanel(f, target)
				a.tabTerminal = true
			}
			a.reviewRoot = ""
			a.status = "Pasted review into its session terminal without pressing Enter"
		}, nil
	})
}
