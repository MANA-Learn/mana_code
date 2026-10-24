// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Inline note cards/navigation adapted from Mayoi cmd/mayoi/review.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA keeps base diff row indices.
package main

import (
	"encoding/hex"
	"errors"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/workspace"
	"slices"
	"strings"
)

func (a *application) reviewLayer(s *sessionView, file review.File) (layer, commit string) {
	layer = file.Layer
	if layer == "" {
		layer = s.reviewMode
	}
	if layer == "" {
		layer = workspace.SessionView
	}
	if s.reviewOnly {
		if g := reviewSCMState(a.files[s.data.Dir], s); g != nil {
			if g.choice.commit != nil {
				return "Commit", g.choice.commit.Hash
			}
			if g.choice.entry != nil {
				if g.choice.group == groupStaged {
					layer = workspace.StagedView
				} else {
					layer = workspace.UnstagedView
				}
			}
		}
	}
	return layer, ""
}
func noteInReview(n *reviewnote.Note, layer, commit string) bool {
	if n.Commit != commit {
		return false
	}
	if commit != "" {
		return true
	}
	if n.Layer == "Working" {
		return !n.OldSide && (layer == workspace.SessionView || layer == workspace.UnstagedView)
	}
	if n.Layer != "" {
		return n.Layer == layer
	}
	return n.Staged == (layer == workspace.StagedView)
}

func (a *application) inlineReviewNotes(c *ui.Context, s *sessionView, file review.File, row review.Row) {
	r := a.reviewSpace(s.data.Dir)
	if len(r.notes) == 0 || !reviewAnchorsReady(s, r) {
		return
	}
	layer, commit := a.reviewLayer(s, file)
	show := func(old bool, line int) {
		if line < 0 {
			return
		}
		for _, n := range r.lineNotes(file.Path, old, line) {
			lines := file.NewLines
			if old {
				lines = file.OldLines
			}
			if !n.Outdated && noteInReview(n, layer, commit) && line < len(lines) && len(n.Lines) > 0 && lines[line] == n.Lines[len(n.Lines)-1] {
				a.reviewNoteCard(c, s.data.Dir, r, n)
			}
		}
	}
	show(true, row.Old)
	show(false, row.New)
}

func (a *application) reviewNoteCard(c *ui.Context, root string, r *reviewState, n *reviewnote.Note) {
	card := ui.Column(c.Key("inline-note:"+n.ID)).Padding(8).Gap(5).Margin(4, 8).Background(panel).Border(1, a.pal.Border).Radius(6).Label(a.tr("Review comment ") + n.ID)
	if r.focusID == n.ID {
		card.BorderColor(accent)
		card.ScrollIntoView()
		r.focusID = ""
	}
	card.Children(func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			label := n.Where()
			if n.Outdated {
				label += " · outdated"
			}
			ui.Text(c, label).FontSize(11).TextColor(muted).Grow(1)
			ui.Button(c, a.tr("Edit inline comment")).Disabled(a.busy).OnClick(func() { a.startReviewDraft(root, n) })
			ui.Button(c, a.tr("Open comment list")).OnClick(func() { a.reviewRoot = root })
		})
		if n.Outdated {
			ui.Text(c, reviewQuotePreview(n.Snippet)).Font(reviewFont()).FontSize(11).TextColor(muted).Selectable()
		}
		ui.Text(c, n.Text).FontSize(13).Selectable()
	})
}

func reviewQuotePreview(lines []string) string {
	out := make([]string, 0, min(len(lines), 6)+1)
	for _, line := range lines[:min(len(lines), 6)] {
		count := 0
		for at := range line {
			if count == 300 {
				line = line[:at] + "…"
				break
			}
			count++
		}
		out = append(out, line)
	}
	if len(lines) > 6 {
		out = append(out, "…")
	}
	return strings.Join(out, "\n")
}

func (a *application) stepReviewComment(step int) {
	root := a.fileRoot()
	if a.reviewRoot != "" {
		root = a.reviewRoot
	}
	if root == "" {
		return
	}
	r := a.reviewSpace(root)
	if len(r.notes) == 0 {
		a.status = "No review comments"
		return
	}
	notes := slices.Clone(r.notes)
	slices.SortStableFunc(notes, reviewnote.ByPlace)
	at := &reviewnote.Note{}
	at.From = -1
	if a.commentReviewView() != nil && r.cursorID != "" {
		for _, n := range notes {
			if n.ID == r.cursorID {
				at = n
				break
			}
		}
	} else if f, d := a.activeDocument(); f != nil && d != nil && f.root == root {
		at.Path = f.tree.Rel(d.Path())
		start, _ := d.Selection()
		at.From = d.Snapshot().LineAt(start)
	}
	i := reviewnote.StepIn(notes, at, step, reviewnote.ByPlace)
	if i < 0 {
		return
	}
	r.cursorID, r.focusID = notes[i].ID, notes[i].ID
	a.goToReviewNote(root, notes[i])
}

func (a *application) goToReviewNote(root string, n *reviewnote.Note) {
	if a.busy {
		return
	}
	if a.fileRoot() != root {
		a.reviewRoot = root
		a.status = "Review belongs to " + root
		return
	}
	if n.Commit == "" && !n.Staged && !n.OldSide {
		path, e := reviewNotePath(root, n)
		if e != nil {
			a.reportError("Review location: " + e.Error())
			return
		}
		a.reviewRoot = ""
		a.scmVisible = false
		a.showFiles = true
		a.tabTerminal = false
		f := a.fileSpace()
		a.openAt(f, path, func(d *editor.Document) {
			for _, current := range a.reviewSpace(root).notes {
				if current.ID == n.ID {
					n = current
					break
				}
			}
			snap := d.Snapshot()
			n.Found(reviewnote.RelocateIn(n.Lines, snap.LineCount(), func(i int) string { return strings.TrimSuffix(snap.Line(i), "\r") }, n.From))
			a.reviewSpace(root).gen++
			d.GoTo(n.From+1, 1)
			d.Focus()
		})
		return
	}
	if a.selected != nil && a.selected.data.Dir == root && n.Commit == "" {
		s := a.selected
		mode := n.Layer
		if n.Staged {
			mode = workspace.StagedView
		}
		if mode == "" || mode == "Working" {
			mode = workspace.UnstagedView
		}
		a.reviewRoot = ""
		a.scmVisible = false
		a.showFiles = false
		a.tabTerminal = false
		a.setReviewMode(s, mode)
		if !s.usesReviewModel() {
			s.reviewAuto = true
		}
		s.reviewRevealID = n.ID
		return
	}
	f := a.fileSpace()
	g := f.sourceControl()
	ctx := g.ctx
	a.job("Opening review reference…", func() (func(), error) {
		r, e := git.OpenContext(ctx, root)
		var status *git.Status
		var choice scmChoice
		if e == nil {
			status, e = r.StatusWithin(root)
		}
		if e == nil && n.Commit != "" {
			if _, err := hex.DecodeString(n.Commit); err != nil || (len(n.Commit) != 40 && len(n.Commit) != 64) {
				e = errors.New("invalid stored commit hash")
			} else {
				var cm git.Commit
				cm, e = r.CommitInfo(n.Commit)
				if e == nil {
					choice = scmChoice{commit: &cm, key: "commit:" + cm.Hash}
				}
			}
		} else if e == nil {
			var path string
			path, e = reviewNotePath(root, n)
			if e == nil {
				for _, entry := range status.Entries {
					if entry.Path == path {
						copy := entry
						group := groupChanges
						if n.Staged {
							group = groupStaged
						}
						if copy.Conflicted() {
							group = groupMerge
						} else if copy.Untracked() {
							group = groupUntracked
						}
						choice = scmChoice{entry: &copy, group: group, key: scmEntryKey(group, path)}
						break
					}
				}
				if choice.entry == nil {
					e = errors.New("file has no current diff; the original comment remains in the list")
				}
			}
		}
		return func() {
			if f.closed {
				return
			}
			if e != nil {
				a.reviewRoot = root
				a.reportError("Review reference: " + e.Error())
				return
			}
			if a.fileRoot() != root {
				a.reviewRoot = root
				return
			}
			g.repo, g.status = r, status
			a.openSCM()
			a.reviewRoot = ""
			a.requestSCMReview(f, choice)
			g.review.reviewRevealID = n.ID
		}, nil
	})
}

func (a *application) revealReviewComment(s *sessionView, rows []review.Row) {
	if s.reviewRevealID == "" || s.reviewLoading {
		return
	}
	if s.reviewOnly {
		if g := reviewSCMState(a.files[s.data.Dir], s); g != nil && g.reviewRunning {
			return
		}
	}
	r := a.reviewSpace(s.data.Dir)
	if !reviewAnchorsReady(s, r) {
		return
	}
	i := slices.IndexFunc(r.notes, func(n *reviewnote.Note) bool { return n.ID == s.reviewRevealID })
	if i < 0 {
		s.reviewRevealID = ""
		return
	}
	n := r.notes[i]
	for at, row := range rows {
		file := s.reviewModel.Files[row.File]
		layer, commit := a.reviewLayer(s, file)
		if file.Path != n.Path || !noteInReview(n, layer, commit) || row.Kind != "line" {
			continue
		}
		line := row.New
		if n.OldSide {
			line = row.Old
		}
		if line == n.To-1 {
			s.reviewCursor = at
			s.reviewList.ScrollTo(at, ui.Center)
			r.focusID = n.ID
			s.reviewRevealID = ""
			return
		}
	}
	expanded := false
	if s.reviewOpen == nil {
		s.reviewOpen = map[string]bool{}
	}
	for _, row := range rows {
		file := s.reviewModel.Files[row.File]
		if row.Kind == "gap" && file.Path == n.Path {
			start := row.New
			if n.OldSide {
				start = row.Old
			}
			if start < 0 || n.To-1 < start || n.To-1 >= start+row.N {
				continue
			}
			key := review.FoldKey(file.Input, row.Gap)
			if !s.reviewOpen[key] {
				s.reviewOpen[key] = true
				expanded = true
			}
		}
	}
	if expanded {
		a.buildReview(s)
		return
	}
	s.reviewRevealID = ""
	a.reviewRoot = s.data.Dir
	a.status = "Review lines are outside the current diff; original comment kept"
}
