// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// File-tree name selection, directory toggle and Enter flow adapted from
// Mayoi cmd/mayoi/sidebar.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// MANA retains per-workspace buffers, async IO and guarded saves.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
	"mana/internal/mayoi/settings"
	tree "mana/internal/mayoi/workspace"
	"path/filepath"
	"slices"
	"strings"
)

// Each source repository and session worktree owns its own buffers and tree.
type fileWorkspace struct {
	root               string
	tree               *tree.Tree
	outline            ui.OutlineState[string]
	treeRow            int
	focusTree          bool
	docs               []*editor.Document
	active             *editor.Document
	pendingClose       *editor.Document
	opening            map[string]bool
	checking           map[*editor.Document]bool
	checkAgain         map[*editor.Document]bool
	index              []string
	indexing, stale    bool
	search             searchState
	afterOpen          map[string]func(*editor.Document)
	closed             bool
	previews           map[*editor.Document]*markdownState
	svg                map[*editor.Document]*svgState
	find               map[*editor.Document]*findState
	autoSave           map[*editor.Document]*autoSave
	scm                *scmState
	panel              *settings.TerminalPanel
	panelDragging      bool
	focusTerminal      bool
	images             []*imageTab
	activeImage        *imageTab
	imageClock         uint64
	imageLoads         int
	columns            []*fileColumn
	column, nextColumn int
	columnFocus        bool
	layout             *fileLayout
	fileColumn         *fileColumn
	closedTabs         []closedFile
	reopening          *closedFile
	reopenGeneration   uint64
}

func (a *application) fileRoot() string {
	if a.selected != nil {
		return a.selected.data.Dir
	}
	return a.project
}
func (a *application) fileSpace() *fileWorkspace {
	root := a.fileRoot()
	if root == "" {
		return nil
	}
	if a.files == nil {
		a.files = make(map[string]*fileWorkspace)
	}
	if f := a.files[root]; f != nil {
		return f
	}
	f := &fileWorkspace{root: root, treeRow: -1, opening: map[string]bool{}, checking: map[*editor.Document]bool{}, checkAgain: map[*editor.Document]bool{}, stale: true}
	f.tree = tree.NewTree(root, a.post)
	f.tree.OnChange = func(changed, removed []string) {
		if f.scm != nil {
			f.scm.stale = true
		}
		f.stale = true
		a.scheduleSearch(f)
		for _, d := range f.docs {
			a.checkDisk(f, d, false)
		}
		for _, v := range f.images {
			if slices.Contains(changed, v.path) || slices.Contains(removed, v.path) {
				a.loadImage(f, v)
			}
		}
	}
	f.tree.Load(root)
	a.files[root] = f
	return f
}
func (f *fileWorkspace) close() {
	f.closed = true
	f.reopenGeneration++
	f.reopening = nil
	if s := f.layout; s != nil {
		s.generation++
		s.saveVersion++
		if s.cancel != nil {
			s.cancel()
		}
		if s.timer != nil {
			s.timer.Stop()
		}
	}
	if f.scm != nil && f.scm.timer != nil {
		f.scm.timer.Stop()
	}
	if f.scm != nil && f.scm.cancel != nil {
		f.scm.cancel()
	}
	for _, s := range f.autoSave {
		if s.timer != nil {
			s.timer.Stop()
		}
	}
	for _, m := range f.previews {
		m.cancel()
	}
	for _, s := range f.svg {
		s.cancel()
	}
	if f.search.cancel != nil {
		f.search.cancel()
	}
	if f.search.timer != nil {
		f.search.timer.Stop()
	}
	f.tree.Close()
	for _, d := range f.docs {
		d.Close()
	}
}
func (a *application) dirtyRoot(root string) bool {
	f := a.files[root]
	if f != nil {
		for _, d := range f.docs {
			if d.Dirty() || d.Saving {
				return true
			}
		}
	}
	return false
}
func (a *application) anyDirty() bool {
	for root := range a.files {
		if a.dirtyRoot(root) {
			return true
		}
	}
	return false
}
func (a *application) anySaving() bool {
	for _, f := range a.files {
		for _, d := range f.docs {
			if d.Saving {
				return true
			}
		}
	}
	return false
}
func (a *application) openFile(f *fileWorkspace, path string) {
	if f == nil || f.closed {
		a.reportError("Open: workspace closed")
		return
	}
	if a.sourcePathLocked(path) {
		a.reportError("Wait for the SCM index operation to finish.")
		return
	}
	a.cancelLayoutRestore(f)
	a.cancelReopen(f)
	if imageview.IsImage(path) {
		a.openImage(f, path)
		return
	}
	f.activeImage = nil
	a.closePreferences()
	a.scmVisible = false
	targetColumn := a.fileOpenColumn(f)
	for _, d := range f.docs {
		if d.Path() == path {
			shown := a.showDocumentIn(f, targetColumn, d, true)
			a.finishOpen(f, shown)
			shown.Focus()
			a.showFiles = true
			a.tabTerminal = false
			return
		}
	}
	if f.opening[path] {
		return
	}
	f.opening[path] = true
	focusColumn := f.currentColumn()
	go func() {
		d, err := editor.Open(f.root, path, func() { a.post(func() {}) })
		a.post(func() {
			delete(f.opening, path)
			if f.closed {
				if d != nil {
					d.Close()
				}
				return
			}
			if err != nil {
				a.reportError("Open: " + err.Error())
				return
			}
			col := targetColumn
			if col != nil && !slices.Contains(f.columns, col) {
				d.Close()
				delete(f.afterOpen, path)
				a.reportError("Open canceled: target editor column closed")
				return
			}
			if col == nil && len(f.columns) > 0 {
				col = f.columns[0]
			}
			focus := focusColumn == f.currentColumn()
			f.docs = append(f.docs, d)
			shown := a.showDocumentIn(f, col, d, focus)
			a.finishOpen(f, shown)
			if !focus {
				shown.ClearFocus()
			}
			f.tree.Watch(path)
			a.status = "Opened " + f.tree.Rel(path)
		})
	}()
	a.showFiles = true
	a.tabTerminal = false
}
func (a *application) saveFile(f *fileWorkspace, d *editor.Document) {
	if d == nil || d.Saving || a.hunkBusyRoot == f.root || a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path()) {
		return
	}
	r, err := d.PrepareSave()
	if err != nil {
		a.reportError(err.Error())
		return
	}
	d.Saving = true
	go func() {
		err := editor.WriteSave(r)
		a.post(func() {
			d.Saving = false
			if err != nil {
				a.reportError("Save: " + err.Error())
				a.checkDisk(f, d, false)
				return
			}
			d.Saved(r)
			// A save owned by the app is a definite change. Explicitly request
			// its session diff rather than relying only on watcher delivery.
			for _, s := range a.sessions {
				if s.data.Dir == f.root {
					a.refreshSession(s)
				}
			}
			a.status = "Saved " + f.tree.Rel(d.Path())
			a.checkDisk(f, d, false)
		})
	}()
}
func (a *application) checkDisk(f *fileWorkspace, d *editor.Document, force bool) {
	d = d.Primary()
	if f.closed || !f.containsDocument(d) {
		return
	}
	if a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path()) {
		f.checkAgain[d] = true
		return
	}
	if f.checking[d] {
		f.checkAgain[d] = true
		return
	}
	f.checking[d] = true
	version := d.Version()
	fingerprint := d.DiskFingerprint()
	path := d.Path()
	go func() {
		data, err := editor.ReadDisk(f.root, path)
		a.post(func() {
			delete(f.checking, d)
			if f.closed || !f.containsDocument(d) {
				return
			}
			if a.sourcePathLocked(path) {
				f.checkAgain[d] = true
				return
			}
			if path != d.Path() || version != d.Version() || fingerprint != d.DiskFingerprint() {
				if force {
					a.status = "Reload cancelled: buffer changed while reading."
				}
				f.checkAgain[d] = true
			} else if e := d.ObserveDisk(data, err, force); e != nil {
				a.reportError("Disk: " + e.Error())
			}
			if f.checkAgain[d] {
				delete(f.checkAgain, d)
				a.checkDisk(f, d, false)
			}
		})
	}()
}
func (a *application) closeFile(f *fileWorkspace, d *editor.Document) {
	if d.Saving || a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path()) {
		return
	}
	if f.viewCount(d) > 1 {
		for _, col := range f.columns {
			if slices.Contains(col.tabs, d) {
				a.rememberClosedFile(f, d)
				a.releaseColumnView(f, col, d)
				return
			}
		}
	}
	if d.Dirty() {
		f.pendingClose = d
		return
	}
	a.rememberClosedFile(f, d)
	a.discardFile(f, d)
}
func (a *application) discardFile(f *fileWorkspace, d *editor.Document) {
	primary := d.Primary()
	for _, col := range slices.Clone(f.columns) {
		for _, v := range slices.Clone(col.tabs) {
			if v.SameBuffer(primary) {
				a.releaseColumnView(f, col, v)
			}
		}
	}
	d = primary
	if s := f.svg[d]; s != nil {
		s.cancel()
		delete(f.svg, d)
	}
	if m := f.previews[d]; m != nil {
		m.cancel()
		delete(f.previews, d)
	}
	for i, v := range f.docs {
		if v == d {
			f.docs = append(f.docs[:i], f.docs[i+1:]...)
			break
		}
	}
	f.tree.Unwatch(d.Path())
	if s := f.find[d]; s != nil {
		s.open = false
		s.generation++
		delete(f.find, d)
	}
	d.Close()
	if f.active == d {
		f.active = nil
		if len(f.docs) > 0 {
			f.active = f.docs[len(f.docs)-1]
		}
	}
	f.pendingClose = nil
	a.scheduleFileLayout(f)
}
func (a *application) fileView(c *ui.Context) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	defer func() {
		if s := f.layout; s != nil && s.openDirs != f.outline.Open.Len() {
			s.openDirs = f.outline.Open.Len()
			a.scheduleFileLayout(f)
		}
	}()
	ui.Column(c.Key("files:" + f.root)).Grow(1).MinHeight(0).Gap(6).Children(func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "FILES · "+f.root).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(muted)
			ui.Button(c, "Quick open").OnClick(a.openQuick)
			ui.Button(c, "Files").OnClick(func() { a.showSearch = false })
			ui.Button(c, "Search").OnClick(a.openSearch)
			ui.Button(c, "New file").Disabled(a.busy).OnClick(func() { a.askFileAction(f, "New file", "") })
			ui.Button(c, "New folder").Disabled(a.busy).OnClick(func() { a.askFileAction(f, "New folder", "") })
			ui.Button(c, "Refresh files").OnClick(func() {
				a.refreshFolderCapability(a.project)
				f.tree.Refresh()
				f.stale = true
				for _, d := range f.docs {
					a.checkDisk(f, d, false)
				}
			})
		})
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			if a.showSearch {
				a.searchView(c, f)
			} else {
				ui.Column(c).Width(220).Background(panel).Padding(6).Children(func() {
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
			a.fileColumnsView(c, f)
		})
	})
}
func (a *application) openQuick() {
	a.commandMode = false
	f := a.fileSpace()
	if f == nil {
		return
	}
	a.quickOpen = true
	f.stale = true // New files can appear in directories the lazy tree has not watched yet.
	a.quickQuery = ""
	a.quickSelection = 0
	a.refreshIndex(f)
}
func (a *application) refreshIndex(f *fileWorkspace) {
	if f.indexing || (!f.stale && f.index != nil) {
		return
	}
	f.indexing = true
	f.stale = false
	go func() {
		files := tree.Index(f.root)
		a.post(func() {
			f.index = files
			f.indexing = false
			if f.stale && a.quickOpen {
				a.refreshIndex(f)
			}
		})
	}()
}
func (a *application) quickView(c *ui.Context) {
	if !a.quickOpen {
		return
	}
	if a.commandMode || strings.HasPrefix(strings.TrimSpace(a.quickQuery), ">") {
		a.commandView(c)
		return
	}
	f := a.fileSpace()
	if f == nil {
		return
	}
	if strings.HasPrefix(strings.TrimSpace(a.quickQuery), "@") {
		a.symbolView(c, f)
		return
	}
	results := tree.Fuzzy(f.index, a.quickQuery, 40)
	choose := func(i int) {
		if i >= 0 && i < len(results) {
			a.openFile(f, filepath.Join(f.root, filepath.FromSlash(f.index[results[i].Index])))
			a.settingsOpen = false
			a.quickOpen = false
		}
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(0.9))
		if a.escapeOverlay(back) {
			a.closeQuick()
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label("Quick Open").Children(func() {
				ui.Text(c, "QUICK OPEN · "+filepath.Base(f.root)).Bold()
				in := a.textInput(c, &a.quickQuery).Label("Quick Open").Placeholder("File name · :line:column").AutoFocus()
				if in.Changed() {
					a.quickSelection = 0
				}
				if a.defaultShortcut(in, "picker.next", 0, ui.KeyDown) {
					a.quickSelection = min(a.quickSelection+1, len(results)-1)
				}
				if a.defaultShortcut(in, "picker.previous", 0, ui.KeyUp) {
					a.quickSelection = max(a.quickSelection-1, 0)
				}
				if in.Submitted() {
					if line, col, ok := gotoLine(a.quickQuery); ok {
						if line > 0 && f.active != nil {
							f.active.GoTo(line, col)
							a.showFiles = true
							a.tabTerminal = false
							a.quickOpen = false
						}
					} else {
						choose(a.quickSelection)
					}
				}
				ui.Button(c, "Close · Esc").OnClick(a.closeQuick)
				if f.indexing {
					ui.Text(c, "Indexing files…").TextColor(muted)
				}
				ui.Scroll(c).MaxHeight(420).Children(func() {
					ui.Column(c).Gap(3).Children(func() {
						for i, m := range results {
							label := f.index[m.Index]
							if i == a.quickSelection {
								label = "▸ " + label
							}
							ui.Button(c.Key(fmt.Sprint(i)), label).OnClick(func() { choose(i) })
						}
					})
				})
				if strings.HasPrefix(strings.TrimSpace(a.quickQuery), ":") {
					ui.Text(c, "Enter jumps to a line in the active file.").TextColor(muted)
				}
			})
		})
	})
}
