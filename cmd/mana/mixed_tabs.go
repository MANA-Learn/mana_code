// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Unified tab order/drop/activation adapts Mayoi columns.go colTab/moveTab,
// tabs.go tabStrip and view.go dropInColumn at the UPSTREAM.md pin. Ownership
// remains in MANA's guarded document, terminal and diff collections.
package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

type columnTab struct {
	doc   *editor.Document
	term  *sessionView
	diff  *diffTab
	image *imageTab
}

func (col *fileColumn) orderedTabs() []columnTab {
	if col == nil {
		return nil
	}
	terms := columnTerminals(col)
	if len(col.order) == len(col.tabs)+len(terms)+len(col.diffs)+len(col.images) {
		d, t, v, im := 0, 0, 0, 0
		valid := true
		for _, tab := range col.order {
			switch {
			case tab.image != nil:
				if im >= len(col.images) || col.images[im] != tab.image {
					valid = false
				}
				im++
			case tab.doc != nil:
				if d >= len(col.tabs) || col.tabs[d] != tab.doc {
					valid = false
				}
				d++
			case tab.term != nil:
				if t >= len(terms) || terms[t] != tab.term {
					valid = false
				}
				t++
			case tab.diff != nil:
				if v >= len(col.diffs) || col.diffs[v] != tab.diff {
					valid = false
				}
				v++
			default:
				valid = false
			}
			if !valid {
				break
			}
		}
		if valid && d == len(col.tabs) && t == len(terms) && v == len(col.diffs) && im == len(col.images) {
			return col.order
		}
	}
	available := make(map[columnTab]bool, len(col.tabs)+len(col.terminals)+len(col.diffs))
	var members []columnTab
	for _, d := range col.tabs {
		members = append(members, columnTab{doc: d})
	}
	for _, s := range terms {
		members = append(members, columnTab{term: s})
	}
	for _, d := range col.diffs {
		members = append(members, columnTab{diff: d})
	}
	for _, v := range col.images {
		members = append(members, columnTab{image: v})
	}
	for _, t := range members {
		available[t] = true
	}
	previous := col.order
	order := previous[:0]
	for _, t := range previous {
		if available[t] {
			order = append(order, t)
			delete(available, t)
		}
	}
	for _, t := range members {
		if available[t] {
			order = append(order, t)
			delete(available, t)
		}
	}
	col.order = order
	if len(order) < len(previous) {
		clear(previous[len(order):])
	}
	col.syncTabGroups()
	return order
}

func (col *fileColumn) activeTab() columnTab {
	if col.image != nil {
		return columnTab{image: col.image}
	}
	if col.diffActive {
		return columnTab{diff: col.diff}
	}
	if col.terminalActive {
		return columnTab{term: col.terminal}
	}
	return columnTab{doc: col.active}
}

func (col *fileColumn) selectTab(tab columnTab) {
	col.image = tab.image
	col.diffActive, col.terminalActive = tab.diff != nil, tab.term != nil
	if tab.doc != nil {
		col.active = tab.doc
	}
	if tab.term != nil {
		col.terminal = tab.term
	}
	if tab.diff != nil {
		col.diff = tab.diff
	}
}

func (col *fileColumn) placeTab(tab columnTab, at int) {
	order := slices.DeleteFunc(col.orderedTabs(), func(t columnTab) bool { return t == tab })
	col.order = slices.Insert(order, min(max(at, 0), len(order)), tab)
	// Keep legacy ownership views in their relative order too.
	col.syncTabGroups()
}

func (col *fileColumn) syncTabGroups() {
	col.tabs, col.terminals, col.diffs = col.tabs[:0], col.terminals[:0], col.diffs[:0]
	col.images = col.images[:0]
	for _, t := range col.order {
		if t.image != nil {
			col.images = append(col.images, t.image)
		}
		if t.doc != nil {
			col.tabs = append(col.tabs, t.doc)
		}
		if t.term != nil {
			col.terminals = append(col.terminals, t.term)
		}
		if t.diff != nil {
			col.diffs = append(col.diffs, t.diff)
		}
	}
}

func (col *fileColumn) insertAfterActive(tab columnTab) {
	at := slices.Index(col.orderedTabs(), col.activeTab())
	if at < 0 {
		at = len(col.order) - 1
	}
	col.placeTab(tab, at+1)
}

func (a *application) activateMixedTab(f *fileWorkspace, col *fileColumn, tab columnTab) {
	keepSCM := a.scmVisible && f.scm != nil && f.scm.editor
	if keepSCM {
		f.scm.focusList = false
	}
	defer func() {
		if keepSCM {
			a.scmVisible = true
		}
	}()
	if !slices.Contains(col.orderedTabs(), tab) {
		return
	}
	col.previewPending = nil
	switch {
	case tab.image != nil:
		a.selectImage(f, tab.image)
	case tab.doc != nil:
		a.activateColumn(f, col, false)
		shown := a.showDocument(f, tab.doc)
		shown.Focus()
		a.checkDisk(f, shown, false)
	case tab.term != nil:
		col.image = nil
		col.terminal, col.terminalActive, col.diffActive = tab.term, true, false
		a.activateColumn(f, col, true)
	case tab.diff != nil:
		a.showDiffTab(f, col, tab.diff)
	}
}

func (a *application) closeMixedTab(f *fileWorkspace, col *fileColumn, tab columnTab) {
	if f == nil || f.closed || !slices.Contains(f.columns, col) {
		return
	}
	at := slices.Index(col.orderedTabs(), tab)
	if at < 0 {
		return
	}
	previous, active := f.currentColumn(), col.activeTab() == tab
	switch {
	case tab.image != nil:
		a.closeImageTab(f, tab.image)
	case tab.doc != nil:
		a.closeFile(f, tab.doc)
	case tab.term != nil:
		a.closeShellTab(f, tab.term)
	case tab.diff != nil:
		a.closeDiffTab(f, tab.diff)
	}
	if slices.Contains(col.orderedTabs(), tab) {
		return
	} // dirty-buffer confirmation
	if active && slices.Contains(f.columns, col) {
		tabs := col.orderedTabs()
		if len(tabs) > 0 {
			col.selectTab(tabs[min(at, len(tabs)-1)])
		}
	}
	if previous != col && slices.Contains(f.columns, previous) {
		a.activateColumn(f, previous, true)
	} else if slices.Contains(f.columns, col) {
		a.activateColumn(f, col, true)
	}
}

type tabDrag struct {
	workspace *fileWorkspace
	tab       columnTab
	file      *fileDrag
}

func (f *fileWorkspace) locateMixedTab(tab columnTab) (*fileColumn, int) {
	for _, col := range f.columns {
		if i := slices.Index(col.orderedTabs(), tab); i >= 0 {
			return col, i
		}
	}
	return nil, -1
}

func (a *application) validTabDrop(f *fileWorkspace, tab columnTab) bool {
	if f == nil || f.closed || a.fileSpace() != f {
		return false
	}
	if tab.doc != nil && tab.doc.ViewClosed() || tab.diff != nil && tab.diff.closed {
		return false
	}
	if tab.image != nil && !slices.Contains(f.images, tab.image) {
		return false
	}
	if tab.term != nil && (tab.term.data == nil || !a.knownTerminal(tab.term) || tab.term.data.Dir != f.root) {
		return false
	}
	if from, _ := f.locateMixedTab(tab); from != nil {
		return true
	}
	return tab.doc == nil && tab.diff == nil && tab.image == nil && tab.term != nil && a.knownTerminal(tab.term) && tab.term.data.Dir == f.root && terminalColumn(f, tab.term) == nil
}

func (a *application) dropMixedTab(f *fileWorkspace, to *fileColumn, tab columnTab, at int) {
	if !a.validTabDrop(f, tab) || !slices.Contains(f.columns, to) {
		return
	}
	from, old := f.locateMixedTab(tab)
	if from == nil {
		if a.validTabDrop(f, tab) {
			a.terminalToColumn(f, tab.term, to)
			to.placeTab(tab, at)
			a.scheduleFileLayout(f)
		}
		return
	}
	if from != to {
		a.keepPreviewTab(f, from, tab)
	}
	wasActive := from.activeTab() == tab
	if from == to {
		if at > old {
			at--
		}
		to.placeTab(tab, at)
		a.activateMixedTab(f, to, tab)
		a.scheduleFileLayout(f)
		return
	}
	for _, existing := range to.orderedTabs() {
		same := tab.doc != nil && existing.doc != nil && tab.doc.SameBuffer(existing.doc) || tab.diff != nil && existing.diff != nil && tab.diff.state.choice.key == existing.diff.state.choice.key || tab.image != nil && existing.image != nil && tab.image.path == existing.image.path
		if same {
			if tab.doc != nil {
				a.releaseColumnView(f, from, tab.doc)
			} else if tab.image != nil {
				a.closeImage(f, tab.image)
			} else {
				tab.diff.close()
				from.diffs = slices.DeleteFunc(from.diffs, func(t *diffTab) bool { return t == tab.diff })
				f.diffTabs = slices.DeleteFunc(f.diffTabs, func(t *diffTab) bool { return t == tab.diff })
				if from.diff == tab.diff {
					from.diff, from.diffActive = nil, false
				}
				f.pruneDiffColumn(from)
			}
			if wasActive {
				tabs := from.orderedTabs()
				if len(tabs) > 0 {
					from.selectTab(tabs[min(old, len(tabs)-1)])
				}
			}
			a.activateMixedTab(f, to, existing)
			return
		}
	}
	switch {
	case tab.image != nil:
		from.images = slices.DeleteFunc(from.images, func(v *imageTab) bool { return v == tab.image })
		if from.image == tab.image {
			from.image = nil
		}
		to.images = append(to.images, tab.image)
	case tab.doc != nil:
		from.tabs = slices.DeleteFunc(from.tabs, func(d *editor.Document) bool { return d == tab.doc })
		if from.active == tab.doc {
			from.active = nil
			if len(from.tabs) > 0 {
				from.active = from.tabs[len(from.tabs)-1]
			}
		}
		to.tabs = append(to.tabs, tab.doc)
	case tab.term != nil:
		a.terminalToColumn(f, tab.term, to)
	case tab.diff != nil:
		from.diffs = slices.DeleteFunc(from.diffs, func(t *diffTab) bool { return t == tab.diff })
		if from.diff == tab.diff {
			from.diff, from.diffActive = nil, false
		}
		to.diffs = append(to.diffs, tab.diff)
	}
	to.placeTab(tab, at)
	if wasActive {
		tabs := from.orderedTabs()
		if len(tabs) > 0 {
			from.selectTab(tabs[min(old, len(tabs)-1)])
		}
	}
	f.pruneDiffColumn(from)
	a.activateMixedTab(f, to, tab)
	a.scheduleFileLayout(f)
}

const columnTabStripHeight = 35

func (a *application) mixedTabStrip(c *ui.Context, f *fileWorkspace, col *fileColumn) {
	if col.activeTab() == (columnTab{}) {
		col.revealed = columnTab{}
	}
	drop := func(e ui.Element, before *columnTab) {
		at := len(col.orderedTabs())
		if before != nil {
			if i := slices.Index(col.order, *before); i >= 0 {
				at = i
			}
		}
		a.takeWorkspaceFileDrop(e, f, col, at, 0, false)
		if paths := e.DroppedFiles(); paths != nil {
			paths = slices.Clone(paths)
			a.post(func() {
				at := len(col.orderedTabs())
				if before != nil {
					if i := slices.Index(col.order, *before); i >= 0 {
						at = i
					}
				}
				a.openFileBatch(f, paths, col, at, 0, true)
			})
		}
		if dragged, ok := ui.Drop[tabDrag](e); ok && dragged.workspace == f && dragged.file == nil {
			a.post(func() {
				at := len(col.orderedTabs())
				if before != nil {
					if i := slices.Index(col.order, *before); i >= 0 {
						at = i
					}
				}
				a.dropMixedTab(f, col, dragged.tab, at)
			})
		}
	}
	ui.Row(c.Key("column-tab-bar")).Label(a.tr("Column tab bar")).Height(columnTabStripHeight).AlignItems(ui.Center).ContextMenu(func(m *ui.Menu) { a.tabColumnMenu(m, f, col) }).Children(func() {
		strip := ui.ScrollHorizontal(c.Key("tabs")).Grow(1).MinWidth(0).Height(columnTabStripHeight).Label(a.tr("Editor tabs")).ContextMenu(func(m *ui.Menu) { a.tabColumnMenu(m, f, col) })
		drop(strip, nil)
		strip.Children(func() {
			ui.Row(c).Gap(5).Children(func() {
				previous := col.stripTabs
				col.stripTabs = append(previous[:0], col.orderedTabs()...)
				if len(col.stripTabs) < len(previous) {
					clear(previous[len(col.stripTabs):])
				}
				for _, tab := range col.stripTabs {
					label, key, closeLabel := "", "", ""
					switch {
					case tab.image != nil:
						label, key = filepath.Base(tab.image.path), tab.image.path+":image"
						closeLabel = "Close image " + label
					case tab.doc != nil:
						label, key = tab.doc.Name(), tab.doc.Key()
						if tab.doc.Dirty() {
							label = "● " + label
						}
					case tab.term != nil:
						label, key = "Terminal · "+tab.term.data.Name, "terminal:"+tab.term.data.ID
						closeLabel = "Close terminal " + tab.term.data.Name
						if tab.term.attention > 0 {
							label = "● " + label
						}
					case tab.diff != nil:
						label, key = tab.diff.name(), fmt.Sprintf("diff:%d", tab.diff.id)
						closeLabel = "Close diff " + tab.diff.name()
					}
					if tab == col.activeTab() {
						label = "▸ " + label
					}
					button := ui.Button(c.Key(key), label).Drag(tabDrag{workspace: f, tab: tab}).OnClick(func() { a.activateMixedTab(f, col, tab) })
					if col.transient == tab {
						button.Italic()
					}
					if button.DoubleClicked() {
						a.keepPreviewTab(f, col, tab)
					}
					button.Tooltip(tab.tooltip()).ContextMenu(func(m *ui.Menu) { a.mixedTabMenu(m, f, col, tab) })
					if tab == col.activeTab() && col.revealed != tab {
						button.ScrollIntoView()
						col.revealed = tab
					}
					if button.Dragging() {
						a.tabDragNow = true
						if tab.term != nil {
							a.tabDragTerminalNow = true
						}
					}
					drop(button, &tab)
					if _, over := ui.DragOver[tabDrag](button); over {
						button.BorderWidth(0, 0, 0, 2).BorderColor(accent)
					}
					if tab.term != nil && tab.term.attention > 0 {
						button.TextColor(amber).Background(amber.Alpha(.12))
					}
					if tab.term == nil || tab.term.standalone {
						close := ui.Button(c.Key(key+":close"), "×").OnClick(func() {
							a.closeMixedTab(f, col, tab)
						})
						if closeLabel != "" {
							close.Label(closeLabel)
						}
					}
				}
			})
		})
		label := "Lock column"
		if col.locked {
			label = "Unlock column"
		}
		lock := a.iconButton(c, iconLock, label).OnClick(func() {
			a.post(func() {
				if !f.closed && a.fileRoot() == f.root && slices.Contains(f.columns, col) {
					a.toggleColumnLock(f, col)
				}
			})
		})
		if col.locked {
			lock.Background(accent.Alpha(.15))
		}
		a.iconButton(c, iconColumns, a.tr("Split right")).Disabled(a.busy || len(f.columns) >= 8).OnClick(func() {
			a.post(func() {
				if !f.closed && a.fileRoot() == f.root && slices.Contains(f.columns, col) {
					a.activateColumn(f, col, true)
					a.splitFileRight()
				}
			})
		})
	})
}

func (a *application) mixedDropZones(c *ui.Context, f *fileWorkspace, col *fileColumn) {
	files := col.filesOver
	previousFiles := col.fileZones
	col.fileZones = files
	col.filesOver = false
	if !a.tabDragging && !files && !previousFiles {
		return
	}
	if previousFiles && !files {
		c.After(time.Millisecond)
	}
	w := col.body.Bounds(c).W
	side := min(w/4, 140)
	for _, zone := range []struct {
		label       string
		left, width float32
		by          int
	}{
		{"Drop tab in new left column", 0, side, -1},
		{"Drop tab into column", side, w - 2*side, 0},
		{"Drop tab in new right column", w - side, side, 1},
	} {
		z := ui.Box(c.Key(zone.label)).Label(zone.label).Absolute().Top(columnTabStripHeight).Bottom(0).Left(zone.left).Width(zone.width)
		a.takeWorkspaceFileDrop(z, f, col, slices.Index(col.orderedTabs(), col.activeTab())+1, zone.by, true)
		if files || previousFiles {
			if z.FileDragOver() {
				col.filesOver = true
				z.Background(accent.Alpha(.14)).Border(1, accent)
			}
			if paths := z.DroppedFiles(); paths != nil {
				a.queueColumnFileDrop(f, col, paths, slices.Index(col.orderedTabs(), col.activeTab())+1, zone.by)
			}
		}
		if _, over := ui.DragOver[tabDrag](z); over {
			z.Background(accent.Alpha(.14)).Border(1, accent)
		}
		if it, ok := ui.Drop[tabDrag](z); ok && it.workspace == f {
			a.post(func() {
				if f.closed || a.fileSpace() != f || !slices.Contains(f.columns, col) {
					return
				}
				if !a.validTabDrop(f, it.tab) {
					return
				}
				to := col
				if zone.by != 0 {
					if len(f.columns) >= 8 {
						a.reportError("At most eight columns can be open")
						return
					}
					if slices.Contains(col.orderedTabs(), it.tab) && len(col.order) == 1 {
						return
					}
					at := slices.Index(f.columns, col)
					if zone.by > 0 {
						at++
					}
					f.nextColumn++
					col.weight /= 2
					to = &fileColumn{id: f.nextColumn, weight: col.weight}
					f.columns = slices.Insert(f.columns, at, to)
				}
				a.dropMixedTab(f, to, it.tab, len(to.orderedTabs()))
			})
		}
	}
}
