// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/scm.go
// selectScmRow, scmActionEntries, scmView keyboard selection and stale-key pruning.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
)

func scmBatchAvailable(status *git.Status, unstage bool) bool {
	if status == nil {
		return false
	}
	for _, entry := range status.Entries {
		if unstage && (entry.Staged() || entry.Conflicted()) {
			return true
		}
		if !unstage && (entry.Unstaged() || entry.Untracked() || entry.Conflicted()) {
			return true
		}
	}
	return false
}

// Follow a file's current group when its old row disappears after staging.
func refreshedSCMChoice(choice scmChoice, rows []scmRow) scmChoice {
	if choice.entry == nil || choice.commit != nil || choice.all {
		return choice
	}
	var fallback *scmRow
	for i := range rows {
		row := &rows[i]
		if row.header || row.more || row.commit != nil || row.entry.Path != choice.entry.Path {
			continue
		}
		if fallback == nil || row.key == choice.key {
			fallback = row
		}
		if row.key == choice.key {
			break
		}
	}
	if fallback == nil {
		return scmChoice{}
	}
	entry := fallback.entry
	return scmChoice{entry: &entry, group: fallback.group, key: fallback.key}
}

func (r scmRow) file() bool {
	return !r.header && !r.more && r.commit == nil && r.dir == "" && r.entry.Path != ""
}

// Called only when the cached visible projection changes, never per frame.
func (g *scmState) pruneSCMSelection() {
	if g.selection.Len() == 0 {
		return
	}
	visible := make(map[string]bool, len(g.filtered))
	for _, row := range g.filtered {
		if row.file() {
			visible[row.key] = true
		}
	}
	for key := range g.selection.All() {
		if !visible[key] {
			g.selection.Remove(key)
		}
	}
	if !visible[g.anchor] {
		g.anchor = ""
	}
}

func (g *scmState) selectSCMRow(i int, mods ui.Modifiers) {
	rows := g.visibleRows()
	if i < 0 || i >= len(rows) || !rows[i].file() {
		return
	}
	r := rows[i]
	anchor := -1
	for j, row := range rows {
		if row.key == g.anchor && row.file() {
			anchor = j
			break
		}
	}
	switch {
	case mods&ui.Shift != 0 && anchor >= 0:
		g.selection.Clear()
		for j := min(anchor, i); j <= max(anchor, i); j++ {
			if rows[j].file() {
				g.selection.Add(rows[j].key)
			}
		}
	case mods&(ui.Cmd|ui.Ctrl) != 0:
		if g.selection.Has(r.key) {
			g.selection.Remove(r.key)
		} else {
			g.selection.Add(r.key)
		}
		g.anchor = r.key
	default:
		g.selection.Clear()
		g.selection.Add(r.key)
		g.anchor = r.key
	}
	g.selected = i
}

func (g *scmState) scmSelectionKeys(list ui.Element, rows []scmRow) {
	if list.Changed() {
		if g.selected >= 0 && g.selected < len(rows) && rows[g.selected].file() {
			g.selectSCMRow(g.selected, 0)
		} else {
			g.selection.Clear()
			g.anchor = ""
		}
	}
	for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		if !list.Shortcut(ui.Shift, key) {
			continue
		}
		step, start := 1, g.selected+1
		switch key {
		case ui.KeyUp:
			step, start = -1, g.selected-1
		case ui.KeyHome:
			start = 0
		case ui.KeyEnd:
			step, start = -1, len(rows)-1
		}
		for i := start; i >= 0 && i < len(rows); i += step {
			if rows[i].file() {
				g.selectSCMRow(i, ui.Shift)
				g.list.ScrollIntoView(i)
				break
			}
		}
	}
	if list.Shortcut(ui.Cmd, ui.KeyA) || list.Shortcut(ui.Ctrl, ui.KeyA) {
		if g.selected < 0 || g.selected >= len(rows) || !rows[g.selected].file() {
			for i, row := range rows {
				if row.file() {
					g.selected, g.anchor = i, row.key
					break
				}
			}
		}
		for _, row := range rows {
			if row.file() {
				g.selection.Add(row.key)
			}
		}
	}
}

func (g *scmState) scmActionEntries(r scmRow) []git.Entry {
	rows := g.visibleRows()
	if !g.selection.Has(r.key) {
		return []git.Entry{r.entry}
	}
	var entries []git.Entry
	for _, row := range rows {
		if row.file() && g.selection.Has(row.key) && (row.group == groupStaged) == (r.group == groupStaged) {
			entries = append(entries, row.entry)
		}
	}
	return entries
}

func (a *application) scmSelectionMenu(m *ui.Menu, f *fileWorkspace, row scmRow) {
	if m.Item(a.tr("Open Changes")).Chosen() {
		a.post(func() { a.chooseSCMRow(f, row, true) })
	}
	if m.Item(a.tr(scmOpenPathLabel(row.entry))).Disabled(a.busy || f.closed || row.entry.Letter() == 'D' && row.group != groupStaged).Chosen() {
		a.post(func() { a.openSCMEntryPath(f, row.entry) })
	}
	label := "Stage Changes"
	if row.group == groupStaged {
		label = "Unstage Changes"
	}
	if m.Item(a.tr(label)).Disabled(!a.sourceIndexAllowed(f)).Chosen() {
		a.post(func() { a.runSCMRowIndex(f, row) })
	}
	if row.group != groupStaged && row.group != groupMerge && !row.entry.Submodule() {
		if m.Item(a.tr("Discard Changes…")).Disabled(!a.sourceIndexAllowed(f)).Chosen() {
			a.post(func() { a.prepareSCMDiscardRows(f, row) })
		}
	}
}

func (a *application) runSCMRowIndex(f *fileWorkspace, row scmRow) {
	if f.closed || !row.file() {
		return
	}
	g := f.sourceControl()
	entry := row.entry
	g.choice = scmChoice{entry: &entry, key: row.key, group: row.group}
	a.runSourceIndex(f, row.group == groupStaged, false, false)
}

// The status snapshot is immutable. Cache only button presentation; actions
// continue to read current Git state and enforce the existing write guards.
func (g *scmState) batchAvailable(unstage bool) bool {
	if g.batchStatus != g.status {
		g.batchStatus = g.status
		g.batchStage = scmBatchAvailable(g.status, false)
		g.batchUnstage = scmBatchAvailable(g.status, true)
	}
	if unstage {
		return g.batchUnstage
	}
	return g.batchStage
}
