// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi columns.go newFile and app.go saveDoc/saveActiveAs. MANA
// keeps in-memory buffers scoped to their workspace and serializes path
// prompts for Save All without writing drafts into session metadata.
package main

import (
	"fmt"
	"mana/internal/mayoi/editor"
)

type untitledSave struct {
	workspace *fileWorkspace
	doc       *editor.Document
}

func (a *application) newUntitledFile() {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy {
		return
	}
	a.cancelLayoutRestore(f)
	a.cancelReopen(f)
	a.closePreferences()
	a.nextUntitled++
	d := editor.NewUntitled(f.root, fmt.Sprintf("Untitled-%d", a.nextUntitled), func() { a.post(func() {}) })
	f.docs = append(f.docs, d)
	a.showFiles, a.scmVisible, a.tabTerminal = true, false, false
	a.showDocumentIn(f, a.fileOpenColumn(f), d, true)
	a.status = "New " + d.Name()
}

func (a *application) askDocumentSaveAs(f *fileWorkspace, d *editor.Document) {
	if f == nil || f.closed || d == nil || d.ViewClosed() || a.filePrompt != nil {
		return
	}
	a.askFileAction(f, "Save as", d.Path())
	if a.filePrompt != nil {
		a.filePrompt.doc = d
	}
}

func (a *application) queueUntitledSave(f *fileWorkspace, d *editor.Document) {
	for _, item := range a.untitledSaves {
		if item.workspace == f && item.doc.SameBuffer(d) {
			return
		}
	}
	a.untitledSaves = append(a.untitledSaves, untitledSave{f, d.Primary()})
	a.advanceUntitledSaves()
}

func (a *application) advanceUntitledSaves() {
	if a.filePrompt != nil || a.busy {
		return
	}
	for len(a.untitledSaves) > 0 {
		item := a.untitledSaves[0]
		f, d := item.workspace, item.doc
		if f.closed || !f.containsDocument(d) || !d.Untitled() {
			a.untitledSaves[0] = untitledSave{}
			a.untitledSaves = a.untitledSaves[1:]
			continue
		}
		if d.ViewClosed() {
			for _, col := range f.columns {
				for _, view := range col.tabs {
					if view.SameBuffer(d) && !view.ViewClosed() {
						d = view
						break
					}
				}
			}
		}
		if d.ViewClosed() {
			a.untitledSaves[0] = untitledSave{}
			a.untitledSaves = a.untitledSaves[1:]
			continue
		}
		a.askDocumentSaveAs(f, d)
		return
	}
}

func (a *application) cancelFileOperation() {
	a.cancelCommandMacro()
	if p := a.filePrompt; p != nil && p.action == "Save as" && p.doc != nil && p.doc.Untitled() {
		a.untitledSaves = nil
		if a.scopeClose != nil {
			a.scopeClose.saving = false
			a.scopeClose.message = "Saving cancelled; folders remain open."
		}
	}
	a.filePrompt = nil
}
