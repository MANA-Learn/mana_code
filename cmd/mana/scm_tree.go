// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/scm.go
// treeRows/toggleDir. Retains MANA entry identities and immutable worker rows.
package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"mana/internal/mayoi/remote"
)

type scmDir struct {
	name, path string
	dirs       []*scmDir
	files      []scmRow
}

func scmTreeRows(rows []scmRow, group scmGroup, entries []scmRow, root string, closed map[string]bool) []scmRow {
	root = filepath.Clean(root)
	top := &scmDir{path: root}
	at := map[string]*scmDir{root: top}
	var dirOf func(string) *scmDir
	dirOf = func(path string) *scmDir {
		if d, ok := at[path]; ok {
			return d
		}
		if rel, err := filepath.Rel(root, path); err == nil && rel == "." {
			return top
		}
		parent := dirOf(filepath.Dir(path))
		d := &scmDir{name: filepath.Base(path), path: path}
		parent.dirs = append(parent.dirs, d)
		at[path] = d
		return d
	}
	for _, row := range entries {
		dir := filepath.Dir(row.entry.Path)
		rel, err := filepath.Rel(root, dir)
		within := err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
		if remote.Is(root) {
			within = remote.Within(root, dir)
		}
		if !within {
			dir = root
		}
		d := dirOf(dir)
		d.files = append(d.files, row)
	}
	var add func(*scmDir, int)
	add = func(d *scmDir, depth int) {
		slices.SortFunc(d.dirs, func(x, y *scmDir) int { return strings.Compare(x.name, y.name) })
		for _, sub := range d.dirs {
			name := sub.name
			for len(sub.dirs) == 1 && len(sub.files) == 0 {
				sub = sub.dirs[0]
				name += "/" + sub.name
			}
			key := fmt.Sprintf("%d:dir:%s", group, sub.path)
			rows = append(rows, scmRow{group: group, dir: sub.path, label: name, depth: depth, key: key})
			if !closed[key] {
				add(sub, depth+1)
			}
		}
		for _, row := range d.files {
			row.depth = depth
			rows = append(rows, row)
		}
	}
	add(top, 0)
	return rows
}

func (g *scmState) selectedKey() string {
	rows := g.visibleRows()
	if g.selected >= 0 && g.selected < len(rows) {
		return rows[g.selected].key
	}
	return ""
}
func (g *scmState) selectKey(key string) {
	g.selected = slices.IndexFunc(g.visibleRows(), func(row scmRow) bool { return !row.header && row.key == key })
}
func (g *scmState) setTree(tree bool) {
	if g.tree == tree {
		return
	}
	key := g.selectedKey()
	g.tree = tree
	g.selectKey(key)
}
func (a *application) toggleSCMDir(f *fileWorkspace, row scmRow) {
	if f.closed || row.dir == "" {
		return
	}
	g := f.sourceControl()
	key := g.selectedKey()
	if g.closedDirs == nil {
		g.closedDirs = map[string]bool{}
	}
	if g.closedDirs[row.key] {
		delete(g.closedDirs, row.key)
	} else {
		g.closedDirs[row.key] = true
	}
	g.dirsGen++
	g.selectKey(key)
}
