// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi filedrop.go dropFiles/dropFilesBeside/dropOnColumn and view.go
// takeFiles at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA serializes async
// opens, validates explicit local paths and defers empty-column creation.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
)

type fileOpenBatch struct {
	workspace                    *fileWorkspace
	column, origin               *fileColumn
	expected                     columnTab
	paths                        []string
	at, beside                   int
	focus                        bool
	folders                      []batchFolder
	allowFolders                 bool
	internal                     bool
	selection                    *searchDropSelection
	linePosition, columnPosition int
}
type batchFolder struct {
	root     string
	sessions bool
}
type batchFile struct {
	path, root string
	redirect   string
	doc        *editor.Document
	image      *imageview.Image
	folder     *batchFolder
	err        error
}

func (a *application) openFileBatch(f *fileWorkspace, paths []string, col *fileColumn, at, beside int, folders ...bool) {
	a.beginFileBatch(f, paths, col, at, beside, len(folders) > 0 && folders[0], false, nil, 0, 0)
}

func (a *application) beginFileBatch(f *fileWorkspace, paths []string, col *fileColumn, at, beside int, folders, internal bool, selection *searchDropSelection, line, column int) {
	if f == nil || f.closed || a.busy || a.fileSpace() != f || len(paths) == 0 {
		return
	}
	if f.fileBatch != nil {
		a.reportError("Wait for the current file drop to finish")
		return
	}
	if col != nil && !slices.Contains(f.columns, col) {
		return
	}
	a.cancelLayoutRestore(f)
	a.cancelReopen(f)
	if col == nil {
		col = a.fileOpenColumn(f)
	}
	b := &fileOpenBatch{workspace: f, column: col, origin: f.currentColumn(), at: at, beside: beside, paths: slices.Clone(paths), focus: true}
	b.allowFolders, b.internal, b.selection = folders, internal, selection
	b.linePosition, b.columnPosition = line, column
	if b.origin != nil {
		b.expected = b.origin.activeTab()
	}
	f.fileBatch = b
	a.closePreferences()
	a.scmVisible, a.showFiles, a.tabTerminal = false, true, false
	a.nextBatchFile(b)
}

func (a *application) nextBatchFile(b *fileOpenBatch) {
	f := b.workspace
	if f.closed || f.fileBatch != b {
		return
	}
	if b.focus && (a.fileSpace() != f || f.currentColumn() != b.origin || b.origin != nil && b.origin.activeTab() != b.expected) {
		b.focus = false
	}
	if b.column != nil && !slices.Contains(f.columns, b.column) {
		f.fileBatch = nil
		return
	}
	if len(b.paths) == 0 {
		f.fileBatch = nil
		// Files retain their workspace; folders use the shared project router.
		for _, folder := range b.folders {
			if b.focus && a.fileSpace() == f {
				a.switchFolder(folder.root, folder.sessions)
			} else {
				a.openFolderBackground(folder.root, folder.sessions)
			}
		}
		return
	}
	path := filepath.Clean(b.paths[0])
	b.paths = b.paths[1:]
	if a.sourcePathLocked(path) || f.opening[path] {
		a.reportError("Open: wait for this file's current operation to finish")
		a.post(func() { a.nextBatchFile(b) })
		return
	}
	if (!filepath.IsAbs(path) || remote.Is(path)) && !(b.internal && remote.Within(f.root, path)) {
		a.reportError("Open: choose an absolute local file path")
		a.post(func() { a.nextBatchFile(b) })
		return
	}
	for _, d := range f.docs {
		if fileIdentity(d.Path()) == fileIdentity(path) {
			a.attachBatchFile(b, batchFile{path: d.Path(), root: d.Root, doc: d})
			a.post(func() { a.nextBatchFile(b) })
			return
		}
	}
	var lookup *folderLookup
	if !b.internal {
		lookup = a.folderLookup()
	}
	go func() {
		r := batchFile{path: path, root: f.root}
		if lookup != nil {
			if mapped, ok := lookup.rebase(path); ok && fileIdentity(mapped) != fileIdentity(path) {
				r.redirect = mapped
			}
		}
		if r.redirect != "" {
			// Return to the UI-owned lookup before opening any disk copy. The
			// mapped path can name a private buffer whose disk file is missing.
		} else if b.internal {
			rel := layoutRelative(f.root, path)
			if rel == "" {
				r.err = errors.New("file drop is outside its workspace")
			} else {
				_, r.err = workspace.ResolvePath(f.root, rel)
			}
			if r.err == nil {
				if imageview.IsImage(path) {
					r.image, r.err = imageview.Load(f.root, path)
				} else {
					r.doc, r.err = editor.Open(f.root, path, func() { a.post(func() {}) })
				}
			}
		} else if info, err := os.Stat(path); err == nil && info.IsDir() {
			if !b.allowFolders {
				r.err = errors.New("choose a file")
			} else {
				root, sessions, err := lookup.resolve(path)
				r.err = err
				if err == nil {
					r.folder = &batchFolder{root, sessions}
				}
			}
		} else {
			r.err = validateLocalFile(path)
			if layoutPath(f.root, path) == "" {
				r.root = filepath.Dir(path)
			}
			if r.err == nil {
				if imageview.IsImage(path) {
					r.image, r.err = imageview.Load(r.root, path)
				} else {
					r.doc, r.err = editor.Open(r.root, path, func() { a.post(func() {}) })
				}
			}
		}
		a.post(func() {
			delete(f.opening, path)
			if f.closed || f.fileBatch != b || b.column != nil && !slices.Contains(f.columns, b.column) || a.sourcePathLocked(path) {
				if r.doc != nil {
					r.doc.Close()
				}
				if f.fileBatch == b {
					f.fileBatch = nil
				}
				return
			}
			if r.err != nil {
				a.reportError("Open: " + r.err.Error())
			} else if r.redirect != "" {
				b.paths = append([]string{r.redirect}, b.paths...)
			} else if r.folder != nil {
				b.folders = append(b.folders, *r.folder)
			} else {
				a.attachBatchFile(b, r)
			}
			a.nextBatchFile(b)
		})
	}()
}

func (a *application) attachBatchFile(b *fileOpenBatch, r batchFile) {
	f := b.workspace
	focus := b.focus && a.fileSpace() == f && f.currentColumn() == b.origin && (b.origin == nil || b.origin.activeTab() == b.expected)
	if !focus {
		b.focus = false
	}
	col := b.column
	if col == nil || b.beside != 0 {
		if len(f.columns) >= 8 {
			if r.doc != nil && !f.containsDocument(r.doc) {
				r.doc.Close()
			}
			a.reportError("At most eight columns can be open")
			return
		}
		current := f.currentColumn()
		weight := float32(1)
		at := len(f.columns)
		if col != nil {
			weight = col.weight / 2
			col.weight = weight
			at = slices.Index(f.columns, col)
			if b.beside > 0 {
				at++
			}
		}
		f.nextColumn++
		col = &fileColumn{id: f.nextColumn, weight: weight}
		f.columns = slices.Insert(f.columns, at, col)
		if current != nil {
			f.column = slices.Index(f.columns, current)
		}
		b.column, b.beside, b.at = col, 0, 0
	}
	previous := col.activeTab()
	var tab columnTab
	existing := false
	if r.doc != nil {
		for _, d := range f.docs {
			if d.Path() == r.path && d != r.doc {
				r.doc.Close()
				r.doc = d
				break
			}
		}
		if !f.containsDocument(r.doc) {
			f.docs = append(f.docs, r.doc)
		}
		existing = slices.ContainsFunc(col.tabs, func(d *editor.Document) bool { return d.SameBuffer(r.doc) })
		tab.doc = a.showDocumentIn(f, col, r.doc, false)
	} else if r.image != nil {
		for _, v := range col.images {
			if v.path == r.path {
				tab.image = v
				existing = true
				break
			}
		}
		if tab.image == nil {
			v := &imageTab{path: r.path, image: r.image}
			if r.root != f.root {
				v.readRoot = r.root
			}
			v.view.Set(r.image.Bitmap, r.image.Width, r.image.Height)
			f.images = append(f.images, v)
			col.images = append(col.images, v)
			tab.image = v
		} else {
			v := tab.image
			v.generation++
			v.loading, v.again, v.pending = false, false, false
			v.err, v.image = "", r.image
			if r.root != f.root {
				v.readRoot = r.root
			}
			v.view.Set(r.image.Bitmap, r.image.Width, r.image.Height)
		}
	}
	if tab == (columnTab{}) {
		return
	}
	if !existing {
		col.placeTab(tab, b.at)
	}
	b.at = slices.Index(col.orderedTabs(), tab) + 1
	f.tree.Watch(r.path)
	if focus {
		a.activateMixedTab(f, col, tab)
		if tab.doc != nil && b.linePosition > 0 {
			tab.doc.GoTo(b.linePosition, b.columnPosition)
		}
		if tab.doc != nil && b.selection != nil {
			a.selectSearchDrop(f, tab.doc, *b.selection)
		}
		b.origin, b.expected = col, tab
	} else {
		col.selectTab(previous)
	}
	trimImageCache(f)
	a.scheduleFileLayout(f)
}

func (a *application) dropFilesOnColumn(f *fileWorkspace, col *fileColumn, paths []string, at, beside int) {
	if f.closed || a.fileSpace() != f || col != nil && !slices.Contains(f.columns, col) {
		return
	}
	if beside == 0 && col != nil && col.terminalActive && col.terminal != nil {
		a.pasteDroppedPaths(col.terminal, paths)
		return
	}
	a.openFileBatch(f, paths, col, at, beside, true)
}

func (a *application) pasteDroppedPaths(s *sessionView, paths []string) {
	if s == nil || s.term == nil || !s.running || !a.knownTerminal(s) {
		return
	}
	data, err := transfer.FileData(paths...)
	if err != nil {
		a.reportError("File drop: " + err.Error())
		return
	}
	if !a.terminalPaste(s, s.generation, data, true) {
		s.term.Paste(quoteDroppedTerminalPaths(paths))
	}
}

func (a *application) queueTerminalFileDrop(f *fileWorkspace, s *sessionView, paths []string) {
	if s == nil {
		return
	}
	gen, target := s.generation, s.term
	paths = slices.Clone(paths)
	a.post(func() {
		if f.closed || a.fileSpace() != f || s.generation != gen || s.term != target {
			return
		}
		a.pasteDroppedPaths(s, paths)
	})
}

func (a *application) queueColumnFileDrop(f *fileWorkspace, col *fileColumn, paths []string, at, beside int) {
	if beside == 0 && col != nil && col.terminalActive {
		a.queueTerminalFileDrop(f, col.terminal, paths)
		return
	}
	paths = slices.Clone(paths)
	a.post(func() { a.openFileBatch(f, paths, col, at, beside, true) })
}

func quoteDroppedTerminalPaths(paths []string) string {
	if runtime.GOOS != "windows" {
		return quoteTerminalPaths(paths)
	}
	// Local Windows shells are launched through PowerShell (shell()). Its
	// literal strings escape apostrophes by doubling, rather than POSIX escapes.
	quoted := make([]string, len(paths))
	for i, path := range paths {
		quoted[i] = "'" + strings.ReplaceAll(path, "'", "''") + "'"
	}
	return strings.Join(quoted, " ") + " "
}

func (a *application) takeColumnFiles(body ui.Element, f *fileWorkspace, col *fileColumn) bool {
	if paths := body.DroppedFiles(); paths != nil {
		at := 0
		if col != nil {
			at = slices.Index(col.orderedTabs(), col.activeTab()) + 1
		}
		a.queueColumnFileDrop(f, col, paths, at, 0)
	}
	return body.FileDragOver()
}
