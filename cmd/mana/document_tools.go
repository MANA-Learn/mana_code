// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff view.go previewButton/
// crumbs and tabs.go trailing column actions, adapted to existing MANA
// document actions, guarded prompts and per-column ownership.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	md "mana/internal/mayoi/markdown"
)

func (a *application) documentToolbarActions(c *ui.Context, f *fileWorkspace, col *fileColumn, d *editor.Document) {
	act := func(fn func()) {
		a.postTabAction(f, columnTab{doc: d}, true, func(*fileColumn) { fn() })
	}
	actNow := func(fn func()) {
		if f.closed || a.fileRoot() != f.root || d.ViewClosed() {
			return
		}
		if col != nil {
			a.activateMixedTab(f, col, columnTab{doc: d})
		}
		fn()
	}
	ui.MenuButton(c, "⋯", func(m *ui.Menu) {
		if m.Item(a.tr("Undo")).Chosen() {
			act(func() { d.Undo(); d.Focus() })
		}
		if m.Item(a.tr("Redo")).Chosen() {
			act(func() { d.Redo(); d.Focus() })
		}
		if m.Item(a.tr("Find")).Chosen() {
			act(func() { a.openFind(false) })
		}
		if m.Item(a.tr("Replace")).Chosen() {
			act(func() { a.openFind(true) })
		}
		if m.Item(a.tr("Comment")).Chosen() {
			act(a.addReviewComment)
		}
		m.Separator()
		if m.Item(a.tr("Vim mode")).Checked(a.vimEnabled).Disabled(a.busy).Chosen() {
			act(func() { a.vimEnabled = !a.vimEnabled; a.saveEditorPreferences(); d.Focus() })
		}
		if m.Item(a.tr("Toggle Word Wrap")).Chosen() {
			act(func() { a.runCommand("view.wordWrapTab") })
		}
		if m.Item(a.tr("Save As…")).Disabled(a.busy || d.Saving).Chosen() {
			act(func() { a.askDocumentSaveAs(f, d) })
		}
		if md.IsMarkdown(d.Path()) && a.markdownState(f, d).enabled && m.Item(a.tr("Refresh preview")).Chosen() {
			act(func() { a.markdownState(f, d).cancel() })
		}
	}).Label(a.tr("Editor actions")).Tooltip(a.tr("Editor actions · undo, Vim, wrap and Save As")).Height(24).Padding(0, 6)
	width := float32(0)
	if col != nil {
		width = col.body.Bounds(c).W
	}
	if width >= 300 {
		a.iconButton(c, iconSearch, a.tr("Find")).OnClick(func() { actNow(func() { a.openFind(false) }) })
		a.iconButton(c, iconComment, a.tr("Comment")).OnClick(func() { actNow(a.addReviewComment) })
		a.iconButton(c, iconReplace, a.tr("Replace")).OnClick(func() { actNow(func() { a.openFind(true) }) })
	}
	if md.IsMarkdown(d.Path()) || isSVG(d.Path()) {
		label := "Markdown preview"
		enabled := false
		if isSVG(d.Path()) {
			label, enabled = "SVG preview", a.svgState(f, d).enabled
		} else {
			enabled = a.markdownState(f, d).enabled
		}
		preview := a.iconButton(c, iconPreview, label).OnClick(func() {
			if isSVG(d.Path()) {
				s := a.svgState(f, d)
				s.enabled = !s.enabled
				s.cancel()
			} else {
				m := a.markdownState(f, d)
				m.enabled = !m.enabled
				m.cancel()
			}
			d.Focus()
			a.scheduleFileLayout(f)
		})
		if enabled {
			preview.Background(accent.Alpha(.15))
		}
	}
	ui.Button(c, a.tr("Save")).Height(24).FontSize(11).Padding(0, 6).Disabled(d.Saving || d.Conflict).OnClick(func() { a.saveFile(f, d) })
}
