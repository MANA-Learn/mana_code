// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi scm.go scmRows/scmHeader and the Space staging action.
// MANA keeps immutable worker rows, caching the visible projection per refresh.
package main

import "slices"

func (g *scmState) visibleRows() []scmRow {
	var source *scmRow
	if len(g.rows) > 0 {
		source = &g.rows[0]
	}
	if g.filtered != nil && g.filterSource == source && g.filterLen == len(g.rows) && g.filterGroups == g.collapsed && g.filterTree == g.tree && g.filterDirs == g.dirsGen {
		return g.filtered
	}
	g.filterSource, g.filterLen, g.filterGroups = source, len(g.rows), g.collapsed
	g.filterTree, g.filterDirs = g.tree, g.dirsGen
	if !g.tree && g.collapsed == ([groupCount]bool{}) {
		g.filtered = g.rows
		if g.filtered == nil {
			g.filtered = []scmRow{}
		}
		g.pruneSCMSelection()
		return g.filtered
	}
	g.filtered = make([]scmRow, 0, len(g.rows))
	for i := 0; i < len(g.rows); {
		row := g.rows[i]
		if g.tree && g.root != "" && !row.header && row.entry.Path != "" {
			end := i + 1
			for end < len(g.rows) && !g.rows[end].header && g.rows[end].group == row.group && g.rows[end].entry.Path != "" {
				end++
			}
			if !g.collapsed[row.group] {
				g.filtered = scmTreeRows(g.filtered, row.group, g.rows[i:end], g.root, g.closedDirs)
			}
			i = end
			continue
		}
		if row.header || row.group < 0 || row.group >= groupCount || !g.collapsed[row.group] {
			g.filtered = append(g.filtered, row)
		}
		i++
	}
	g.pruneSCMSelection()
	return g.filtered
}

func (a *application) toggleSCMGroup(f *fileWorkspace, group scmGroup) {
	if f.closed || group < 0 || group >= groupCount {
		return
	}
	g := f.sourceControl()
	rows, key := g.visibleRows(), ""
	if g.selected >= 0 && g.selected < len(rows) {
		key = rows[g.selected].key
	}
	g.collapsed[group] = !g.collapsed[group]
	g.selected = slices.IndexFunc(g.visibleRows(), func(row scmRow) bool { return !row.header && row.key == key })
}

func (a *application) toggleSelectedSCMStage(f *fileWorkspace) {
	g := f.sourceControl()
	rows := g.visibleRows()
	if g.selected < 0 || g.selected >= len(rows) {
		return
	}
	row := rows[g.selected]
	if row.header || row.more || row.commit != nil || row.entry.Path == "" {
		return
	}
	entry := row.entry
	g.choice = scmChoice{entry: &entry, key: row.key, group: row.group}
	a.runSourceIndex(f, row.group == groupStaged, false, false)
}
