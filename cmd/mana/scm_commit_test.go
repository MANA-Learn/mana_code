package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSCMCommitAmendUndoAndStageAllActualControls(t *testing.T) {
	root := t.TempDir()
	_, _, base := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	typeMessage := func(text string) { t.Helper(); click("Commit Message"); tt.Type(text); tt.Frame() }
	typeMessage("UI commit")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Head != base })
	first := g.status.Head
	if b, e := workspace.Git(root, "show", "HEAD:code.txt"); e != nil || string(b) != "index\n" {
		t.Fatal("commit included wrong Git layer", e)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "code.txt")); string(b) != "disk\n" {
		t.Fatal("commit overwrote unstaged bytes")
	}
	if g.message != "" {
		t.Fatal("committed message not cleared")
	}
	typeMessage("UI amended")
	click("Amend")
	click("Amend commit")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Head != first })
	amended := g.status.Head
	if b, e := workspace.Git(root, "rev-parse", "HEAD^"); e != nil || strings.TrimSpace(string(b)) != base {
		t.Fatal("amend created an extra commit", e)
	}
	click("Undo last commit")
	pump(func() bool { return !a.busy && g.undoCommitPreview != nil })
	click("Cancel undo commit")
	if b, e := workspace.Git(root, "rev-parse", "HEAD"); e != nil || strings.TrimSpace(string(b)) != amended {
		t.Fatal("cancel undo moved HEAD", e)
	}
	click("Undo last commit")
	pump(func() bool { return !a.busy && g.undoCommitPreview != nil })
	click("Confirm undo commit")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Head == base })
	if g.message != "UI amended" || g.amend {
		t.Fatal("undo did not restore draft message")
	}
	if b, e := workspace.Git(root, "show", ":code.txt"); e != nil || string(b) != "index\n" {
		t.Fatal("soft undo changed staged bytes", e)
	}
	click("Unstage all SCM")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && !g.status.Entries[0].Staged() })
	click("Commit")
	pump(func() bool { return !a.busy && g.needsStage })
	click("Cancel commit")
	if b, e := workspace.Git(root, "rev-parse", "HEAD"); e != nil || strings.TrimSpace(string(b)) != base {
		t.Fatal("cancel stage-all moved HEAD", e)
	}
	click("Commit")
	pump(func() bool { return !a.busy && g.needsStage })
	click("Stage all & commit")
	pump(func() bool {
		return !a.busy && !g.running && g.status != nil && g.status.Head != base && len(g.status.Entries) == 0
	})
	if b, e := workspace.Git(root, "show", "HEAD:code.txt"); e != nil || string(b) != "disk\n" {
		t.Fatal("stage-all commit lost working content", e)
	}
}

func TestSCMCommitDisclosesStagedPathsOutsideOpenedFolder(t *testing.T) {
	root := t.TempDir()
	_, _, base := scmFixture(t, root)
	child := filepath.Join(root, "folder")
	if e := os.Mkdir(child, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(child, "inside.txt"), []byte("inside"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := workspace.Git(root, "add", "--", "folder/inside.txt"); e != nil {
		t.Fatal(e)
	}
	a, f, tt, pump := commitHarness(t, child)
	g := f.sourceControl()
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	click("Staged Changes: inside.txt")
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	click("Commit Message")
	tt.Type("scope commit")
	tt.Frame()
	click("Commit")
	pump(func() bool { return !a.busy && g.commitPreview != nil })
	if g.commitPreview.Outside() != 1 || g.commitPreview.Count() != 2 {
		t.Fatal("outside staged path was not disclosed")
	}
	if out := os.Getenv("MANA_SCM_COMMIT_SHOT"); out != "" {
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
	if b, e := workspace.Git(root, "rev-parse", "HEAD"); e != nil || strings.TrimSpace(string(b)) != base {
		t.Fatal("broader commit ran before confirmation", e)
	}
	click("Cancel commit")
	click("Commit")
	pump(func() bool { return !a.busy && g.commitPreview != nil })
	click("Confirm repository commit")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Head != base })
	if b, e := workspace.Git(root, "show", "HEAD:code.txt"); e != nil || string(b) != "index\n" {
		t.Fatal("confirmed index commit failed", e)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "code.txt")); string(b) != "disk\n" {
		t.Fatal("confirmed commit changed unstaged outside content")
	}
}

func commitHarness(t *testing.T, root string) (*application, *fileWorkspace, *ui.Tester, func(func() bool)) {
	t.Helper()
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 4096)
	a := &application{store: store, project: root, dispatch: func(fn func()) { q <- fn }}
	a.addProject(root)
	f := a.fileSpace()
	t.Cleanup(f.close)
	width, height := 1440, 1000
	if os.Getenv("MANA_SCM_COMMIT_NARROW") == "1" {
		width, height = 960, 800
	}
	tt := ui.NewTester(a.view, width, height)
	pump := func(until func() bool) {
		t.Helper()
		// The loopback POSIX host on Windows launches Git Bash for each SSH
		// request. Reversible multi-file operations deliberately revalidate
		// paths and fingerprints before publishing; retain those assertions
		// and give this integration harness a bounded remote IO budget.
		budget := 20 * time.Second
		if remote.Is(root) {
			budget = 90 * time.Second
		}
		started := time.Now()
		deadline := time.NewTimer(budget)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("commit UI timeout after", time.Since(started), a.status)
			}
		}
		if elapsed := time.Since(started); elapsed > 20*time.Second {
			t.Logf("remote UI operation completed after %s: %s", elapsed.Round(time.Millisecond), a.status)
		}
		tt.Frame()
	}
	a.openSCM()
	tt.Frame()
	pump(func() bool { return !f.sourceControl().running && f.sourceControl().status != nil })
	return a, f, tt, pump
}

func TestSourceGitBlocksAChildFolderOfRunningAgentWorktree(t *testing.T) {
	root := t.TempDir()
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	worktree := filepath.Join(root, "worktree")
	a := &application{store: store, sessions: []*sessionView{{data: &workspace.Session{Dir: worktree}, running: true}}}
	f := &fileWorkspace{root: filepath.Join(worktree, "src")}
	if a.sourceIndexAllowed(f) {
		t.Fatal("child folder could change running agent's index")
	}
	f.root = filepath.Join(root, "worktree-extra")
	if !a.sourceIndexAllowed(f) {
		t.Fatal("unrelated worktree was blocked by a prefix match")
	}
}

func TestSCMUndoCommitPreservesExistingAndNewDraft(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	click("Undo last commit")
	pump(func() bool { return !a.busy && g.undoCommitPreview != nil })
	click("Commit Message")
	tt.Type("next commit draft")
	tt.Frame()
	if g.undoCommitPreview != nil {
		t.Fatal("editing a draft left old undo confirmation active")
	}
	click("Undo last commit")
	pump(func() bool { return !a.busy && g.undoCommitPreview != nil })
	click("Confirm undo commit")
	pump(func() bool { return !a.busy && !g.running && g.status != nil && g.status.Head == "" })
	if g.message != "next commit draft" {
		t.Fatal("undo erased existing draft", g.message)
	}
}

func TestSCMCommitDraftsStayInTheirWorkspace(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	scmFixture(t, first)
	scmFixture(t, second)
	a, f, tt, pump := commitHarness(t, first)
	if e := tt.Click("Commit Message"); e != nil {
		t.Fatal(e)
	}
	tt.Type("first draft")
	tt.Frame()
	a.activateFolder(second, true)
	a.openSCM()
	tt.Frame()
	other := a.fileSpace()
	t.Cleanup(other.close)
	pump(func() bool { return other.scm != nil && !other.scm.running && other.scm.status != nil })
	if other.scm.message != "" {
		t.Fatal("new workspace inherited another commit draft")
	}
	if e := tt.Click("Commit Message"); e != nil {
		t.Fatal(e)
	}
	tt.Type("second draft")
	tt.Frame()
	if f.scm.message != "first draft" || other.scm.message != "second draft" {
		t.Fatal("draft editing crossed workspaces")
	}
	a.activateFolder(first, true)
	a.openSCM()
	tt.Frame()
	if f.scm.message != "first draft" || other.scm.message != "second draft" {
		t.Fatal("switching discarded a commit draft")
	}
}
