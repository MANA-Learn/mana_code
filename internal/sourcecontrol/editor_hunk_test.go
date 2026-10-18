// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi editor hunk staging tests adapted to MANA recovery and worktree guards.
package sourcecontrol

import (
	"mana/internal/mayoi/linediff"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorHunkStagesUnsavedSelectionKeepsOtherIndexAndUndo(t *testing.T) {
	m, r := fixture(t, true)
	base := "one\ntwo\nthree\nfour\nfive\nsix\n"
	write(t, r.Root, "a.txt", []byte(base))
	run(t, r.Root, "commit", "-am", "lines")
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	peer, err := store.Create(r.Root, "untouched peer")
	if err != nil {
		t.Fatal(err)
	}
	write(t, peer.Dir, "a.txt", []byte("peer's unsaved disk work\n"))
	write(t, r.Root, "a.txt", []byte("one\ntwo\nthree\nfour\nSTAGED\nsix\n"))
	run(t, r.Root, "add", "a.txt")
	before, err := readIndex(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, r.Root, "a.txt", []byte("saved disk stays different\n"))
	work := "one\nBUFFER FIRST\nthree\nfour\nBUFFER OTHER\nsix\n"
	a, b := strings.Split(base, "\n"), strings.Split(work, "\n")
	hs := linediff.Hunks(a, b)
	p, err := m.PreviewEditorHunk(r, r.Root, r.Abs("a.txt"), work, false, a, hs[0])
	if err != nil {
		t.Fatal(err)
	}
	checkpoint, err := m.Apply(r, p)
	if err != nil || checkpoint == "" {
		t.Fatal(checkpoint, err)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "one\nBUFFER FIRST\nthree\nfour\nSTAGED\nsix\n" {
		t.Fatal("wrong staged regions", got)
	}
	if got, _ := os.ReadFile(r.Abs("a.txt")); string(got) != "saved disk stays different\n" {
		t.Fatal("stage wrote working file")
	}
	if _, err = m.Undo(r); err != nil {
		t.Fatal(err)
	}
	after, err := readIndex(filepath.Join(r.Dir, "index"))
	if err != nil || imageHash(before) != imageHash(after) {
		t.Fatal("raw index undo", err)
	}
	if data, _ := os.ReadFile(filepath.Join(peer.Dir, "a.txt")); string(data) != "peer's unsaved disk work\n" {
		t.Fatal("other session changed")
	}
}

func TestEditorHunkStalePlanAndGitStateRefuse(t *testing.T) {
	for _, change := range []string{"disk", "index", "head", "operation", "lock"} {
		t.Run(change, func(t *testing.T) {
			m, r := fixture(t, true)
			base := []string{"base", ""}
			work := "buffer\n"
			h := linediff.Hunks(base, strings.Split(work, "\n"))[0]
			p, err := m.PreviewEditorHunk(r, r.Root, r.Abs("a.txt"), work, false, base, h)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "disk":
				write(t, r.Root, "a.txt", []byte("late disk"))
			case "index":
				write(t, r.Root, "b.txt", []byte("b"))
				run(t, r.Root, "add", "b.txt")
			case "head":
				run(t, r.Root, "commit", "--allow-empty", "-m", "advanced")
			case "operation":
				write(t, r.Dir, "MERGE_HEAD", []byte(run(t, r.Root, "rev-parse", "HEAD")))
			case "lock":
				write(t, r.Dir, "index.lock", []byte("foreign"))
			}
			if _, err = m.Apply(r, p); err == nil {
				t.Fatal("stale plan applied")
			}
			if got := run(t, r.Root, "show", ":a.txt"); got != "base\n" {
				t.Fatal("refused operation changed index", got)
			}
		})
	}
}

func TestEditorHunkCRLFAndLiteralPath(t *testing.T) {
	for _, autocrlf := range []string{"false", "true"} {
		t.Run(autocrlf, func(t *testing.T) {
			m, r := fixture(t, true)
			run(t, r.Root, "config", "core.autocrlf", autocrlf)
			path := r.Abs("a[1].txt")
			base := "a\r\nb\r\nc\r\n"
			write(t, r.Root, "a[1].txt", []byte(base))
			write(t, r.Root, "a1.txt", []byte("unrelated"))
			run(t, r.Root, "add", ".")
			run(t, r.Root, "commit", "-m", "CRLF and literal paths")
			a := strings.Split("a\nb\nc\n", "\n")
			work := "a\nB\nc\n"
			h := linediff.Hunks(a, strings.Split(work, "\n"))[0]
			p, err := m.PreviewEditorHunk(r, r.Root, path, work, true, a, h)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = m.Apply(r, p); err != nil {
				t.Fatal(err)
			}
			want := work
			if autocrlf == "false" {
				want = strings.ReplaceAll(work, "\n", "\r\n")
			}
			if got := run(t, r.Root, "show", ":a[1].txt"); got != want {
				t.Fatal("CRLF stage", got)
			}
			if got := run(t, r.Root, "show", ":a1.txt"); got != "unrelated" {
				t.Fatal("pathspec expanded", got)
			}
			if _, err := workspace.Git(r.Root, "--literal-pathspecs", "diff", "--exit-code", "--", "a[1].txt"); err == nil {
				t.Fatal("buffer was written to disk")
			}
		})
	}
}

func TestEditorHunkKeepsAdjacentStagedOnlyLine(t *testing.T) {
	m, r := fixture(t, true)
	base := "a\nb\nc\nd\n"
	index := "a\nSTAGED\nc\nd\n"
	work := "a\nb\nC\nd\n"
	write(t, r.Root, "a.txt", []byte(base))
	run(t, r.Root, "commit", "-am", "base lines")
	write(t, r.Root, "a.txt", []byte(index))
	run(t, r.Root, "add", "a.txt")
	a := strings.Split(base, "\n")
	h := linediff.Hunks(a, strings.Split(work, "\n"))[0]
	p, err := m.PreviewEditorHunk(r, r.Root, r.Abs("a.txt"), work, false, a, h)
	if err != nil {
		t.Fatal(err)
	}
	if p.EditorStageExpanded() {
		t.Fatal("independent adjacent edit unnecessarily combined")
	}
	if _, err = m.Apply(r, p); err != nil {
		t.Fatal(err)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "a\nSTAGED\nC\nd\n" {
		t.Fatal("adjacent staged-only line overwritten", got)
	}
}

func TestEditorCombinedHunkRequiresConfirmationAndRestoresIndex(t *testing.T) {
	m, r := fixture(t, true)
	base := "a\nb\nc\n"
	index := "a\ninserted\nb\nc\n"
	work := "a\nB\nc\n"
	write(t, r.Root, "a.txt", []byte(base))
	run(t, r.Root, "commit", "-am", "base lines")
	write(t, r.Root, "a.txt", []byte(index))
	run(t, r.Root, "add", "a.txt")
	write(t, r.Root, "a.txt", []byte(base))
	a := strings.Split(base, "\n")
	h := linediff.Hunks(a, strings.Split(work, "\n"))[0]
	p, err := m.PreviewEditorHunk(r, r.Root, r.Abs("a.txt"), work, false, a, h)
	if err != nil {
		t.Fatal(err)
	}
	before, after := p.EditorStageContents()
	if !p.EditorStageExpanded() || before != index || after != work {
		t.Fatal("missing concrete proposal", before, after)
	}
	if _, err = m.Apply(r, p); err == nil {
		t.Fatal("combined stage bypassed confirmation")
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != index {
		t.Fatal("unconfirmed write", got)
	}
	if _, err = m.Apply(r, p.ConfirmEditorStage()); err != nil {
		t.Fatal(err)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != work {
		t.Fatal("confirmed proposal differs", got)
	}
	if _, err = m.Undo(r); err != nil {
		t.Fatal(err)
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != index {
		t.Fatal("combined undo failed", got)
	}
	if got, _ := os.ReadFile(r.Abs("a.txt")); string(got) != base {
		t.Fatal("combined stage changed working file")
	}
}

func TestEditorHunkCheckpointFailureKeepsIndex(t *testing.T) {
	m, r := fixture(t, true)
	base := []string{"base", ""}
	work := "buffer\n"
	h := linediff.Hunks(base, strings.Split(work, "\n"))[0]
	p, err := m.PreviewEditorHunk(r, r.Root, r.Abs("a.txt"), work, false, base, h)
	if err != nil {
		t.Fatal(err)
	}
	m.Dir = filepath.Join(t.TempDir(), "not-directory")
	if err := os.WriteFile(m.Dir, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = m.Apply(r, p); err == nil {
		t.Fatal("published without durable recovery")
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "base\n" {
		t.Fatal("failed checkpoint modified index")
	}
}
