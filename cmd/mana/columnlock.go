// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// fileColumn/toggleColumnLock adapted from Mayoi columnlock.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. File writes keep MANA guards.
package main

import "slices"

// Implicit opens avoid a locked reference column; explicit tab selection and
// moving tabs still target it. Locking does not make its buffer read-only.
func (a *application) fileOpenColumn(f *fileWorkspace) *fileColumn {
	col := f.currentColumn()
	if col == nil {
		return nil
	}
	if !col.locked {
		f.fileColumn = col
		return col
	}
	if f.fileColumn != nil && !f.fileColumn.locked && slices.Contains(f.columns, f.fileColumn) {
		return f.fileColumn
	}
	for i := f.column - 1; i >= 0; i-- {
		if !f.columns[i].locked {
			f.fileColumn = f.columns[i]
			return f.fileColumn
		}
	}
	for _, c := range f.columns {
		if !c.locked {
			f.fileColumn = c
			return c
		}
	}
	if len(f.columns) >= 8 {
		// A saved layout can contain all locked columns. Keep a usable workspace
		// within the existing eight-column limit.
		f.columns[0].locked = false
		f.fileColumn = f.columns[0]
	} else {
		f.nextColumn++
		first := f.columns[0]
		first.weight /= 2
		f.fileColumn = &fileColumn{id: f.nextColumn, weight: first.weight}
		f.columns = slices.Insert(f.columns, 0, f.fileColumn)
		f.column++ // preserve keyboard focus in the original column
	}
	a.scheduleFileLayout(f)
	return f.fileColumn
}

func (a *application) toggleColumnLock(f *fileWorkspace, col *fileColumn) {
	if f == nil || col == nil || !slices.Contains(f.columns, col) {
		return
	}
	if !col.locked && len(f.columns) >= 8 && !slices.ContainsFunc(f.columns, func(c *fileColumn) bool { return c != col && !c.locked }) {
		a.reportError("Keep one working column available (eight-column limit)")
		return
	}
	col.locked = !col.locked
	if col.locked {
		if f.fileColumn == col {
			f.fileColumn = nil
		}
		a.fileOpenColumn(f)
	} else if len(col.tabs) == 0 && len(col.images) == 0 && col.terminal == nil && len(col.diffs) == 0 && len(f.columns) > 1 {
		previous := f.currentColumn()
		f.columns = slices.DeleteFunc(f.columns, func(c *fileColumn) bool { return c == col })
		if slices.Contains(f.columns, previous) {
			a.activateColumn(f, previous, false)
		} else {
			a.activateColumn(f, f.currentColumn(), true)
		}
	}
	a.scheduleFileLayout(f)
}

func (a *application) toggleActiveColumnLock() {
	f := a.fileSpace()
	if f == nil {
		return
	}
	if len(f.columns) == 0 && len(f.docs) > 0 {
		f.nextColumn++
		f.columns = []*fileColumn{{id: f.nextColumn, tabs: slices.Clone(f.docs), active: f.active, weight: 1}}
	}
	a.toggleColumnLock(f, f.currentColumn())
}
