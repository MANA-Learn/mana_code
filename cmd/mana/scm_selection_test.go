// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi cmd/mayoi/scm_selection_test.go range, toggle and group tests.
package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func expectSCMSelection(t *testing.T, g *scmState, names ...string) {
	t.Helper()
	var got []string
	for _, r := range g.visibleRows() {
		if r.file() && g.selection.Has(r.key) {
			got = append(got, filepath.Base(r.entry.Path))
		}
	}
	slices.Sort(got)
	slices.Sort(names)
	if !slices.Equal(got, names) {
		t.Fatalf("selected %v, want %v", got, names)
	}
}

func TestSCMRangeSelectionAndSpace(t *testing.T) {
	for _, tree := range []bool{false, true} {
		name := "list"
		if tree {
			name = "tree"
		}
		t.Run(name, func(t *testing.T) { checkSCMRangeSelection(t, t.TempDir(), tree) })
	}
	t.Run("ssh-tree", func(t *testing.T) { checkSCMRangeSelection(t, sshtest.Start(t).Dir, true) })
}

func checkSCMRangeSelection(t *testing.T, root string, tree bool) {
	repo, _, _ := scmFixture(t, root)
	for _, name := range []string{"range-a.txt", "range-b.txt", "range-c.txt", "range-d.txt"} {
		if _, err := vfs.WriteFile(filepath.Join(root, name), []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, root)
	a.changePreference(func(p *settings.Prefs) { p.ScmTree = tree })
	tt.Frame()
	g := f.scm
	click := func(mods ui.Modifiers, name string) {
		t.Helper()
		if err := tt.ClickWith(mods, name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click(0, "Untracked: range-d.txt")
	click(ui.Shift, "Untracked: range-b.txt")
	expectSCMSelection(t, g, "range-b.txt", "range-c.txt", "range-d.txt")
	if shot := os.Getenv("MANA_SCM_SELECTION_SHOT"); shot != "" && !remote.Is(root) {
		file, err := os.Create(shot)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
	if !tt.Focused("SCM entries") {
		t.Fatal("modified click did not keep list focus")
	}
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	expectSCMSelection(t, g, "range-c.txt", "range-d.txt")
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Frame()
	expectSCMSelection(t, g, "range-b.txt", "range-c.txt", "range-d.txt")
	initial, err := vfs.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running })
	if g.selection.Len() != 0 {
		t.Fatal("moved groups kept stale selection")
	}
	for _, name := range []string{"range-b.txt", "range-c.txt", "range-d.txt"} {
		out, err := workspace.Git(root, "show", ":"+name)
		if err != nil || string(out) != name+"\n" {
			t.Fatal("batch stage", name, string(out), err, a.status)
		}
	}
	if _, err := workspace.Git(root, "show", ":range-a.txt"); err == nil {
		t.Fatal("stage included unselected file")
	}
	if !a.sourceIndexManager().HasUndo(repo) {
		t.Fatal("batch skipped recovery")
	}
	click(0, "Staged Changes: range-b.txt")
	click(ui.Shift, "Staged Changes: range-d.txt")
	expectSCMSelection(t, g, "range-b.txt", "range-c.txt", "range-d.txt")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running })
	after, err := vfs.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	// Git may refresh stat metadata, so assert the actual index tree contents.
	if bytes.Equal(initial, after) {
		t.Log("index bytes returned to original checkpoint")
	}
	for _, name := range []string{"range-a.txt", "range-b.txt", "range-c.txt", "range-d.txt"} {
		if _, err := workspace.Git(root, "show", ":"+name); err == nil {
			t.Fatal("unstage left file", name)
		}
	}
	if out, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(out) != "index\n" {
		t.Fatal("unrelated staged file changed", string(out), err)
	}
}

func TestSCMSelectionToggleKeyboardAndContextMenu(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	for _, name := range []string{"range-a.txt", "range-b.txt", "range-c.txt", "range-d.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, root)
	g := f.scm
	click := func(mods ui.Modifiers, name string) {
		t.Helper()
		if err := tt.ClickWith(mods, "Untracked: "+name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click(0, "range-b.txt")
	click(ui.Ctrl, "range-d.txt")
	expectSCMSelection(t, g, "range-b.txt", "range-d.txt")
	click(ui.Ctrl, "range-d.txt")
	expectSCMSelection(t, g, "range-b.txt")
	click(ui.Shift, "range-b.txt")
	g.list.Handle.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	expectSCMSelection(t, g, "range-c.txt")
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	expectSCMSelection(t, g, "range-c.txt", "range-d.txt")
	// An action on a non-selected row acts on that row only.
	if err := tt.RightClick("Untracked: range-a.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Stage Changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running && scmHasStagedPath(g, filepath.Join(root, "range-a.txt")) })
	expectSCMSelection(t, g, "range-c.txt", "range-d.txt")
	if out, err := workspace.Git(root, "show", ":range-a.txt"); err != nil || string(out) != "range-a.txt\n" {
		t.Fatal("menu stage", string(out), err)
	}
	if err := tt.RightClick("Untracked: range-c.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Stage Changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running && scmHasStagedPath(g, filepath.Join(root, "range-c.txt")) })
	for _, name := range []string{"range-c.txt", "range-d.txt"} {
		if _, err := workspace.Git(root, "show", ":"+name); err != nil {
			t.Fatal("menu omitted selected row", name, err)
		}
	}
	if _, err := workspace.Git(root, "show", ":range-b.txt"); err == nil {
		t.Fatal("menu included unselected row")
	}
	if !a.sourceIndexManager().HasUndo(repo) {
		t.Fatal("menu skipped recovery")
	}
	g.list.Handle.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Frame()
	if g.selection.Len() != len(g.status.Entries)+1 { // code.txt appears on both index sides.
		t.Fatal("Select All did not choose every visible file", g.selection.Len(), len(g.status.Entries))
	}
}

func TestSCMSelectionUnstagesRenameAndKeepsDirtyGuard(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	// Preserve the HEAD blob in the index so Git identifies a true rename,
	// rather than unrelated delete/add entries with zero content similarity.
	if _, err := workspace.Git(root, "reset", "HEAD", "--", "code.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "mv", "code.txt", "renamed.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("other\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Git(root, "add", "other.txt"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	g := f.scm
	renamed := false
	for _, r := range g.rows {
		if r.group == groupStaged && r.entry.Path == filepath.Join(root, "renamed.txt") {
			renamed = r.entry.Orig == filepath.Join(root, "code.txt")
		}
	}
	if !renamed {
		t.Fatal("fixture did not produce a staged rename")
	}
	if err := tt.Click("Staged Changes: other.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ClickWith(ui.Ctrl, "Staged Changes: renamed.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	expectSCMSelection(t, g, "other.txt", "renamed.txt")
	if !tt.Focused("SCM entries") {
		t.Fatal("rename selection lost focus")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	pump(func() bool { return !a.busy && !g.running })
	if out, err := workspace.Git(root, "show", ":code.txt"); err != nil || string(out) != "base\n" {
		t.Fatal("rename source not restored", string(out), err, a.status)
	}
	for _, name := range []string{"renamed.txt", "other.txt"} {
		if _, err := workspace.Git(root, "show", ":"+name); err == nil {
			t.Fatal("unstage retained path", name)
		}
	}
	if !a.sourceIndexManager().HasUndo(repo) {
		t.Fatal("rename skipped recovery")
	}
	a.openFile(f, filepath.Join(root, "renamed.txt"))
	pump(func() bool { return f.active != nil && a.activeDiffTab() == nil })
	f.active.SetText("private\n")
	a.openSCM()
	tt.Frame()
	pump(func() bool { return !g.running })
	before, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range g.visibleRows() {
		if r.file() {
			g.selection.Add(r.key)
			if r.group == groupUntracked {
				g.selected = slices.IndexFunc(g.visibleRows(), func(x scmRow) bool { return x.key == r.key })
			}
		}
	}
	a.toggleSelectedSCMStage(f)
	after, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	if a.busy || !bytes.Equal(before, after) || f.active.Text() != "private\n" {
		t.Fatal("bulk index bypassed dirty guard")
	}
}

func scmHasStagedPath(g *scmState, path string) bool {
	for _, r := range g.rows {
		if r.file() && r.group == groupStaged && r.entry.Path == path {
			return true
		}
	}
	return false
}

func TestSCMSelectionHoverActionPreservesRange(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	for _, name := range []string{"range-a.txt", "range-b.txt", "range-c.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, f, tt, pump := commitHarness(t, root)
	g := f.scm
	if err := tt.Click("Untracked: range-b.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ClickWith(ui.Shift, "Untracked: range-c.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	hoverAction := func(row, label string) {
		t.Helper()
		box, ok := tt.Find(row)
		if !ok {
			t.Fatal("missing row", row)
		}
		tt.Move(box.X+box.W/2, box.Y+box.H/2)
		tt.Frame()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	hoverAction("Untracked: range-a.txt", "Stage Changes")
	pump(func() bool { return !a.busy && !g.running && scmHasStagedPath(g, filepath.Join(root, "range-a.txt")) })
	expectSCMSelection(t, g, "range-b.txt", "range-c.txt")
	hoverAction("Untracked: range-b.txt", "Stage Changes")
	pump(func() bool { return !a.busy && !g.running && scmHasStagedPath(g, filepath.Join(root, "range-b.txt")) })
	if _, err := workspace.Git(root, "show", ":range-c.txt"); err != nil {
		t.Fatal("hover button omitted selected file", err)
	}
	if err := tt.Click("Staged Changes: range-b.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ClickWith(ui.Shift, "Staged Changes: range-c.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	hoverAction("Staged Changes: range-c.txt", "Unstage Changes")
	pump(func() bool { return !a.busy && !g.running && !scmHasStagedPath(g, filepath.Join(root, "range-c.txt")) })
	if !scmHasStagedPath(g, filepath.Join(root, "range-a.txt")) {
		t.Fatal("hover unstage included unselected row")
	}
}

func TestSCMSelectionGroupsAndCollapsedFolders(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "dir", "both.txt")
	g := &scmState{root: root, tree: true}
	for _, group := range []scmGroup{groupStaged, groupChanges, groupUntracked} {
		g.rows = append(g.rows, scmRow{entry: git.Entry{Path: path}, key: scmEntryKey(group, path), group: group})
	}
	var staged, changed scmRow
	for _, r := range g.visibleRows() {
		if r.file() {
			g.selection.Add(r.key)
			if r.group == groupStaged {
				staged = r
			} else if r.group == groupChanges {
				changed = r
			}
		}
	}
	if len(g.scmActionEntries(staged)) != 1 || len(g.scmActionEntries(changed)) != 2 {
		t.Fatal("selection mixed index sides")
	}
	g.closedDirs = map[string]bool{}
	for _, r := range g.visibleRows() {
		if r.dir != "" {
			g.closedDirs[r.key] = true
		}
	}
	g.dirsGen++
	g.visibleRows()
	if g.selection.Len() != 0 {
		t.Fatal("collapsed files remained selected")
	}
}
