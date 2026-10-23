// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi columns.go previewFile/previewIn/keepTab/keepEdited.
// MANA commits a preview only after guarded asynchronous reads succeed.
package main

import "slices"

type previewOpen struct {
	path string
	keep bool
}

func (a *application) previewListFocused() bool {
	focus := a.ensureKeys().focus
	return focus == placeExplorer || focus == placeSearchResults
}

func (a *application) beginPreviewOpen(col *fileColumn, path string, preview bool) *previewOpen {
	if col.previewPending != nil && col.previewPending.path == path {
		if !preview {
			col.previewPending.keep = true
		}
		return col.previewPending
	}
	col.previewPending = nil
	if preview {
		col.previewPending = &previewOpen{path: path}
	}
	return col.previewPending
}

func (a *application) keepPreviewTab(f *fileWorkspace, col *fileColumn, tab columnTab) {
	if col.transient == tab && tab != (columnTab{}) {
		col.transient = columnTab{}
		a.scheduleFileLayout(f)
	}
}

func (a *application) keepEditedPreviews(f *fileWorkspace) {
	for _, col := range f.columns {
		if d := col.transient.doc; d != nil && (d.Dirty() || d.Saving || f.pendingClose != nil || a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path())) {
			a.keepPreviewTab(f, col, col.transient)
		}
	}
}

func (a *application) finishPreviewOpen(f *fileWorkspace, col *fileColumn, tab columnTab, request *previewOpen) {
	if request == nil || request.keep {
		a.keepPreviewTab(f, col, tab)
		if request != nil && col.previewPending == request {
			col.previewPending = nil
		}
		return
	}
	if col.previewPending != request {
		return
	}
	col.previewPending = nil
	a.keepEditedPreviews(f)
	if tab.doc != nil && (tab.doc.Dirty() || tab.doc.Saving) {
		return
	}
	old := col.transient
	if old == tab {
		return
	}
	// Opening an already retained tab never turns it into a preview.
	col.transient = tab
	at := slices.Index(col.orderedTabs(), old)
	if old != (columnTab{}) && at >= 0 {
		switch {
		case old.doc != nil:
			if f.viewCount(old.doc) > 1 {
				a.releaseColumnView(f, col, old.doc)
			} else {
				a.discardFile(f, old.doc)
			}
		case old.image != nil:
			a.closeImage(f, old.image)
		case old.diff != nil:
			old.diff.close()
			if col.diff == old.diff {
				col.diff, col.diffActive = nil, false
			}
			col.diffs = slices.DeleteFunc(col.diffs, func(t *diffTab) bool { return t == old.diff })
			f.diffTabs = slices.DeleteFunc(f.diffTabs, func(t *diffTab) bool { return t == old.diff })
		}
		col.placeTab(tab, at)
		col.selectTab(tab)
	}
	a.scheduleFileLayout(f)
}
