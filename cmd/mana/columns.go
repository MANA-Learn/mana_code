// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Text column/tab activation and splitRight adapted from Mayoi columns.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA retains one owned file
// buffer per workspace and shares its guarded IO state across views.
package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

type fileColumn struct {
	transient      columnTab
	previewPending *previewOpen
	order          []columnTab
	stripTabs      []columnTab
	id             int
	tabs           []*editor.Document
	active         *editor.Document
	weight         float32
	body           ui.Handle
	locked         bool
	terminal       *sessionView
	terminals      []*sessionView
	terminalActive bool
	terminalView   ui.Handle
	diffs          []*diffTab
	diff           *diffTab
	diffActive     bool
	images         []*imageTab
	image          *imageTab
	revealed       columnTab
	filesOver      bool
	fileZones      bool
}

func (f *fileWorkspace) containsDocument(d *editor.Document) bool {
	return d != nil && slices.Contains(f.docs, d.Primary())
}

func (f *fileWorkspace) currentColumn() *fileColumn {
	if len(f.columns) == 0 {
		return nil
	}
	f.column = min(max(f.column, 0), len(f.columns)-1)
	return f.columns[f.column]
}

func (a *application) activateColumn(f *fileWorkspace, col *fileColumn, focus bool) {
	i := slices.Index(f.columns, col)
	if i < 0 {
		return
	}
	changed := f.column != i || f.active != col.active || focus
	f.activeImage = col.image
	f.column, f.active = i, col.active
	if col.terminalActive {
		a.keyTerm = col.terminal
	}
	if !col.locked {
		f.fileColumn = col
	}
	if changed {
		a.scheduleFileLayout(f)
	}
	if focus {
		if !col.terminalActive {
			f.focusTerminal = false
			f.focusTerminalTarget = nil
		}
		f.columnFocus = true
		for _, c := range f.columns {
			c.terminalView.CancelFocus()
			c.body.CancelFocus()
			for _, d := range c.tabs {
				d.ClearFocus()
			}
		}
		if col.terminalActive && col.terminal != nil && col.terminal.term != nil {
			col.terminalView.Focus()
		} else if col.image != nil {
			col.image.focus = true
		} else if col.active != nil && !col.diffActive {
			col.active.Focus()
		} else {
			col.body.Focus()
		}
	}
}

// showDocument opens the canonical buffer in the current column, reusing a
// view already there and forking only when another column owns that view.
func (a *application) showDocument(f *fileWorkspace, d *editor.Document) *editor.Document {
	return a.showDocumentIn(f, f.currentColumn(), d, true)
}

func (a *application) showDocumentIn(f *fileWorkspace, col *fileColumn, d *editor.Document, focus bool) *editor.Document {
	a.layoutState(f).failed = false
	if focus {
		f.activeImage = nil
	}
	if col == nil {
		col = a.fileOpenColumn(f)
	}
	if col == nil {
		f.nextColumn++
		col = &fileColumn{id: f.nextColumn, weight: 1, tabs: slices.Clone(f.docs), active: f.active}
		f.columns = []*fileColumn{col}
		f.column = 0
		f.fileColumn = col
	}
	insertAt := slices.Index(col.orderedTabs(), col.activeTab()) + 1
	col.terminalActive, col.diffActive = false, false
	col.image = nil
	for _, v := range col.tabs {
		if v.SameBuffer(d) {
			a.bindLayoutView(f, v)
			col.active = v
			a.scheduleFileLayout(f)
			if focus {
				a.activateColumn(f, col, true)
			}
			return v
		}
	}
	shown := d
	owned := d.ViewClosed()
	for _, c := range f.columns {
		if slices.Contains(c.tabs, d) {
			owned = true
		}
	}
	if owned {
		shown = d.Fork()
	}
	if shown == nil {
		return nil
	}
	col.tabs = append(col.tabs, shown)
	col.placeTab(columnTab{doc: shown}, insertAt)
	a.bindLayoutView(f, shown)
	col.active = shown
	a.scheduleFileLayout(f)
	if focus {
		a.activateColumn(f, col, true)
	}
	return shown
}

func (a *application) splitFileRight() {
	if s := a.activeTerminalTab(); s != nil {
		a.splitTerminalRight(a.fileSpace(), s)
		return
	}
	if v := a.activeImage(); v != nil {
		a.splitImageRight(a.fileSpace(), v)
		return
	}
	if tab := a.activeDiffTab(); tab != nil {
		f := a.fileSpace()
		if f.closed || a.busy {
			return
		}
		if len(f.columns) >= 8 {
			a.reportError("At most eight columns can be open")
			return
		}
		from := f.currentColumn()
		from.weight /= 2
		f.nextColumn++
		col := &fileColumn{id: f.nextColumn, weight: from.weight}
		f.columns = slices.Insert(f.columns, f.column+1, col)
		copy := a.addDiffTab(f, col, tab.state.choice, tab.viewState(f))
		a.showDiffTab(f, col, copy)
		return
	}
	f, d := a.activeDocument()
	if f == nil || d == nil || a.busy || a.scmReviewVisible() || a.tabTerminal {
		return
	}
	if len(f.columns) >= 8 {
		a.reportError("At most eight text columns can be open")
		return
	}
	if len(f.columns) == 0 {
		f.nextColumn++
		f.columns = []*fileColumn{{id: f.nextColumn, tabs: slices.Clone(f.docs), active: d, weight: 1}}
		f.column = 0
		for _, view := range f.docs {
			a.bindLayoutView(f, view)
		}
	}
	from := f.currentColumn()
	copy := d.Fork()
	if copy == nil {
		return
	}
	f.nextColumn++
	a.bindLayoutView(f, copy)
	from.weight /= 2
	col := &fileColumn{id: f.nextColumn, tabs: []*editor.Document{copy}, active: copy, weight: from.weight}
	f.columns = slices.Insert(f.columns, f.column+1, col)
	a.activateColumn(f, col, true)
}

func (a *application) focusFileColumn(by int) {
	if f := a.fileSpace(); f != nil && len(f.columns) > 0 {
		col := f.columns[(f.column+by+len(f.columns))%len(f.columns)]
		a.activateColumn(f, col, true)
	}
}

func (f *fileWorkspace) viewCount(d *editor.Document) int {
	count := 0
	for _, c := range f.columns {
		for _, v := range c.tabs {
			if v.SameBuffer(d) {
				count++
			}
		}
	}
	return count
}

func (a *application) releaseColumnView(f *fileWorkspace, col *fileColumn, d *editor.Document) {
	if col.transient.doc == d {
		col.transient = columnTab{}
	}
	if col.revealed.doc == d {
		col.revealed = columnTab{}
	}
	defer a.scheduleFileLayout(f)
	previous := f.currentColumn()
	a.closeViewState(f, d)
	col.tabs = slices.DeleteFunc(col.tabs, func(v *editor.Document) bool { return v == d })
	d.CloseView()
	if col.active == d {
		col.active = nil
		if len(col.tabs) > 0 {
			col.active = col.tabs[len(col.tabs)-1]
		} else if col.terminal != nil {
			col.terminalActive = true
		} else if col.diff != nil {
			col.diffActive = true
		}
	}
	if len(col.tabs) == 0 && len(col.images) == 0 && col.terminal == nil && len(col.diffs) == 0 && !col.locked && !slices.ContainsFunc(f.columns, func(c *fileColumn) bool { return c != col && c.locked }) {
		f.columns = slices.DeleteFunc(f.columns, func(c *fileColumn) bool { return c == col })
	}
	if len(f.columns) > 0 {
		if slices.Contains(f.columns, previous) {
			a.activateColumn(f, previous, true)
		} else {
			a.activateColumn(f, f.currentColumn(), true)
		}
	} else {
		f.active = nil
	}
}

func (a *application) moveFileTab(by int) {
	f := a.fileSpace()
	if f == nil || f.closed {
		return
	}
	from := f.currentColumn()
	if from == nil {
		return
	}
	tab := from.activeTab()
	at := f.column + by
	if at < 0 || at > len(f.columns) {
		return
	}
	if at == len(f.columns) {
		if tab.doc != nil || len(f.columns) >= 8 {
			return
		}
		f.nextColumn++
		from.weight /= 2
		f.columns = append(f.columns, &fileColumn{id: f.nextColumn, weight: from.weight})
	}
	to := f.columns[at]
	a.dropMixedTab(f, to, tab, len(to.orderedTabs()))
}
func (a *application) closeViewState(f *fileWorkspace, d *editor.Document) {
	if m := f.previews[d]; m != nil {
		m.cancel()
		delete(f.previews, d)
	}
	if s := f.svg[d]; s != nil {
		s.cancel()
		delete(f.svg, d)
	}
	if s := f.find[d]; s != nil {
		s.open = false
		s.generation++
		delete(f.find, d)
	}
}

func cancelBufferPreviews(f *fileWorkspace, d *editor.Document) {
	for view, m := range f.previews {
		if view.SameBuffer(d) {
			m.cancel()
		}
	}
	for view, s := range f.svg {
		if view.SameBuffer(d) {
			s.cancel()
		}
	}
}

func (a *application) fileColumnsView(c *ui.Context, f *fileWorkspace) {
	a.finishPendingTabClose(f)
	a.advanceTabClose(f)
	a.beginFileLayout(f)
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		a.fileLayoutBanner(c, f)
		if len(f.columns) == 0 {
			a.editorColumnView(c, f, nil)
			return
		}
		if !f.columnFocus {
			for _, col := range f.columns {
				if col.body.FocusWithin(c) {
					a.activateColumn(f, col, false)
					break
				}
			}
		}
		ui.Row(c).Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			for i, col := range f.columns {
				box := ui.Column(c.Key(col.id)).Bind(&col.body).Basis(0).Grow(col.weight).MinWidth(0).MinHeight(0).Clip().Label(fmt.Sprintf(a.tr("Editor column %d"), col.id))
				over := a.takeColumnFiles(box, f, col)
				col.filesOver = col.filesOver || over
				if col.diffActive || col.active == nil || col.terminalActive && col.terminal != nil && col.terminal.term == nil {
					box = box.Focusable()
				}
				if col == f.currentColumn() {
					box.BorderWidth(1, 0, 0, 0).BorderColor(accent.Alpha(0.5))
				}
				box.Children(func() {
					a.editorColumnView(c, f, col)
					a.mixedDropZones(c, f, col)
					if col == f.currentColumn() && (col.diffActive && col.body.FocusWithin(c) || col.terminalActive && col.terminalView.Focused(c) || !col.terminalActive && !col.diffActive && col.active != nil && col.active.Focused(c) || (col.active == nil || col.terminalActive && col.terminal != nil && col.terminal.term == nil) && col.body.Focused(c)) {
						f.columnFocus = false
					}
					if i+1 < len(f.columns) {
						next := f.columns[i+1]
						h := ui.Box(c).Absolute().Top(0).Bottom(0).Right(0).Width(5).Cursor(ui.CursorResizeEW).Label(a.tr("Resize editor columns"))
						if h.Hovered() || h.Dragging() {
							h.Background(accent.Alpha(0.35))
						}
						dx, _, held := h.Dragged()
						if held && dx != 0 {
							left, right := col.body.Bounds(c).W, next.body.Bounds(c).W
							if left+right > 160 {
								sum := col.weight + next.weight
								col.weight = sum * min(max(left+dx, 80), left+right-80) / (left + right)
								next.weight = sum - col.weight
								a.scheduleFileLayout(f)
							}
						}
					}
				})
			}
		})
	})
}
