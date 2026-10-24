// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Editor/tab shell adapted from Mayoi columns.go/editor.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, using existing MANA guards.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	md "mana/internal/mayoi/markdown"
	"runtime"
	"slices"
)

func (a *application) documentView(c *ui.Context, d *editor.Document) {
	d.ShowFrame(a.frame)
	d.View(c)
}

func (a *application) editorColumnView(c *ui.Context, f *fileWorkspace, col *fileColumn) {
	editorPane := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
	if col == nil && len(f.columns) == 0 {
		a.takeColumnFiles(editorPane, f, nil)
		a.takeWorkspaceFileDrop(editorPane, f, nil, 0, 0, false)
	}
	if col == nil && len(f.columns) == 0 && f.activeImage == nil && a.tabDraggingTerminal && f.layout != nil && f.layout.loaded && !f.layout.restoring && !f.layout.failed {
		editorPane.Label(a.tr("Drop tab into column"))
		if _, over := ui.DragOver[tabDrag](editorPane); over {
			editorPane.Background(accent.Alpha(.14)).Border(1, accent)
		}
		if it, ok := ui.Drop[tabDrag](editorPane); ok && it.workspace == f && it.tab.term != nil {
			a.post(func() {
				if f.closed || a.fileSpace() != f || len(f.columns) != 0 || f.activeImage != nil || f.layout.restoring || f.layout.failed || !a.validTabDrop(f, it.tab) {
					return
				}
				f.nextColumn++
				to := &fileColumn{id: f.nextColumn, weight: 1}
				f.columns = append(f.columns, to)
				a.dropMixedTab(f, to, it.tab, 0)
			})
		}
	}
	editorPane.Children(func() {
		tabs, selected := f.docs, f.active
		if col != nil {
			tabs, selected = col.tabs, col.active
		}
		if col != nil {
			a.mixedTabStrip(c, f, col)
		} else {
			ui.ScrollHorizontal(c).Height(34).Children(func() {
				ui.Row(c).Gap(5).Children(func() {
					for _, d := range tabs {
						label := d.Name()
						if d.Dirty() {
							label = "● " + label
						}
						if d == selected && f.activeImage == nil {
							label = "▸ " + label
						}
						ui.Button(c.Key(d.Key()), label).OnClick(func() { a.showDocument(f, d); d.Focus(); a.checkDisk(f, d, false) })
						ui.Button(c.Key(d.Key()+":close"), "×").OnClick(func() { a.closeFile(f, d) })
					}
					a.imageTabs(c, f)
				})
			})
		}
		if p := f.pendingClose; p != nil && (col == nil || slices.Contains(col.tabs, p)) {
			ui.Row(c).Gap(8).Background(panel).Padding(8).Children(func() {
				ui.Text(c, a.tr("Unsaved: ")+p.Name()).Grow(1).TextColor(amber)
				ui.Button(c, a.tr("Save")).Disabled(p.Saving).OnClick(func() { a.saveFile(f, p) })
				ui.Button(c, a.tr("Discard buffer")).Disabled(p.Saving).OnClick(func() { a.rememberClosedFile(f, p); a.discardFile(f, p) })
				ui.Button(c, a.tr("Cancel")).OnClick(func() {
					a.cancelCommandMacro()
					f.pendingClose = nil
					f.tabClose = nil
					if f.activeImage != nil {
						f.activeImage.focus = true
					} else if col != nil {
						a.activateColumn(f, col, true)
					} else if f.active != nil {
						f.active.Focus()
					}
				})
			})
		}
		if col != nil && col.diffActive && col.diff != nil {
			a.diffColumnView(c, f, col.diff)
			return
		}
		if col != nil && col.terminalActive && col.terminal != nil {
			a.terminalColumnView(c, f, col)
			return
		}
		if col != nil && col.image != nil {
			a.imageView(c, f, col.image)
			return
		}
		if col == nil && f.activeImage != nil {
			a.imageView(c, f, f.activeImage)
			return
		}
		d := selected
		if d == nil {
			ui.Text(c, a.tr("Choose a file, or press Ctrl/⌘ P.")).TextColor(muted)
			return
		}
		tools := ui.Row(c.Key("document-tools")).Label(a.tr("Document toolbar")).Height(24).Gap(4).AlignItems(ui.Center)
		if (col == nil || col == f.currentColumn()) && (a.defaultOverlay(tools, "file.save", ui.Cmd, ui.KeyS) || a.defaultOverlay(tools, "file.save", ui.Ctrl, ui.KeyS)) {
			a.saveFile(f, d)
		}
		tools.Children(func() {
			name := d.Name()
			if !d.Untitled() {
				name = f.tree.Rel(d.Path())
				if layoutRelative(f.root, d.Path()) == "" {
					name = d.Path()
				}
			}
			a.documentBreadcrumbs(c, f, col, d, name)
			a.documentToolbarActions(c, f, col, d)
		})
		if d.Conflict {
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, a.tr("Changed or removed on disk. Your buffer is preserved.")).Grow(1).TextColor(amber)
				ui.Button(c, a.tr("Reload disk (discard edits)")).Disabled(d.Saving || f.checking[d]).OnClick(func() { a.checkDisk(f, d, true) })
			})
		}
		d.SetReadOnly(a.hunkBusyRoot == f.root || a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path()))
		d.SetVim(a.vimEnabled)
		d.SetWrapGeneration(a.settings.WrapGen)
		d.Configure(a.settings.Prefs, a.pal)
		a.editorReviewHints(f, d)
		a.bindBlame(f, d)
		a.bindEditorChanges(f, d)
		d.SetKeyRouting(a.keys.documentInput, a.keys.blocked)
		if !a.defaultKeyDisabled("edit.find", ui.Cmd, ui.KeyF) && (runtime.GOOS == "darwin" || !d.VimOwnsControlKeys()) && editorPane.Shortcut(ui.Cmd, ui.KeyF) {
			a.openFind(false)
		}
		if runtime.GOOS != "darwin" && !a.defaultKeyDisabled("edit.replace", ui.Cmd, ui.KeyH) && editorPane.Shortcut(ui.Cmd, ui.KeyH) || runtime.GOOS == "darwin" && !a.defaultKeyDisabled("edit.replace", ui.Cmd|ui.Alt, ui.KeyF) && editorPane.Shortcut(ui.Cmd|ui.Alt, ui.KeyF) {
			a.openFind(true)
		}
		if !a.defaultKeyDisabled("edit.findNext", 0, ui.KeyF3) && editorPane.Shortcut(0, ui.KeyF3) {
			a.stepFind(f, d, f.finder(d), 1)
		}
		if !a.defaultKeyDisabled("edit.findPrev", ui.Shift, ui.KeyF3) && editorPane.Shortcut(ui.Shift, ui.KeyF3) {
			a.stepFind(f, d, f.finder(d), -1)
		}
		if runtime.GOOS == "darwin" && !a.defaultKeyDisabled("edit.findNext", ui.Cmd, ui.KeyG) && editorPane.Shortcut(ui.Cmd, ui.KeyG) {
			a.stepFind(f, d, f.finder(d), 1)
		}
		if runtime.GOOS == "darwin" && !a.defaultKeyDisabled("edit.findPrev", ui.Cmd|ui.Shift, ui.KeyG) && editorPane.Shortcut(ui.Cmd|ui.Shift, ui.KeyG) {
			a.stepFind(f, d, f.finder(d), -1)
		}
		a.findView(c, f, d)
		m := f.previews[d]
		if s := f.svg[d]; s != nil && s.enabled && isSVG(d.Path()) {
			ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				ui.Column(c).Basis(0).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() { a.documentView(c, d) })
				a.svgView(c, f, d, s)
			})
		} else if m != nil && m.enabled && md.IsMarkdown(d.Path()) {
			ui.Row(c).Grow(1).MinHeight(0).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() { a.documentView(c, d) })
				a.markdownView(c, f, d, m)
			})
		} else {
			a.documentView(c, d)
		}
		if d.Focused(c) {
			a.keys.focus = placeEditor
		}
	})
}
