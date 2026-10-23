package main

import (
	"bytes"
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

func TestSCMIndexActualControlsAndDirtyBufferProtection(t *testing.T) {
	root := t.TempDir()
	repo, _, head := scmFixture(t, root)
	before, e := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 4096)
	a := &application{store: store, project: root, dispatch: func(fn func()) { q <- fn }}
	a.addProject(root)
	f := a.fileSpace()
	defer f.close()
	width, height := 1280, 860
	if os.Getenv("MANA_SCM_INDEX_NARROW") == "1" {
		width, height = 960, 800
	}
	tt := ui.NewTester(a.view, width, height)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(15 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("SCM index UI timeout", a.status)
			}
		}
		tt.Frame()
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("unsaved editor")
	a.openSCM()
	tt.Frame()
	g := f.sourceControl()
	pump(func() bool { return !g.running && g.status != nil })
	title := "SOURCE CONTROL · " + g.status.Branch
	if box, ok := tt.Find(title); !ok || box.W < 180 {
		t.Fatal("SCM title squeezed by actions", box, ok)
	}
	if a.sourceIndexAllowed(f) {
		t.Fatal("dirty buffer allowed SCM mutation")
	}
	click("Stage all SCM")
	if a.busy {
		t.Fatal("disabled SCM button launched an operation")
	}
	d.Undo()
	tt.Frame()
	if !a.sourceIndexAllowed(f) {
		t.Fatal("clean workspace remains blocked")
	}
	// The same saved file may also be open from an overlapping project root.
	parent := filepath.Dir(root)
	duplicate, e := editor.Open(parent, filepath.Join(root, "code.txt"), nil)
	if e != nil {
		t.Fatal(e)
	}
	space := &fileWorkspace{root: parent, docs: []*editor.Document{duplicate}, checking: map[*editor.Document]bool{}, checkAgain: map[*editor.Document]bool{}}
	a.files[parent] = space
	duplicate.SetText("dirty overlapping project")
	if a.sourceIndexAllowed(f) {
		t.Fatal("overlapping dirty buffer was ignored")
	}
	duplicate.Undo()
	a.lockSourceIndex(f, true)
	duplicate.SetText("must stay locked")
	if duplicate.Text() != "disk\n" {
		t.Fatal("overlapping document was editable while staging")
	}
	a.lockSourceIndex(f, false)
	click("Changes: code.txt")
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && scmDisplayed(a, f).review.reviewModel != nil && !scmDisplayed(a, f).reviewRunning
	})
	if out := os.Getenv("MANA_SCM_INDEX_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		file.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	click("Stage SCM file")
	if a.fileBusyRoot != root {
		t.Fatal("native edit/save callbacks not locked")
	}
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) == 1 && !g.status.Entries[0].Unstaged()
	})
	if b, e := workspace.Git(root, "show", ":code.txt"); e != nil || string(b) != "disk\n" {
		t.Fatal("SCM did not stage saved bytes", e)
	}
	if a.fileBusyRoot != "" || !g.hasIndexUndo {
		t.Fatal("SCM completion lost lock or backup state")
	}
	if g.choice.group != groupStaged || g.choice.entry == nil {
		t.Fatal("staged selection did not follow file")
	}
	if e = os.WriteFile(filepath.Join(root, "code.txt"), []byte("later work\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.checkDisk(f, d, false)
	pump(func() bool { return d.Text() == "later work\n" && !d.Dirty() })
	click("Undo SCM index")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) == 1 && g.status.Entries[0].Unstaged()
	})
	after, e := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("SCM undo did not restore exact index", e)
	}
	if d.Text() != "later work\n" {
		t.Fatal("SCM index undo changed newer buffer")
	}
	click("Unstage all SCM")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) == 1 && !g.status.Entries[0].Staged()
	})
	if b, e := workspace.Git(root, "show", ":code.txt"); e != nil || string(b) != "base\n" {
		t.Fatal("SCM unstage all failed", e)
	}
	click("Stage all SCM")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) == 1 && !g.status.Entries[0].Unstaged()
	})
	click("Staged Changes: code.txt")
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	click("Unstage SCM file")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && len(g.status.Entries) == 1 && !g.status.Entries[0].Staged()
	})
	b, e := workspace.Git(root, "rev-parse", "HEAD")
	if e != nil || strings.TrimSpace(string(b)) != head {
		t.Fatal("SCM staging moved HEAD", e)
	}
	a.scmVisible = false
	a.showFiles = true
	if !a.runCommand("git.stageFile") {
		t.Fatal("source file command unavailable")
	}
	pump(func() bool { return !a.busy })
	if b, e := workspace.Git(root, "show", ":code.txt"); e != nil || string(b) != "later work\n" {
		t.Fatal("source file command did not stage saved bytes", e)
	}
	if !a.runCommand("git.unstageFile") {
		t.Fatal("source unstage command unavailable")
	}
	pump(func() bool { return !a.busy })
	if b, e := workspace.Git(root, "show", ":code.txt"); e != nil || string(b) != "base\n" {
		t.Fatal("source unstage command failed", e)
	}
	if e = os.WriteFile(filepath.Join(root, "code.txt"), []byte("base\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openSCM()
	tt.Frame()
	pump(func() bool {
		view := scmDisplayed(a, f).review
		return !g.running && g.status != nil && len(g.status.Entries) == 0 && (view == nil || view.reviewModel != nil && len(view.reviewModel.Files) == 0) && g.choice.key == ""
	})
	click("Stage all SCM")
	if a.busy {
		t.Fatal("empty batch action remained enabled")
	}
}
