package main

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func scmFixture(t *testing.T, root string) (*git.Repo, git.Entry, string) {
	t.Helper()
	run := func(args ...string) string {
		t.Helper()
		out, e := workspace.Git(root, args...)
		if e != nil {
			t.Fatal(e)
		}
		return strings.TrimSpace(string(out))
	}
	for _, args := range [][]string{{"init"}, {"config", "user.name", "SCM test"}, {"config", "user.email", "scm@mana.local"}, {"config", "core.autocrlf", "false"}, {"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", filepath.Join(t.TempDir(), "no-hooks")}} {
		run(args...)
	}
	path := filepath.Join(root, "code.txt")
	write := func(text string) {
		t.Helper()
		if _, e := vfs.WriteFile(path, []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("base\n")
	run("add", ".")
	run("commit", "-m", "base")
	head := run("rev-parse", "HEAD")
	write("index\n")
	run("add", "--", "code.txt")
	write("disk\n")
	repo, e := git.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	status, e := repo.Status()
	if e != nil || len(status.Entries) != 1 {
		t.Fatal("fixture status", status, e)
	}
	return repo, status.Entries[0], head
}

func TestSCMSourceGroupsHistoryAndReadOnlyVersions(t *testing.T) {
	root := t.TempDir()
	repo, _, head := scmFixture(t, root)
	before, e := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 4096)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	a.addProject(root)
	defer func() {
		for _, f := range a.files {
			f.close()
		}
	}()
	f := a.fileSpace()
	width, height := 1440, 1000
	if os.Getenv("MANA_SCM_NARROW") == "1" {
		width, height = 960, 800
	}
	tt := ui.NewTester(a.view, width, height)
	pump := func(until func() bool) {
		t.Helper()
		timer := time.NewTimer(12 * time.Second)
		defer timer.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-timer.C:
				f := a.fileSpace()
				var state *scmState
				if f != nil {
					state = f.scm
				}
				if state == nil {
					t.Fatal("SCM UI timed out without workspace state", a.status)
				}
				t.Fatalf("SCM UI timed out: %s; visible=%v running=%v error=%s", a.status, a.scmVisible, state.running, state.err)
			}
		}
		tt.Frame()
	}
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("unsaved editor\n")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyG)
	tt.Frame()
	g := f.sourceControl()
	pump(func() bool { return !g.running && g.status != nil && len(g.history) == 1 })
	if !a.scmVisible {
		t.Fatal("source SCM shortcut unavailable")
	}
	if e := tt.Click("Staged Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	in := scmDisplayed(a, f).review.reviewInputs[0]
	if in.Old != "base\n" || in.New != "index\n" {
		t.Fatalf("staged sides %+v", in)
	}
	if tt.HasText("Stage hunk") || tt.HasText("Revert hunk") {
		t.Fatal("read-only source preview exposed session mutation")
	}
	if os.Getenv("MANA_SCM_NARROW") == "1" {
		if e := tt.Click("Open file"); e != nil {
			t.Fatal("file action is outside narrow viewport", e)
		}
		if !a.scmVisible || !g.editor || f.active != d || !d.Dirty() {
			t.Fatal("narrow source preview could not reopen preserved buffer")
		}
		a.openSCM()
		if e := tt.Click("Staged Changes: code.txt"); e != nil {
			t.Fatal(e)
		}
		tt.Frame()
		pump(func() bool {
			return !g.running && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
		})
	}
	a.selected = scmDisplayed(a, f).review
	if a.hunkAllowed(scmDisplayed(a, f).review) {
		t.Fatal("render-only state accepted as managed session")
	}
	a.selected = nil
	if e := tt.Click("SCM inline diff"); e != nil {
		t.Fatal(e)
	}
	if scmDisplayed(a, f).review.reviewSplit {
		t.Fatal("inline layout did not switch")
	}
	if e := tt.Click("Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		input, ok := scmShownInput(a, f, "Unstaged")
		return !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil && ok && input.New == "unsaved editor\n"
	})
	in, _ = scmShownInput(a, f, "Unstaged")
	if in.Old != "index\n" {
		t.Fatal("unstaged side did not use index", in)
	}
	if e := tt.Click("Review all changes"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		return !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil && len(scmDisplayed(a, f).review.reviewInputs) == 2
	})
	staged, unstaged := scmDisplayed(a, f).review.reviewInputs[0], scmDisplayed(a, f).review.reviewInputs[1]
	if staged.Layer != "Staged" || unstaged.Layer != "Unstaged" || staged.New != "index\n" || unstaged.Old != "index\n" || unstaged.New != "unsaved editor\n" {
		t.Fatal("all changes lost staging boundary", staged, unstaged)
	}
	if !a.runCommand("git.nextChange") || scmDisplayed(a, f).review.reviewCursor == 0 {
		t.Fatal("source preview cannot navigate changes")
	}
	if out := os.Getenv("MANA_SCM_SHOT"); out != "" {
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
	if e := tt.Click("Commit " + git.ShortHash(head) + ": base"); e != nil {
		t.Fatal(e)
	}
	var commitView *sessionView
	pump(func() bool {
		tab := a.activeDiffTab()
		if tab != nil {
			commitView = tab.state.review
		}
		return commitView != nil && !a.activeDiffTab().state.reviewRunning && commitView.reviewModel != nil && strings.HasPrefix(commitView.reviewLabel, "Commit ")
	})
	in = commitView.reviewInputs[0]
	if in.OldExists || in.New != "base\n" {
		t.Fatal("root commit preview sides", in)
	}
	if !d.Dirty() || d.Text() != "unsaved editor\n" {
		t.Fatal("SCM preview replaced dirty document")
	}
	after, _ := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if !bytes.Equal(before, after) {
		t.Fatal("opening SCM changed index bytes")
	}
	current, e := workspace.Git(root, "rev-parse", "HEAD")
	if e != nil || strings.TrimSpace(string(current)) != head {
		t.Fatal("SCM preview moved HEAD", e)
	}
	other := t.TempDir()
	// The developer's home may itself be a repository. This case explicitly
	// tests a folder with no ancestor repository instead of scanning that home.
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(other))
	a.project = other
	a.openSCM()
	tt.Frame()
	h := a.fileSpace().sourceControl()
	pump(func() bool { return !h.running && h.err != "" })
	if h == g || commitView.reviewInputs[0].New != "base\n" {
		t.Fatal("SCM state crossed workspace boundary")
	}
	a.project = root
	a.runCommand("view.explorer")
	tt.Frame()
	if a.scmVisible || f.active != d || !d.Dirty() {
		t.Fatal("return to files lost workspace")
	}
}

func TestSCMRemoteVersionsAndFolderScope(t *testing.T) {
	h := sshtest.Start(t)
	repo, entry, head := scmFixture(t, h.Dir)
	for _, tc := range []struct {
		group    scmGroup
		old, new string
	}{{groupStaged, "base\n", "index\n"}, {groupChanges, "index\n", "disk\n"}} {
		old, newer := "@index", ""
		if tc.group == groupStaged {
			old, newer = head, "@index"
		}
		in := readSCMVersion(h.Dir, repo, entry.Path, entry.Path, old, newer, tc.group != groupStaged, nil, 64<<20, 0)
		if in.Note != "" || in.Old != tc.old || in.New != tc.new {
			t.Fatal("remote versions", in)
		}
	}
	inside := filepath.Join(h.Dir, "inside")
	rows := buildSCMRows(inside, &git.Status{Entries: []git.Entry{entry, {Path: filepath.Join(inside, "file.txt"), X: 'M', Y: 'M'}}}, nil, 50)
	files := 0
	for _, row := range rows {
		if !row.header && !row.more && row.commit == nil {
			files++
			if row.entry.Path == entry.Path {
				t.Fatal("selected subfolder exposed sibling changes")
			}
		}
	}
	if files != 2 {
		t.Fatal("mixed staged/unstaged entry not listed in both groups", files)
	}
}

func TestSCMPreviewBoundsGitObjects(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "large.txt")
	os.WriteFile(path, bytes.Repeat([]byte("x"), 2<<20+1), 0600)
	if _, e := workspace.Git(root, "add", "--", "large.txt"); e != nil {
		t.Fatal(e)
	}
	in := readSCMInput(root, repo, path, path, "", "@index", false)
	if in.Note == "" || in.New != "" {
		t.Fatal("oversized Git blob read into review", in.Note)
	}
}
