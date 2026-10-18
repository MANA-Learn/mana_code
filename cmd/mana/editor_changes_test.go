// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi gitmarks_test.go and git_test.go editor hunk tests.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/editor"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEditorChangesGutterPeekRevertUndoAndStageUnsaved(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	base := "a\nb\nc\nd\ne\nf\n"
	if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "commit", "-am", "lines"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("a\nB\nc\nd\nE\nf\n")
	d.GoTo(2, 1)
	tt.Frame()
	ready := func() bool { _, hs, v := d.Changes(); return len(hs) == 2 && v == d.Version() }
	pump(ready)
	if !a.runCommand("git.showChange") {
		t.Fatal("Show Change missing")
	}
	tt.Frame()
	if !tt.HasText("Change 1 of 2 since HEAD") {
		t.Fatal("no peek toolbar")
	}
	if out := os.Getenv("MANA_EDITOR_CHANGE_SHOT"); out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closed := file.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	if err := tt.Click("Revert Change (buffer)"); err != nil {
		t.Fatal(err)
	}
	if d.Text() != "a\nb\nc\nd\nE\nf\n" || !d.Dirty() {
		t.Fatal("wrong buffer revert", d.Text())
	}
	if got, _ := os.ReadFile(filepath.Join(root, "code.txt")); string(got) != base {
		t.Fatal("buffer revert wrote disk")
	}
	if !d.Undo() || d.Text() != "a\nB\nc\nd\nE\nf\n" {
		t.Fatal("revert not one editor undo")
	}
	d.GoTo(2, 1)
	tt.Frame()
	pump(ready)
	if err := tt.Click("Git change line 2"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Stage Change"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !a.busy })
	if got, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(got) != "a\nB\nc\nd\ne\nf\n" {
		t.Fatal("wrong staged buffer region", string(got), err, a.status)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "code.txt")); string(got) != base {
		t.Fatal("buffer stage wrote disk")
	}
	if !d.Dirty() || d.ReadOnly() || !a.sourceIndexManager().HasUndo(f.sourceControl().repo) {
		t.Fatal("buffer or recovery state lost", a.status)
	}
	pump(ready)
	d.GoTo(2, 1)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyF5)
	tt.Frame()
	pump(func() bool { start, _ := d.Selection(); return d.Snapshot().LineAt(start) == 4 })
	start, _ := d.Selection()
	if d.Snapshot().LineAt(start) != 4 {
		t.Fatal("next change did not navigate editor")
	}
	tt.Key(ui.Alt|ui.Shift, ui.KeyF5)
	tt.Frame()
	pump(func() bool { start, _ := d.Selection(); return d.Snapshot().LineAt(start) == 1 })
	start, _ = d.Selection()
	if d.Snapshot().LineAt(start) != 1 {
		t.Fatal("previous change did not navigate editor")
	}
}

func TestEditorCombinedStagePreviewCancelConfirmAndStale(t *testing.T) {
	for _, action := range []string{"cancel", "escape", "confirm", "stale"} {
		t.Run(action, func(t *testing.T) {
			root := t.TempDir()
			scmFixture(t, root)
			base := "a\nb\nc\n"
			index := "a\ninserted\nb\nc\n"
			work := "a\nB\nc\n"
			file := filepath.Join(root, "code.txt")
			if err := os.WriteFile(file, []byte(base), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := workspace.Git(root, "commit", "-am", "base lines"); err != nil {
				t.Fatal(err)
			}
			os.WriteFile(file, []byte(index), 0644)
			if _, err := workspace.Git(root, "add", "code.txt"); err != nil {
				t.Fatal(err)
			}
			os.WriteFile(file, []byte(base), 0644)
			a, f, tt, pump := commitHarness(t, root)
			tt.Click("Back to files")
			a.openFile(f, file)
			pump(func() bool { return f.active != nil })
			d := f.active
			d.SetText(work)
			d.GoTo(2, 1)
			tt.Frame()
			pump(func() bool { _, hs, v := d.Changes(); return len(hs) == 1 && v == d.Version() })
			if !a.runCommand("git.stageChange") {
				t.Fatal("stage command missing")
			}
			pump(func() bool {
				return !a.busy && f.editorStagePreview != nil && f.editorStagePreview.view.reviewModel != nil && !f.editorStagePreview.view.reviewLoading
			})
			if !a.macroPromptOpen() {
				t.Fatal("macro missed combined stage confirmation")
			}
			if out := os.Getenv("MANA_EDITOR_STAGE_SHOT"); out != "" && action == "confirm" {
				file, err := os.Create(out)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, tt.Image())
				closed := file.Close()
				if err != nil || closed != nil {
					t.Fatal(err, closed)
				}
			}
			if got, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(got) != index {
				t.Fatal("preview staged before confirmation", string(got), err)
			}
			if action == "escape" {
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
			} else if action == "cancel" {
				if err := tt.Click("Cancel combined stage"); err != nil {
					t.Fatal(err)
				}
			} else {
				if action == "stale" {
					os.WriteFile(filepath.Join(root, "other.txt"), []byte("new staged work"), 0644)
					if _, err := workspace.Git(root, "add", "other.txt"); err != nil {
						t.Fatal(err)
					}
				}
				if err := tt.Click("Confirm combined stage"); err != nil {
					t.Fatal(err)
				}
				pump(func() bool { return !a.busy })
			}
			want := index
			if action == "confirm" {
				want = work
			}
			if got, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(got) != want {
				t.Fatal("wrong combined stage outcome", action, string(got), err, a.status)
			}
			if d.Text() != work || !d.Dirty() {
				t.Fatal("combined stage changed unsaved buffer")
			}
			if got, _ := os.ReadFile(file); string(got) != base {
				t.Fatal("combined stage wrote disk")
			}
			if action == "stale" && !strings.Contains(a.status, "changed") {
				t.Fatal("stale index not reported", a.status)
			}
			if f.editorStagePreview != nil || a.sourceBusyScope != "" {
				t.Fatal("pending confirmation or lock leaked")
			}
		})
	}
}

func TestEditorStageGuardsOtherBuffersAndRunningAgents(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	tt.Click("Back to files")
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	pump(func() bool { base, _, _ := d.Changes(); return base != nil })
	d.SetText("unsaved selected buffer")
	tt.Frame()
	if !a.editorStageAllowed(f, d) {
		t.Fatal("selected unsaved buffer was blocked")
	}
	path := filepath.Join(root, "other.txt")
	os.WriteFile(path, []byte("other"), 0644)
	other, err := editor.Open(root, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	alias := filepath.Join(root, "alias")
	a.files[alias] = &fileWorkspace{root: alias, docs: []*editor.Document{other}}
	other.SetText("dirty sibling")
	if a.editorStageAllowed(f, d) {
		t.Fatal("dirty sibling allowed index publication")
	}
	other.Undo()
	delete(a.files, alias)
	agent := &sessionView{data: &workspace.Session{Dir: root}, running: true}
	a.sessions = append(a.sessions, agent)
	if a.editorStageAllowed(f, d) {
		t.Fatal("running agent allowed buffer stage")
	}
	agent.running = false
	if !a.editorStageAllowed(f, d) {
		t.Fatal("stopped workspace remains blocked")
	}
}

func TestEditorGitGutterStaysVisibleWhileScrollingHorizontally(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	base := strings.Repeat("wide", 400) + "\na\nb\n"
	file := filepath.Join(root, "code.txt")
	os.WriteFile(file, []byte(base), 0644)
	if _, err := workspace.Git(root, "commit", "-am", "wide file"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	tt.Click("Back to files")
	a.openFile(f, file)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText(strings.Repeat("wide", 400) + "\nA\nb\n")
	d.GoTo(2, 1)
	tt.Frame()
	pump(func() bool { _, hs, v := d.Changes(); return len(hs) == 1 && v == d.Version() })
	before, ok := tt.Find("Git change line 2")
	if !ok {
		t.Fatal("no gutter marker")
	}
	imageBefore := tt.Image()
	px, py := int(before.X+3), int(before.Y+before.H/2)
	barBefore := imageBefore.RGBAAt(px, py)
	tt.Scroll(800, 250, 400, 0)
	tt.Frame()
	if d.ViewState().ScrollX <= 0 {
		t.Fatal("horizontal scroll fixture did not move")
	}
	after, ok := tt.Find("Git change line 2")
	if !ok || after.X != before.X {
		t.Fatal("gutter scrolled away", before, after, d.ViewState().ScrollX)
	}
	if got := tt.Image().RGBAAt(px, py); got != barBefore {
		t.Fatal("painted Git marker moved away from its hit target", barBefore, got, d.ViewState().ScrollX)
	}
	if err := tt.Click("Git change line 2"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Close Change"); !ok {
		t.Fatal("scrolled change cannot be inspected")
	}
}

func TestEditorLargeTrackedFileTypingKeepsOneChangedLine(t *testing.T) {
	if testing.Short() {
		t.Skip("large tracked-file regression")
	}
	root := t.TempDir()
	scmFixture(t, root)
	var text strings.Builder
	text.WriteString("package tracked\n")
	for i := 0; i < 100000; i++ {
		fmt.Fprintf(&text, "var x%d = %d // tracked line\n", i, i)
	}
	file := filepath.Join(root, "large.go")
	if err := os.WriteFile(file, []byte(text.String()), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "add", "large.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "commit", "-m", "large tracked file"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("Back to files"); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, file)
	pump(func() bool { return f.active != nil })
	d := f.active
	pump(func() bool { base, _, v := d.Changes(); return base != nil && v == d.Version() })
	d.GoTo(50000, 1)
	tt.Frame()
	start := time.Now()
	for i := 0; i < 100; i++ {
		tt.Type("a")
		tt.Frame()
	}
	t.Logf("100k tracked lines, typing 100 frames: %.2f ms/frame", float64(time.Since(start).Microseconds())/100000)
	pump(func() bool { _, hs, v := d.Changes(); return len(hs) == 1 && hs[0].BLen == 1 && v == d.Version() })
	if !d.Dirty() {
		t.Fatal("typing did not change buffer")
	}
	if data, _ := os.ReadFile(file); string(data) != text.String() {
		t.Fatal("typing wrote the tracked file")
	}
}

func TestEditorLargeHunkPeekStaysVisibleInNarrowWindow(t *testing.T) {
	t.Setenv("MANA_SCM_COMMIT_NARROW", "1")
	root := t.TempDir()
	scmFixture(t, root)
	base := strings.Repeat("old line\n", 100)
	if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "commit", "-am", "large hunk"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	tt.Click("Back to files")
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText(strings.Repeat("new line\n", 100))
	d.GoTo(1, 1)
	tt.Frame()
	pump(func() bool { _, hs, v := d.Changes(); return len(hs) == 1 && v == d.Version() })
	a.runCommand("git.showChange")
	tt.Frame()
	if _, ok := tt.Find("Close Change"); !ok {
		t.Fatal("large hunk has no visible peek controls")
	}
	if err := tt.Click("Close Change"); err != nil {
		t.Fatal("large hunk controls are clipped", err)
	}
}
