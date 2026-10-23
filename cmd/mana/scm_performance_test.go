// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/scm_bench_test.go benchScm and all five SCM/review benchmarks, and
// app_test.go workspaceFixture, git_test.go gitRepo.
// MANA uses its native frame, asynchronous load acknowledgement and cleanup.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

// Match the pinned two-commit, 2,000-file workload. One file's new value
// remains 1, as in upstream: 1,999 files actually differ from HEAD.
func benchmarkSCM(b *testing.B) (*application, *fileWorkspace, *ui.Tester, func(func() bool)) {
	b.Helper()
	root := pinnedRailWorkspace(b)
	git := func(args ...string) {
		b.Helper()
		if out, err := workspace.Git(root, args...); err != nil {
			b.Fatalf("fixture git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "t@t")
	git("config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("node_modules/\n"), 0644); err != nil {
		b.Fatal(err)
	}
	git("add", ".")
	git("commit", "-qm", "first")
	if err := os.MkdirAll(filepath.Join(root, "many"), 0755); err != nil {
		b.Fatal(err)
	}
	for i := range 2000 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("many/f%04d.go", i)), []byte("package many\n\nfunc f() {\n\tprintln(1)\n}\n"), 0644); err != nil {
			b.Fatal(err)
		}
	}
	git("add", ".")
	git("commit", "-qm", "many")
	for i := range 2000 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("many/f%04d.go", i)), []byte(fmt.Sprintf("package many\n\nfunc f() {\n\tprintln(%d)\n}\n", i)), 0644); err != nil {
			b.Fatal(err)
		}
	}
	_, _, owners, tt, pump := railFixtureShape(b, 1, func(int) string { return root }, 1200, 760)
	a := owners[0]
	a.settings.AutoSave = true
	tt.SetDark(true)
	f := a.fileSpace()
	a.openSCM()
	pump(func() bool { return !f.sourceControl().running && f.sourceControl().status != nil })
	a.openAllSCMChanges()
	pump(func() bool {
		tab := a.activeDiffTab()
		return tab != nil && tab.state.live != nil && !tab.state.reviewRunning && tab.state.review != nil && !tab.state.review.reviewLoading && tab.state.review.reviewModel != nil && len(tab.state.review.reviewModel.Files) == 1999 && tab.state.live.running == 0
	})
	benchmarkSettle(tt)
	return a, f, tt, pump
}

func BenchmarkScmIdleFrame(b *testing.B) {
	_, _, tt, _ := benchmarkSCM(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkStep(tt)
	}
}

func BenchmarkScmScrollFrame(b *testing.B) {
	_, _, tt, _ := benchmarkSCM(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(60)
		if i/200%2 == 1 {
			dy = -60
		}
		tt.Scroll(700, 400, 0, dy)
		benchmarkStep(tt)
	}
}

// As in upstream, exclude Git IO: consume a fresh copy of the same status,
// run the production worker projection, publish it and construct the frame.
func BenchmarkScmStatusFrame(b *testing.B) {
	_, f, tt, _ := benchmarkSCM(b)
	g := f.sourceControl()
	status := *g.status
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		copy := status
		previous := g.status
		rows, same := projectSCMStatus(f.root, previous, &copy, g.history, g.limit, g.rows, false)
		nextStatus := &copy
		if g.status != previous {
			nextStatus = retainSCMStatus(g.status, &copy)
		} else if same {
			nextStatus = previous
		}
		g.status, g.rows = nextStatus, rows
		g.statusRead++
		benchmarkStep(tt)
	}
}

func benchmarkSCMNotes(b *testing.B) (*application, *reviewState, *sessionView, *ui.Tester, func(func() bool)) {
	b.Helper()
	a, f, tt, pump := benchmarkSCM(b)
	r := a.reviewSpace(f.root)
	for i := range 200 {
		line := fmt.Sprintf("\tprintln(%d)", i*10)
		r.notes = append(r.notes, &reviewnote.Note{ReviewNote: settings.ReviewNote{
			ID: fmt.Sprintf("scm-bench-%04d", i), Path: fmt.Sprintf("many/f%04d.go", i*10),
			Layer: workspace.UnstagedView, From: 3, To: 4, Diff: true, Snippet: []string{"+" + line}, Lines: []string{line}, Text: fmt.Sprintf("Comment %d, which says a little more than a word", i),
		}, Version: ^uint64(0)})
	}
	r.gen++
	s := a.activeDiffTab().state.review
	pump(func() bool { return !s.reviewNotesFollowing && reviewAnchorsReady(s, r) })
	benchmarkSettle(tt)
	if len(r.notes) != 200 || !tt.HasText("Comment 0, which says a little more than a word") {
		b.Fatal("comment fixture did not render the pinned first comment")
	}
	return a, r, s, tt, pump
}

func BenchmarkReviewScrollFrame(b *testing.B) {
	_, _, _, tt, _ := benchmarkSCMNotes(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(60)
		if i/200%2 == 1 {
			dy = -60
		}
		tt.Scroll(700, 400, 0, dy)
		benchmarkStep(tt)
	}
}

func BenchmarkReviewLayout(b *testing.B) {
	_, r, s, tt, pump := benchmarkSCMNotes(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		r.gen++
		benchmarkStep(tt)
		// Await pending work, without constructing an extra frame after a
		// synchronous layout has already published all anchors and cards.
		if s.reviewNotesFollowing || !reviewAnchorsReady(s, r) {
			pump(func() bool { return !s.reviewNotesFollowing && reviewAnchorsReady(s, r) })
		}
	}
	b.StopTimer()
	if !reviewAnchorsReady(s, r) || !tt.HasText("Comment 0, which says a little more than a word") {
		b.Fatal("comment layout was not published")
	}
}
