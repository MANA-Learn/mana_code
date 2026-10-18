// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Editor/tab shell adapted from Mayoi columns.go/editor.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, using existing MANA guards.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	md "mana/internal/mayoi/markdown"
	"path/filepath"
	"runtime"
	"slices"
)

func (a *application) documentView(c *ui.Context, d *editor.Document) {
	d.ShowFrame(a.frame)
	d.View(c)
}

func (a *application) editorColumnView(c *ui.Context, f *fileWorkspace, col *fileColumn) {
	editorPane := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Gap(6)
	editorPane.Children(func() {
		tabs, selected := f.docs, f.active
		if col != nil {
			tabs, selected = col.tabs, col.active
		}
		ui.ScrollHorizontal(c).Height(34).Children(func() {
			ui.Row(c).Gap(5).Children(func() {
				for _, d := range tabs {
					label := filepath.Base(d.Path())
					if d.Dirty() {
						label = "● " + label
					}
					if d == selected && f.activeImage == nil && (col == nil || !col.terminalActive) {
						label = "▸ " + label
					}
					ui.Button(c.Key(d.Path()), label).OnClick(func() {
						if col != nil {
							a.activateColumn(f, col, false)
						}
						shown := a.showDocument(f, d)
						shown.Focus()
						a.checkDisk(f, shown, false)
					})
					ui.Button(c.Key(d.Path()+":close"), "×").OnClick(func() { a.closeFile(f, d) })
				}
				for _, s := range columnTerminals(col) {
					label := "Terminal · " + s.data.Name
					if s.attention > 0 {
						label = "● " + label
					}
					if col.terminalActive && col.terminal == s {
						label = "▸ " + label
					}
					button := ui.Button(c.Key("terminal:"+s.data.ID), label).OnClick(func() { col.terminal = s; col.terminalActive = true; a.activateColumn(f, col, true) })
					if s.attention > 0 {
						button.TextColor(amber).Background(amber.Alpha(.12))
					}
					if s.standalone {
						ui.Button(c.Key("terminal-close:"+s.data.ID), "×").Label("Close terminal " + s.data.Name).OnClick(func() { a.closeShellTab(f, s) })
					}
				}
				if col == nil {
					a.imageTabs(c, f)
				}
			})
		})
		if p := f.pendingClose; p != nil && (col == nil || slices.Contains(col.tabs, p)) {
			ui.Row(c).Gap(8).Background(panel).Padding(8).Children(func() {
				ui.Text(c, "Unsaved: "+filepath.Base(p.Path())).Grow(1).TextColor(amber)
				ui.Button(c, "Save").Disabled(p.Saving).OnClick(func() { a.saveFile(f, p) })
				ui.Button(c, "Discard buffer").Disabled(p.Saving).OnClick(func() { a.rememberClosedFile(f, p); a.discardFile(f, p) })
				ui.Button(c, "Cancel").OnClick(func() {
					a.cancelCommandMacro()
					f.pendingClose = nil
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
		if col != nil && col.terminalActive && col.terminal != nil {
			a.terminalColumnView(c, f, col)
			return
		}
		if f.activeImage != nil {
			a.imageView(c, f, f.activeImage)
			return
		}
		d := selected
		if d == nil {
			ui.Text(c, "Choose a file, or press Ctrl/⌘ P.").TextColor(muted)
			return
		}
		tools := ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center)
		if (col == nil || col == f.currentColumn()) && (a.defaultOverlay(tools, "file.save", ui.Cmd, ui.KeyS) || a.defaultOverlay(tools, "file.save", ui.Ctrl, ui.KeyS)) {
			a.saveFile(f, d)
		}
		tools.Children(func() {
			ui.Text(c, f.tree.Rel(d.Path())).SingleLine().Grow(1).MinWidth(0).FontSize(11)
			ui.Checkbox(c, &a.vimEnabled, "Vim mode").Disabled(a.busy).OnClick(a.saveEditorPreferences)
			if md.IsMarkdown(d.Path()) {
				m := a.markdownState(f, d)
				ui.Checkbox(c, &m.enabled, "Markdown preview").OnClick(func() { m.cancel(); d.Focus(); a.scheduleFileLayout(f) })
				if m.enabled {
					ui.Button(c, "Refresh preview").OnClick(func() { m.cancel() })
				}
			}
			if isSVG(d.Path()) {
				s := a.svgState(f, d)
				ui.Checkbox(c, &s.enabled, "SVG preview").OnClick(func() { s.cancel(); d.Focus(); a.scheduleFileLayout(f) })
			}
			a.iconButton(c, iconUndo, "Undo").OnClick(func() { d.Undo(); d.Focus() })
			a.iconButton(c, iconSearch, "Find").OnClick(func() { a.openFind(false) })
			a.iconButton(c, iconComment, "Comment").OnClick(a.addReviewComment)
			a.iconButton(c, iconReplace, "Replace").OnClick(func() { a.openFind(true) })
			ui.Button(c, "Redo").OnClick(func() { d.Redo(); d.Focus() })
			ui.Button(c, "Save").Disabled(d.Saving || d.Conflict).OnClick(func() { a.saveFile(f, d) })
		})
		if d.Conflict {
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, "Changed or removed on disk. Your buffer is preserved.").Grow(1).TextColor(amber)
				ui.Button(c, "Reload disk (discard edits)").Disabled(d.Saving || f.checking[d]).OnClick(func() { a.checkDisk(f, d, true) })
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
		ui.Text(c, d.Status()+"  "+d.VimLabel()).FontSize(10).TextColor(muted)
	})
}
