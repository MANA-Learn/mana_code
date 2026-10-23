// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi cmd/mayoi/scm_unit_test.go TestTreeRows.
package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestSCMTreeRowsUpstream(t *testing.T) {
	root := t.TempDir()
	var entries []scmRow
	for _, name := range []string{"a/b/c.go", "a/b/d.go", "a/e.go", "main.go", "x/y/z/w.go"} {
		entries = append(entries, scmRow{entry: git.Entry{Path: filepath.Join(root, filepath.FromSlash(name))}, key: name, label: name, group: groupChanges})
	}
	show := func(rows []scmRow) string {
		var out []string
		for _, row := range rows {
			name := filepath.Base(row.entry.Path)
			if row.dir != "" {
				name = row.label + "/"
			}
			out = append(out, strings.Repeat(" ", row.depth)+name)
		}
		return strings.Join(out, "|")
	}
	rows := scmTreeRows(nil, groupChanges, entries, root, nil)
	if got, want := show(rows), "a/| b/|  c.go|  d.go| e.go|x/y/z/| w.go|main.go"; got != want {
		t.Fatalf("%s, want %s", got, want)
	}
	closed := map[string]bool{rows[1].key: true}
	if got, want := show(scmTreeRows(nil, groupChanges, entries, root, closed)), "a/| b/| e.go|x/y/z/| w.go|main.go"; got != want {
		t.Fatalf("%s, want %s", got, want)
	}
	// Projection must not change the original path, depth, or identity.
	if entries[0].depth != 0 || entries[0].key != "a/b/c.go" {
		t.Fatal("mutated worker input")
	}
}

func TestSCMTreeUIFoldersRefreshAndSpaceGuard(t *testing.T) {
	root := t.TempDir()
	repo, _, _ := scmFixture(t, root)
	path := filepath.Join(root, "nested", "deep", "new.go")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package example\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	if err := tt.Click("View as tree"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.scm.tree })
	folder := "Toggle SCM folder Untracked: " + filepath.Dir(path)
	if _, ok := tt.Find(folder); !ok {
		t.Fatal("missing compressed folder", folder)
	}
	if err := tt.Click(folder); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.scm.closedDirs[findSCMDirKey(f.scm, filepath.Dir(path), groupUntracked)] })
	if _, ok := tt.Find("Untracked: nested/deep/new.go"); ok {
		t.Fatal("closed folder retained child")
	}
	// A directory selected in the native List cannot stage any file.
	selected := f.scm.selected
	visible := f.scm.visibleRows()
	if selected < 0 || selected >= len(visible) || visible[selected].dir != filepath.Dir(path) {
		t.Fatal("folder did not remain selected")
	}
	before, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	f.scm.list.Handle.Focus()
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	after, err := os.ReadFile(filepath.Join(repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	if a.busy || !bytes.Equal(before, after) {
		t.Fatal("Space on directory changed index")
	}
	f.scm.stale = true
	a.followSCM(f)
	pump(func() bool { return !f.scm.running })
	if _, ok := tt.Find("Untracked: nested/deep/new.go"); ok {
		t.Fatal("refresh expanded directory")
	}
	if err := tt.Click(folder); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { _, ok := tt.Find("Untracked: nested/deep/new.go"); return ok })
	if err := tt.Click("Untracked: nested/deep/new.go"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool {
		tab := a.activeDiffTab()
		if tab == nil || tab.state.review == nil || tab.state.reviewRunning {
			return false
		}
		for _, input := range tab.state.review.reviewInputs {
			if input.Path == "nested/deep/new.go" && input.New == "package example\n" {
				return true
			}
		}
		return false
	})
	tt.Frame()
	tab := a.activeDiffTab()
	if shot := os.Getenv("MANA_SCM_TREE_SHOT"); shot != "" {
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
	a.changePreference(func(p *settings.Prefs) { p.ScmTree = false })
	tt.Frame()
	if a.activeDiffTab() != tab || f.scm.tree || a.settings.Prefs.ScmTree {
		t.Fatal("view toggle lost comparison or preference")
	}
}

func findSCMDirKey(g *scmState, path string, group scmGroup) string {
	for _, row := range g.visibleRows() {
		if row.dir == path && row.group == group {
			return row.key
		}
	}
	return ""
}

func TestSCMTreeGroupsAndRemoteNamespace(t *testing.T) {
	for _, root := range []string{t.TempDir(), remote.Path("example", "/repo")} {
		path := filepath.Join(root, "a", "b", "file.go")
		g := &scmState{root: root, tree: true}
		for _, group := range []scmGroup{groupStaged, groupChanges} {
			g.rows = append(g.rows, scmRow{header: true, group: group, key: groupNames[group]}, scmRow{entry: git.Entry{Path: path}, group: group, key: scmEntryKey(group, path)})
		}
		rows := g.visibleRows()
		if len(rows) != 6 || rows[1].dir != filepath.Dir(path) || rows[2].entry.Path != path {
			t.Fatal("bad tree", rows)
		}
		g.selected = 5
		g.closedDirs = map[string]bool{rows[1].key: true}
		g.dirsGen++
		rows = g.visibleRows()
		if len(rows) != 5 || rows[4].entry.Path != path || rows[4].group != groupChanges {
			t.Fatal("folder collapse leaked across groups", rows)
		}
		g.selected = 4
		key := g.selectedKey()
		g.setTree(false)
		if g.selectedKey() != key || len(g.visibleRows()) != 4 {
			t.Fatal("view toggle lost selection")
		}
		g.setTree(true)
		if len(g.visibleRows()) != 5 {
			t.Fatal("view toggle lost folder state")
		}
	}
}

func TestSCMTreeRemoteFolderUI(t *testing.T) {
	root := sshtest.Start(t).Dir
	scmFixture(t, root)
	path := filepath.Join(root, "remote", "deep", "new.go")
	if err := vfs.MkdirAll(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	if _, err := vfs.WriteFile(path, []byte("remote tree\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	a.changePreference(func(p *settings.Prefs) { p.ScmTree = true })
	tt.Frame()
	folder := "Toggle SCM folder Untracked: " + filepath.Dir(path)
	if err := tt.Click(folder); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return f.scm.closedDirs[findSCMDirKey(f.scm, filepath.Dir(path), groupUntracked)] })
	if err := tt.Click(folder); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return !f.scm.closedDirs[findSCMDirKey(f.scm, filepath.Dir(path), groupUntracked)] })
	if err := tt.Click("Untracked: remote/deep/new.go"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool {
		tab := a.activeDiffTab()
		if tab == nil || tab.state.review == nil || tab.state.reviewRunning {
			return false
		}
		for _, input := range tab.state.review.reviewInputs {
			if input.Path == "remote/deep/new.go" && input.New == "remote tree\n" {
				return true
			}
		}
		return false
	})
}
