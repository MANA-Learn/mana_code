// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Sidebar layout/splitter adapted from Mayoi view.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; existing guarded tree unchanged.
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"path/filepath"
	"slices"
)

func (a *application) fileSidebarContents(c *ui.Context, f *fileWorkspace) {
	if f.loose {
		ui.Column(c).Padding(12).Gap(8).Children(func() {
			ui.Text(c, a.tr("No folder opened")).Bold()
			ui.Text(c, a.tr("Files keep their own paths. Open a folder to browse or search a project.")).TextColor(muted)
			ui.Button(c, a.tr("Open folder…")).OnClick(a.openProject)
		})
		return
	}
	if f.copyProgress != nil && f.copyRemote {
		ui.Button(c, a.tr("Cancel file transfer")).OnClick(func() {
			if f.copyProgress != nil {
				f.copyProgress.Cancel()
			}
		})
	}
	if f.downloaded != "" {
		ui.Button(c, a.tr("Reveal downloaded file")).Tooltip(f.downloaded).OnClick(func() {
			mygo.Shell.ShowItemInFolder(f.downloaded)
		})
	}
	if a.showSearch {
		a.searchView(c, f)
	} else {
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Background(panel).Padding(6).Children(func() {
			children := func(path string) []string {
				kids := f.tree.Children(path)
				if kids != nil && f.outline.Open.Has(path) {
					f.tree.Load(path)
				}
				return kids
			}
			clicked := ""
			enterEditor := false
			f.outline.List.Selected = &f.treeRow
			outline := ui.Outline(c, &f.outline, f.tree.Children(f.root), children, func(path string) {
				row := ui.Row(c).Height(24).Grow(1).AlignItems(ui.Center)
				if !f.tree.IsDir(path) {
					a.dragWorkspaceFile(row.Label(a.tr("Drag file ")+f.tree.Rel(path)), fileDrag{workspace: f, path: path})
				} else {
					row = row.Label(a.tr("Copy files into ") + f.tree.Rel(path))
				}
				if row.FileDragOver() {
					row.Background(accent.Alpha(.16))
				}
				if paths := row.DroppedFiles(); paths != nil {
					sources, into := slices.Clone(paths), path
					if !f.tree.IsDir(path) {
						into = filepath.Dir(path)
					}
					a.post(func() { a.copyPathsInto(f, sources, into) })
				}
				if row.Clicked() {
					clicked = path
				}
				if row.DoubleClicked() && !f.tree.IsDir(path) {
					clicked, enterEditor = path, true
				}
				row.Children(func() { ui.Text(c, filepath.Base(path)).SingleLine().FontSize(12) })
				row.ContextMenu(func(m *ui.Menu) { a.fileMenu(m, f, path) })
			}).Grow(1).Label(a.tr("Files tree"))
			outline.ContextMenu(func(m *ui.Menu) {
				if a.busy {
					return
				}
				for _, action := range []string{"New file", "New folder"} {
					if m.Item(a.tr(action)).Chosen() {
						a.askFileAction(f, action, "")
					}
				}
				if m.Item(a.tr("Paste")).Disabled(len(a.clipboardSources()) == 0).Chosen() {
					a.copyPathsInto(f, a.clipboardSources(), f.root)
				}
				if remote.Is(f.root) && m.Item(a.tr("Upload…")).Disabled(!sshOnline(f.root)).Chosen() {
					a.askRemoteTransfer(f, f.root, false)
				}
			})
			if paths := outline.DroppedFiles(); paths != nil {
				sources := slices.Clone(paths)
				a.post(func() { a.copyPathsInto(f, sources, f.root) })
			}
			a.takeKeys(outline, placeExplorer)
			if f.revealPath != "" {
				for i := range f.outline.Rows() {
					if f.outline.Item(i) == f.revealPath {
						f.treeRow = i
						f.revealPath = ""
						f.outline.List.ScrollIntoView(i)
						break
					}
				}
			}
			if f.focusTree && f.outline.List.Focus(c) {
				f.focusTree = false
			}
			if outline.Submitted() && f.treeRow >= 0 && f.treeRow < f.outline.Rows() {
				path := f.outline.Item(f.treeRow)
				if !f.tree.IsDir(path) {
					clicked, enterEditor = path, true
				}
			}
			if clicked != "" {
				for i := range f.outline.Rows() {
					if f.outline.Item(i) == clicked {
						f.treeRow = i
						break
					}
				}
				if f.tree.IsDir(clicked) {
					if f.outline.Open.Has(clicked) {
						f.outline.Open.Remove(clicked)
					} else {
						f.outline.Open.Add(clicked)
						f.tree.Load(clicked)
					}
				} else {
					a.openFileRoot(f, clicked, "", !enterEditor)
				}
			}
		})
	}

}
