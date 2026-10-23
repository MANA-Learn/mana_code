package main

import (
	"mana/internal/mayoi/review"
	"testing"
	"time"
)

func TestLazyReviewRefreshKeepsCursorOnSameFile(t *testing.T) {
	for _, split := range []bool{false, true} {
		t.Run(map[bool]string{false: "inline", true: "split"}[split], func(t *testing.T) {
			q := make(chan func(), 1)
			a := &application{dispatch: func(fn func()) { q <- fn }}
			s := &sessionView{reviewCacheEnabled: true, reviewLayoutKnown: true, reviewRenderedSplit: split,
				reviewInputs: []review.Input{
					{Path: "first.txt", Note: "Waiting for viewport"},
					{Path: "target.txt", Old: "before\n", New: "after\n", OldExists: true, NewExists: true},
				}}
			build := func() {
				t.Helper()
				a.buildReview(s)
				select {
				case fn := <-q:
					fn()
				case <-time.After(5 * time.Second):
					t.Fatal("model worker timed out")
				}
			}
			build()
			for i, row := range s.reviewRows() {
				if row.Kind == "file" && s.reviewModel.Files[row.File].Path == "target.txt" {
					s.reviewCursor = i
					break
				}
			}
			old := s.reviewCursor
			s.reviewInputs[0] = review.Input{Path: "first.txt", Old: "a\nb\nc\n", New: "A\nB\nC\n", OldExists: true, NewExists: true}
			build()
			row := s.reviewRows()[s.reviewCursor]
			if s.reviewCursor <= old || row.Kind != "file" || s.reviewModel.Files[row.File].Path != "target.txt" {
				t.Fatal("lazy rows moved cursor onto another file", old, s.reviewCursor, row)
			}
		})
	}
}
