// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/gitmarks_test.go at the UPSTREAM.md pin.
package gitmarks

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/linediff"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func repo(t *testing.T) (string, func(...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	root := t.TempDir()
	hooks := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=test", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false", "-c", "core.hooksPath=" + hooks}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(args, err, string(out))
		}
	}
	run("init", "-b", "main")
	return root, run
}
func wait(t *testing.T, g *Marks, path string, b *ui.TextBuffer, q chan func()) {
	t.Helper()
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	for {
		g.Refresh(path, b.Snapshot(), func(fn func()) { q <- fn })
		if g.loaded && g.diffed && g.Version == b.Version() {
			return
		}
		select {
		case fn := <-q:
			fn()
		case <-deadline.C:
			t.Fatal("marks timeout")
		}
	}
}
func TestMarksFollowBufferAndHeadWithoutDiskWrites(t *testing.T) {
	root, run := repo(t)
	path := filepath.Join(root, "m.txt")
	if err := os.WriteFile(path, []byte("a\nb\nc\nd\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "base")
	g := &Marks{}
	defer g.Close()
	b := ui.NewTextBuffer("a\nB\nc\nnew\nd\n")
	q := make(chan func(), 32)
	wait(t, g, path, b, q)
	if !slices.Equal(g.Lines, []linediff.Kind{0, linediff.Modified, 0, linediff.Added, 0, 0}) {
		t.Fatal(g.Lines)
	}
	b.Set("a\nB\nc\nd\n")
	wait(t, g, path, b, q)
	if !slices.Equal(g.Lines, []linediff.Kind{0, linediff.Modified, 0, 0, 0}) {
		t.Fatal(g.Lines)
	}
	if data, _ := os.ReadFile(path); string(data) != "a\nb\nc\nd\n" {
		t.Fatal("comparison wrote disk")
	}
	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		t.Fatal(err)
	}
	run("commit", "-am", "new head")
	g.HeadMoved()
	wait(t, g, path, b, q)
	if len(g.Hunks) != 0 {
		t.Fatal("HEAD refresh stale", g.Hunks)
	}
}
func TestMarksDropLateLoadForPathGenerationAndClose(t *testing.T) {
	for _, action := range []string{"path", "head", "close"} {
		t.Run(action, func(t *testing.T) {
			root, run := repo(t)
			a, b := filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")
			os.WriteFile(a, []byte("A\n"), 0644)
			os.WriteFile(b, []byte("B\n"), 0644)
			run("add", ".")
			run("commit", "-m", "base")
			g := &Marks{}
			defer g.Close()
			buf := ui.NewTextBuffer("B\n")
			q := make(chan func(), 32)
			g.Refresh(a, buf.Snapshot(), func(fn func()) { q <- fn })
			var done func()
			select {
			case done = <-q:
			case <-time.After(15 * time.Second):
				t.Fatal("load timeout")
			}
			switch action {
			case "close":
				g.Close()
			case "path":
				g.Refresh(b, buf.Snapshot(), func(fn func()) { q <- fn })
			case "head":
				g.HeadMoved()
			}
			done()
			if g.loaded || g.Base() != nil {
				t.Fatal("late base accepted")
			}
			if action == "path" {
				wait(t, g, b, buf, q)
				if !slices.Equal(g.Base(), []string{"B", ""}) || len(g.Hunks) != 0 {
					t.Fatal("wrong path base", g.Base())
				}
			}
		})
	}
}
