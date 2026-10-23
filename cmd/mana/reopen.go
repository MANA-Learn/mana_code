// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// rememberClosed/reopenClosed/closedColumn adapted from Mayoi reopen.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA keeps workspace scope and
// asynchronous guarded reads. Closed history contains metadata, never text.
package main

import (
	"fmt"
	"path/filepath"
	"slices"

	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
	md "mana/internal/mayoi/markdown"
	"mana/internal/mayoi/settings"
)

const maxClosedTabs = 30

type closedFile struct {
	tab                  settings.Tab
	column, at, columnAt int
	weight               float32
	wrapGen              int
}

func keepClosed(f *fileWorkspace, c closedFile) {
	f.closedTabs = append(f.closedTabs, c)
	if len(f.closedTabs) > maxClosedTabs {
		f.closedTabs = slices.Delete(f.closedTabs, 0, len(f.closedTabs)-maxClosedTabs)
	}
}

func (a *application) rememberClosedFile(f *fileWorkspace, d *editor.Document) {
	if d == nil || d.ViewClosed() || d.Untitled() {
		return
	}
	a.ensureSettings()
	c := closedFile{tab: d.ViewState(), columnAt: -1, weight: 1, wrapGen: a.settings.WrapGen}
	c.tab.Wrap = d.WrapOverride(c.wrapGen)
	if layoutRelative(f.root, d.Path()) == "" {
		documentTabPath(f.root, d, &c.tab)
	}
	for i, col := range f.columns {
		if k := slices.Index(col.tabs, d); k >= 0 {
			c.column, c.columnAt, c.at, c.weight = col.id, i, slices.Index(col.orderedTabs(), columnTab{doc: d}), col.weight
			break
		}
	}
	if c.column == 0 {
		c.at = slices.Index(f.docs, d.Primary())
	}
	if s := f.svg[d]; s != nil && s.enabled {
		c.tab.Preview = true
	}
	if m := f.previews[d]; m != nil && m.enabled {
		c.tab.Preview = true
	}
	keepClosed(f, c)
}

func (a *application) closeImageTab(f *fileWorkspace, v *imageTab) {
	if !slices.Contains(f.images, v) {
		return
	}
	c := closedFile{tab: settings.Tab{File: v.path}, columnAt: -1, at: slices.Index(f.images, v), weight: 1}
	if layoutRelative(f.root, v.path) == "" {
		fileTabPath(f.root, v.path, v.readRoot != "", &c.tab)
	}
	if col, at := f.locateMixedTab(columnTab{image: v}); col != nil {
		c.column, c.columnAt, c.at, c.weight = col.id, slices.Index(f.columns, col), at, col.weight
	}
	keepClosed(f, c)
	a.closeImage(f, v)
}

func (a *application) cancelReopen(f *fileWorkspace) {
	if f.reopening != nil {
		if a.keys != nil && a.keys.chain != nil && a.keys.chain.root == f.root {
			a.cancelCommandMacro()
		}
		keepClosed(f, *f.reopening)
		f.reopening = nil
		f.reopenGeneration++
	}
}

func (a *application) reopenedColumn(f *fileWorkspace, c closedFile) *fileColumn {
	for _, col := range f.columns {
		if col.id == c.column {
			return col
		}
	}
	if c.column == 0 || len(f.columns) >= 8 {
		return a.fileOpenColumn(f)
	}
	f.nextColumn++
	col := &fileColumn{id: f.nextColumn, weight: c.weight}
	if col.weight <= 0 {
		col.weight = 1
	}
	at := min(max(c.columnAt, 0), len(f.columns))
	f.columns = slices.Insert(f.columns, at, col)
	if len(f.columns) > 1 && f.column >= at {
		f.column++
	}
	for i := range f.closedTabs {
		if f.closedTabs[i].column == c.column {
			f.closedTabs[i].column = col.id
		}
	}
	return col
}

func (a *application) reopenClosed() {
	f := a.fileSpace()
	if f == nil || f.closed || f.reopening != nil || len(f.closedTabs) == 0 || a.busy {
		return
	}
	c := f.closedTabs[len(f.closedTabs)-1]
	if c.tab.Diff != "" {
		if c.wrapGen != a.settings.WrapGen {
			c.tab.Wrap = nil
		}
		if choice, ok := diffChoiceFromState(f, c.tab); ok {
			f.closedTabs = f.closedTabs[:len(f.closedTabs)-1]
			a.cancelLayoutRestore(f)
			col := a.reopenedColumn(f, c)
			if col == nil {
				f.nextColumn++
				col = &fileColumn{id: f.nextColumn, weight: 1}
				f.columns = append(f.columns, col)
			}
			tab := a.addDiffTab(f, col, choice, c.tab)
			col.diffs = slices.DeleteFunc(col.diffs, func(t *diffTab) bool { return t == tab })
			col.diffs = slices.Insert(col.diffs, min(max(c.at, 0), len(col.diffs)), tab)
			col.placeTab(columnTab{diff: tab}, c.at)
			a.showDiffTab(f, col, tab)
		}
		return
	}
	if c.tab.Terminal {
		if c.tab.TerminalKind != "shell" || c.tab.File != f.root || !sshOnline(f.root) {
			return
		}
		if s := a.createShell(); s != nil {
			f.closedTabs = f.closedTabs[:len(f.closedTabs)-1]
			a.cancelLayoutRestore(f)
			col := a.reopenedColumn(f, c)
			a.terminalToColumn(f, s, col)
			terms := slices.DeleteFunc(columnTerminals(col), func(v *sessionView) bool { return v == s })
			at := min(max(c.at-len(col.tabs), 0), len(terms))
			col.terminals = slices.Insert(terms, at, s)
			col.placeTab(columnTab{term: s}, c.at)
		}
		return
	}
	if a.sourcePathLocked(c.tab.File) || f.opening[c.tab.File] {
		a.reportError("Reopen: wait for the file operation to finish")
		return
	}
	f.closedTabs = f.closedTabs[:len(f.closedTabs)-1]
	a.cancelLayoutRestore(f)
	f.reopening = &c
	f.reopenGeneration++
	gen := f.reopenGeneration
	origin, originDocument := f.currentColumn(), f.active
	var chain *commandMacro
	if a.keys != nil {
		chain = a.keys.chain
	}
	// Reuse a still-owned shared buffer, including its unsaved changes.
	for _, d := range f.docs {
		if d.Path() == c.tab.File {
			a.applyReopenedFile(f, c, d, nil)
			return
		}
	}
	root := f.root
	go func() {
		var d *editor.Document
		var img *imageview.Image
		var err error
		readRoot := root
		if c.tab.External {
			if layoutTabPath(root, c.tab) == "" {
				err = fmt.Errorf("invalid external tab")
			} else {
				err = validateLocalFile(c.tab.File)
				readRoot = filepath.Dir(c.tab.File)
			}
		}
		if err == nil {
			if imageview.IsImage(c.tab.File) {
				img, err = imageview.Load(readRoot, c.tab.File)
			} else {
				d, err = editor.Open(readRoot, c.tab.File, func() { a.post(func() {}) })
			}
		}
		a.post(func() {
			if f.closed || f.reopenGeneration != gen {
				if d != nil {
					d.Close()
				}
				return
			}
			if a.fileRoot() != root || a.sourcePathLocked(c.tab.File) || f.currentColumn() != origin || f.active != originDocument {
				if d != nil {
					d.Close()
				}
				a.cancelReopen(f)
				return
			}
			f.reopening = nil
			if err != nil {
				// Match Mayoi's missing-file skip while keeping the UI thread responsive.
				if len(f.closedTabs) > 0 {
					a.reopenClosed()
				} else {
					a.reportError("Reopen: " + err.Error())
				}
				return
			}
			for _, existing := range f.docs {
				if d != nil && existing.Path() == c.tab.File {
					d.Close()
					d = existing
					break
				}
			}
			a.applyReopenedFile(f, c, d, img)
			if chain != nil && a.keys != nil && a.keys.chain == chain && chain.column == origin {
				chain.column = f.currentColumn()
			}
		})
	}()
}

func (a *application) applyReopenedFile(f *fileWorkspace, c closedFile, d *editor.Document, img *imageview.Image) {
	f.reopening = nil
	a.layoutState(f).failed = false
	a.closePreferences()
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	if img != nil {
		col := a.reopenedColumn(f, c)
		if col == nil {
			col = a.imageOpenColumn(f)
		}
		var v *imageTab
		for _, existing := range col.images {
			if existing.path == c.tab.File {
				v = existing
				break
			}
		}
		if v == nil {
			v = &imageTab{path: c.tab.File}
			if c.tab.External {
				v.readRoot = filepath.Dir(c.tab.File)
			}
			at := min(max(c.at, 0), len(f.images))
			f.images = slices.Insert(f.images, at, v)
			col.images = append(col.images, v)
			col.placeTab(columnTab{image: v}, c.at)
		}
		v.image = img
		v.err = ""
		v.view.Set(img.Bitmap, img.Width, img.Height)
		f.tree.Watch(v.path)
		a.selectImage(f, v)
		trimImageCache(f)
	} else if d != nil {
		wasOwned := f.containsDocument(d)
		if !f.containsDocument(d) {
			f.docs = append(f.docs, d)
			f.tree.Watch(d.Path())
		}
		col := a.reopenedColumn(f, c)
		existing := col == nil && wasOwned
		if col != nil {
			existing = slices.ContainsFunc(col.tabs, func(v *editor.Document) bool { return v.SameBuffer(d) })
		}
		shown := a.showDocumentIn(f, col, d, true)
		if !existing {
			if col != nil {
				col.tabs = slices.DeleteFunc(col.tabs, func(v *editor.Document) bool { return v == shown })
				at := min(max(c.at, 0), len(col.tabs))
				col.tabs = slices.Insert(col.tabs, at, shown)
				col.placeTab(columnTab{doc: shown}, c.at)
			} else {
				f.docs = slices.DeleteFunc(f.docs, func(v *editor.Document) bool { return v == d })
				at := min(max(c.at, 0), len(f.docs))
				f.docs = slices.Insert(f.docs, at, d)
			}
			if c.wrapGen != a.settings.WrapGen {
				c.tab.Wrap = nil
			}
			shown.SetWrapGeneration(a.settings.WrapGen)
			shown.RestoreViewState(c.tab)
			if c.tab.Preview {
				if isSVG(shown.Path()) {
					a.svgState(f, shown).enabled = true
				} else if md.IsMarkdown(shown.Path()) {
					a.markdownState(f, shown).enabled = true
				}
			}
		}
		shown.Focus()
		a.checkDisk(f, shown, false)
	}
	a.scheduleFileLayout(f)
	a.status = "Reopened " + f.tree.Rel(c.tab.File)
}
