// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi tabs.go tabMenu/columnLockMenu and columns.go closeOthers/
// closeTabs at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA queues dirty
// confirmations within the original workspace and preserves moved views.
package main

import (
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	md "mana/internal/mayoi/markdown"
	"mana/internal/mayoi/remote"
)

func (t columnTab) path() string {
	if t.doc != nil {
		return t.doc.Path()
	}
	if t.image != nil {
		return t.image.path
	}
	return ""
}
func (t columnTab) tooltip() string {
	if path := t.path(); path != "" {
		return path
	}
	if t.doc != nil {
		return t.doc.Name()
	}
	if t.term != nil {
		return t.term.data.Name + "\n" + t.term.data.Dir
	}
	if t.diff != nil {
		return t.diff.name()
	}
	return ""
}

func (a *application) postTabAction(f *fileWorkspace, tab columnTab, show bool, fn func(*fileColumn)) {
	a.post(func() {
		if f.closed || a.fileRoot() != f.root {
			return
		}
		col, _ := f.locateMixedTab(tab)
		if col == nil {
			return
		}
		if show {
			a.activateMixedTab(f, col, tab)
		}
		fn(col)
	})
}

func (a *application) tabColumnMenu(m *ui.Menu, f *fileWorkspace, col *fileColumn) {
	label := "Lock Column"
	if col.locked {
		label = "Unlock Column"
	}
	if m.Item(a.tr(label)).Chosen() {
		a.post(func() {
			if !f.closed && a.fileRoot() == f.root && slices.Contains(f.columns, col) {
				a.toggleColumnLock(f, col)
			}
		})
	}
}

func (a *application) mixedTabMenu(m *ui.Menu, f *fileWorkspace, col *fileColumn, tab columnTab) {
	action := func(show bool, fn func(*fileColumn)) { a.postTabAction(f, tab, show, fn) }
	if col.transient == tab && m.Item(a.tr("Keep Open")).Chosen() {
		action(false, func(owner *fileColumn) { a.keepPreviewTab(f, owner, tab) })
	}
	if m.Item(a.tr("Close")).Chosen() {
		action(false, func(owner *fileColumn) { a.closeMixedTab(f, owner, tab) })
	}
	if m.Item(a.tr("Close Others")).Disabled(len(col.orderedTabs()) < 2 || a.busy || f.pendingClose != nil).Chosen() {
		action(false, func(owner *fileColumn) { a.closeOtherTabs(f, owner, tab) })
	}
	if m.Item(a.tr("Close All")).Disabled(a.busy || f.pendingClose != nil).Chosen() {
		action(false, func(owner *fileColumn) { a.startTabClose(f, owner) })
	}
	m.Separator()
	a.tabColumnMenu(m, f, col)
	if m.Item(a.tr("Split Right")).Disabled(a.busy || len(f.columns) >= 8).Chosen() {
		action(true, func(*fileColumn) { a.splitFileRight() })
	}
	at := slices.Index(f.columns, col)
	if m.Item(a.tr("Move to Next Column")).Disabled(a.busy || at+1 == len(f.columns) && (tab.doc != nil || len(f.columns) >= 8)).Chosen() {
		action(true, func(*fileColumn) { a.moveFileTab(1) })
	}
	if m.Item(a.tr("Move to Previous Column")).Disabled(a.busy || at <= 0).Chosen() {
		action(true, func(*fileColumn) { a.moveFileTab(-1) })
	}
	if tab.term != nil {
		if m.Item(a.tr("Move to Locked Right Column")).Disabled(a.busy).Chosen() {
			action(true, func(*fileColumn) { a.moveTerminalToLockedRight() })
		}
		if m.Item(a.tr("Move to Panel")).Disabled(a.busy).Chosen() {
			action(false, func(*fileColumn) { a.terminalToPanel(f, tab.term) })
		}
		return
	}
	m.Separator()
	if tab.doc != nil && (md.IsMarkdown(tab.doc.Path()) || isSVG(tab.doc.Path())) {
		label := "Show Preview"
		if preview := f.previews[tab.doc]; preview != nil && preview.enabled {
			label = "Show Source"
		}
		if preview := f.svg[tab.doc]; preview != nil && preview.enabled {
			label = "Show Source"
		}
		if m.Item(a.tr(label)).Chosen() {
			action(true, func(*fileColumn) { a.runCommand("view.togglePreview") })
		}
	}
	if tab.doc != nil || tab.image != nil {
		if m.Item(a.tr("Open Changes")).Disabled(a.busy || tab.doc != nil && tab.doc.Untitled()).Chosen() {
			action(true, func(*fileColumn) { a.openChanges() })
		}
	}
	path := tab.path()
	if tab.diff != nil && m.Item(a.tr("Open File")).Disabled(a.busy).Chosen() {
		action(true, func(*fileColumn) { a.openChanges() })
	}
	if m.Item(a.tr("Reveal in Explorer")).Disabled(path == "").Chosen() {
		action(false, func(*fileColumn) { a.revealTabFile(f, tab.path()) })
	}
	if m.Item(a.tr("Reveal in file manager")).Disabled(path == "" || remote.Is(path)).Chosen() {
		action(false, func(*fileColumn) { mygo.Shell.ShowItemInFolder(tab.path()) })
	}
	if m.Item(a.tr("Copy Path")).Disabled(path == "").Chosen() {
		action(false, func(*fileColumn) {
			p := tab.path()
			if _, raw, ok := remote.Split(p); ok {
				p = raw
			}
			a.services.WriteClipboard(p)
		})
	}
}

func (a *application) closeOtherTabs(f *fileWorkspace, col *fileColumn, keep columnTab) {
	if f.closed || a.fileRoot() != f.root || a.busy || f.pendingClose != nil || !slices.Contains(col.orderedTabs(), keep) {
		return
	}
	var tabs []columnTab
	for _, tab := range slices.Clone(col.orderedTabs()) {
		if tab != keep {
			tabs = append(tabs, tab)
		}
	}
	a.activateMixedTab(f, col, keep)
	f.tabClose = &tabCloseBatch{col: col, tabs: tabs, others: true}
	a.advanceTabClose(f)
}

type tabCloseBatch struct {
	col                 *fileColumn
	tabs                []columnTab
	waiting             *editor.Document
	others, autoWaiting bool
	failures            uint64
}

// A successful Save resolves the original close intent only for its still-
// owned view. Do this in the visible workspace, not in a background IO reply.
func (a *application) finishPendingTabClose(f *fileWorkspace) {
	p := f.pendingClose
	if p == nil || f.closed || a.fileRoot() != f.root || p.Saving || p.Dirty() {
		return
	}
	col, _ := f.locateMixedTab(columnTab{doc: p})
	if col == nil {
		f.pendingClose = nil
		return
	}
	if batch := f.tabClose; batch != nil && batch.waiting == p && col != batch.col {
		f.pendingClose = nil
		return
	}
	a.closeMixedTab(f, col, columnTab{doc: p})
}

func (a *application) startTabClose(f *fileWorkspace, col *fileColumn) {
	if f.closed || a.fileRoot() != f.root || a.busy || f.pendingClose != nil || !slices.Contains(f.columns, col) {
		return
	}
	f.tabClose = &tabCloseBatch{col: col, tabs: slices.Clone(col.orderedTabs())}
	a.advanceTabClose(f)
}

func (a *application) advanceTabClose(f *fileWorkspace) {
	batch := f.tabClose
	if batch == nil || f.closed || a.fileRoot() != f.root {
		return
	}
	if p := batch.waiting; p != nil {
		owner, _ := f.locateMixedTab(columnTab{doc: p})
		if owner == batch.col {
			if p.Saving {
				return
			}
			if batch.autoWaiting {
				if a.failures != batch.failures || p.Dirty() {
					f.tabClose = nil
					return
				}
			} else {
				if f.pendingClose != p {
					f.tabClose = nil
					return
				} // user cancelled
				if p.Dirty() {
					return
				}
				f.pendingClose = nil
			}
		} else if f.pendingClose == p {
			f.pendingClose = nil
		}
		batch.waiting = nil
		batch.autoWaiting = false
	}
	for len(batch.tabs) > 0 {
		tab := batch.tabs[len(batch.tabs)-1]
		owner, _ := f.locateMixedTab(tab)
		if owner != batch.col {
			batch.tabs = batch.tabs[:len(batch.tabs)-1]
			continue
		}
		if tab.doc != nil && tab.doc.Dirty() && f.viewCount(tab.doc) <= 1 {
			if !tab.doc.Untitled() && a.settings != nil && a.settings.AutoSave && !tab.doc.Conflict && !tab.doc.Missing && sshOnline(tab.doc.Root) {
				batch.failures = a.failures
				a.saveFile(f, tab.doc)
				if !tab.doc.Saving {
					f.tabClose = nil
					return
				}
				batch.waiting, batch.autoWaiting = tab.doc, true
				return
			}
			if batch.others {
				batch.tabs = batch.tabs[:len(batch.tabs)-1]
				continue
			}
			a.activateMixedTab(f, owner, tab)
		}
		a.closeMixedTab(f, owner, tab)
		if f.pendingClose != nil {
			batch.waiting = f.pendingClose
			return
		}
		if slices.Contains(owner.orderedTabs(), tab) {
			f.tabClose = nil
			return
		} // locked/save in progress
		batch.tabs = batch.tabs[:len(batch.tabs)-1]
	}
	f.tabClose = nil
}

// Adapted from fixed Mayoi sidebar.go revealInTree: selection waits for the
// asynchronous tree to list the item rather than opening or editing its file.
func (a *application) revealTabFile(f *fileWorkspace, path string) {
	if f.closed || a.fileRoot() != f.root || !pathWithin(f.root, path) {
		return
	}
	a.showFileSidebar(f)
	a.showSearch = false
	f.revealPath = path
	for dir := filepath.Dir(path); dir != f.root && pathWithin(f.root, dir); dir = filepath.Dir(dir) {
		f.outline.Open.Add(dir)
		f.tree.Load(dir)
	}
	f.tree.Load(f.root)
}
