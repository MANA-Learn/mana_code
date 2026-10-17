// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Sidebar layout/splitter adapted from Mayoi view.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; existing guarded tree unchanged.
package main

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
)

func (a *application) fileSidebarContents(c *ui.Context, f *fileWorkspace) {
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
			f.outline.List.Selected = &f.treeRow
			outline := ui.Outline(c, &f.outline, f.tree.Children(f.root), children, func(path string) {
				row := ui.Row(c).Height(24).Grow(1).AlignItems(ui.Center)
				if row.Clicked() {
					clicked = path
				}
				row.Children(func() { ui.Text(c, filepath.Base(path)).SingleLine().FontSize(12) })
				row.ContextMenu(func(m *ui.Menu) { a.fileMenu(m, f, path) })
			}).Grow(1).Label("Files tree")
			a.takeKeys(outline, placeExplorer)
			if f.focusTree && f.outline.List.Focus(c) {
				f.focusTree = false
			}
			if outline.Submitted() && f.treeRow >= 0 && f.treeRow < f.outline.Rows() {
				path := f.outline.Item(f.treeRow)
				if !f.tree.IsDir(path) {
					clicked = path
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
					a.openFile(f, clicked)
				}
			}
		})
	}

}
