// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func budgetNote(id, layer, line string, staged, old bool) *reviewnote.Note {
	return &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: id, Path: "code.txt", Layer: layer, Staged: staged, OldSide: old, From: 0, To: 1, Lines: []string{line}, Snippet: []string{line}, Text: id}}
}

func budgetReview(t *testing.T, inputs []review.Input, notes []*reviewnote.Note) (*application, *sessionView, *reviewState, <-chan func()) {
	t.Helper()
	root := t.TempDir()
	r := &reviewState{notes: notes, gen: 1}
	posted := make(chan func(), 1)
	a := &application{settings: settings.New(filepath.Join(root, "settings.json"), settings.Default().Prefs), reviews: map[string]*reviewState{root: r}, dispatch: func(fn func()) { posted <- fn }}
	s := &sessionView{data: &workspace.Session{Dir: root}, reviewModel: review.Build(inputs, true, nil)}
	return a, s, r, posted
}

func TestReviewMixedAnchorRefreshKeepsOldCommentSnapshots(t *testing.T) {
	for _, mode := range []string{"unchanged", "moved", "outdated"} {
		t.Run(mode, func(t *testing.T) {
			first := budgetNote("first", workspace.UnstagedView, "anchor", false, false)
			second := budgetNote("second", workspace.UnstagedView, "steady", false, false)
			first.Path, second.Path = "first.txt", "second.txt"
			notes := []*reviewnote.Note{first, second}
			text := "anchor\n"
			if mode == "moved" {
				text = "prefix\nanchor\n"
			} else if mode == "outdated" {
				text = "replacement\n"
			}
			a, s, r, posted := budgetReview(t, []review.Input{
				{Path: first.Path, New: text, NewExists: true, Layer: workspace.UnstagedView},
				{Path: second.Path, New: "steady\n", NewExists: true, Layer: workspace.UnstagedView},
			}, notes)
			a.ensureReviewAnchors(s)
			wantFrom := 0
			if mode == "moved" {
				wantFrom = 1
			}
			if s.reviewNotesFollowing || !reviewAnchorsReady(s, r) || len(posted) != 0 || r.notes[0].From != wantFrom || r.notes[0].Outdated != (mode == "outdated") || r.notes[1].From != 0 || r.notes[1].Outdated {
				t.Fatal("mixed inline relocation changed its completion or anchor results")
			}
			if first.From != 0 || first.Outdated || second.From != 0 || second.Outdated {
				t.Fatal("relocation mutated an original comment snapshot")
			}
			if mode != "unchanged" {
				// A publication must preserve independent slices for every note,
				// including the stable note alongside the one that moved.
				for _, n := range r.notes {
					n.Lines[0], n.Snippet[0] = "new line", "new excerpt"
				}
				if first.Lines[0] != "anchor" || first.Snippet[0] != "anchor" || second.Lines[0] != "steady" || second.Snippet[0] != "steady" {
					t.Fatal("published comments share mutable slices with original snapshots")
				}
			}
		})
	}
}

func TestReviewSmallLoadedNotesPublishInSameLayout(t *testing.T) {
	notes := []*reviewnote.Note{
		budgetNote("working", workspace.UnstagedView, "work", false, false),
		budgetNote("staged", workspace.StagedView, "stage", true, false),
		budgetNote("removed", workspace.StagedView, "old", true, true),
		budgetNote("outdated", workspace.UnstagedView, "missing", false, false),
	}
	a, s, r, posted := budgetReview(t, []review.Input{
		{Path: "code.txt", Old: "prefix\nstage\n", New: "prefix\nwork\n", OldExists: true, NewExists: true, Layer: workspace.UnstagedView},
		{Path: "code.txt", Old: "prefix\nold\n", New: "prefix\nstage\n", OldExists: true, NewExists: true, Layer: workspace.StagedView},
	}, notes)
	a.ensureReviewAnchors(s)
	if s.reviewNotesFollowing || !reviewAnchorsReady(s, r) || len(posted) != 0 {
		t.Fatal("small loaded comparisons require an extra publication/frame")
	}
	for i, n := range r.notes[:3] {
		if n.From != 1 || n.To != 2 || n.Outdated || notes[i].From != 0 {
			t.Fatalf("wrong side/layer or mutated original: %+v", n)
		}
	}
	if !r.notes[3].Outdated || r.notes[3].Snippet[0] != "missing" {
		t.Fatal("outdated excerpt lost")
	}
	r.gen++ // A new card layout must still publish completed anchors in this frame.
	a.ensureReviewAnchors(s)
	if s.reviewNotesFollowing || !reviewAnchorsReady(s, r) || len(posted) != 0 {
		t.Fatal("repeated layout fell back to a pending/empty comment frame")
	}
}

func TestReviewLargeOrDirtyNotesKeepWorkerAndStaleGuards(t *testing.T) {
	for _, mode := range []string{"repeated-path", "utf8-bytes", "many-notes", "dirty-snapshot", "stale-generation", "stale-model"} {
		t.Run(mode, func(t *testing.T) {
			text, count := strings.Repeat("界", 22000)+"\nanchor\n", 1
			want := 1
			if mode == "repeated-path" {
				text, count, want = strings.Repeat("x\n", 2048)+"anchor\n", 2, 2048
			}
			if mode == "many-notes" {
				text, count = "prefix\nanchor\n", 257
			}
			if mode == "dirty-snapshot" {
				text = "disk\n"
			}
			notes := make([]*reviewnote.Note, count)
			for i := range notes {
				notes[i] = budgetNote("feedback", workspace.UnstagedView, "anchor", false, false)
			}
			a, s, r, posted := budgetReview(t, []review.Input{{Path: "code.txt", New: text, NewExists: true, Layer: workspace.UnstagedView}}, notes)
			if mode == "dirty-snapshot" {
				path := filepath.Join(s.data.Dir, "code.txt")
				if err := os.WriteFile(path, []byte("disk\n"), 0600); err != nil {
					t.Fatal(err)
				}
				d, err := editor.Open(s.data.Dir, path, func() {})
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(d.Close)
				d.SetText("prefix\nanchor\n")
				a.files = map[string]*fileWorkspace{s.data.Dir: {root: s.data.Dir, docs: []*editor.Document{d}}}
			}
			a.ensureReviewAnchors(s)
			if !s.reviewNotesFollowing || reviewAnchorsReady(s, r) {
				t.Fatal("unbounded/dirty work ran in the layout")
			}
			var publish func()
			select {
			case publish = <-posted:
			case <-time.After(5 * time.Second):
				t.Fatal("worker did not finish")
			}
			stale := mode == "stale-generation" || mode == "stale-model"
			if mode == "stale-generation" {
				r.gen++
				r.notes[0].Text = "newer edit"
			}
			if mode == "stale-model" {
				s.reviewModel = review.Build([]review.Input{{Path: "other.txt", New: "new model", NewExists: true}}, true, nil)
			}
			publish()
			if s.reviewNotesFollowing {
				t.Fatal("worker completion remained pending")
			}
			if stale {
				if reviewAnchorsReady(s, r) || r.notes[0].From != 0 {
					t.Fatal("stale result published")
				}
				if mode == "stale-generation" && r.notes[0].Text != "newer edit" {
					t.Fatal("newer edit overwritten")
				}
			} else {
				if !reviewAnchorsReady(s, r) {
					t.Fatal("completed worker not published")
				}
				for _, n := range r.notes {
					if n.From != want || n.Outdated {
						t.Fatalf("wrong relocation: %+v", n)
					}
				}
			}
		})
	}
}
