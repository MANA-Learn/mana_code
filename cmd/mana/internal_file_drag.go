// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi filedrop.go fileDrag/dragFile/dropFile/showDropped at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA validates the source scope
// and immutable search fingerprint before selecting the opened result.
package main

import (
	"crypto/sha256"
	"slices"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/remote"
)

type searchDropSelection struct {
	fingerprint [32]byte
	start, end  int
	text        string
}

func quoteWorkspaceTerminalPath(path string) string {
	if _, raw, ok := remote.Split(path); ok {
		return quoteTerminalPaths([]string{raw})
	}
	return quoteDroppedTerminalPaths([]string{path})
}
func (a *application) queueWorkspaceTerminalDrop(f *fileWorkspace, s *sessionView, it fileDrag) {
	gen, target := s.generation, s.term
	a.post(func() {
		if !validWorkspaceFileDrag(f, it) || a.fileSpace() != f || s.generation != gen || s.term != target || !s.running || s.term == nil || !a.knownTerminal(s) {
			return
		}
		s.term.Paste(quoteWorkspaceTerminalPath(it.path))
	})
}

type fileDrag struct {
	workspace *fileWorkspace
	path      string
	selection *searchDropSelection
}

func (a *application) dragWorkspaceFile(row ui.Element, it fileDrag) {
	row.Drag(tabDrag{workspace: it.workspace, file: &it})
	if row.Dragging() {
		a.tabDragNow = true
		a.tabDragFileNow = true
	}
}
func validWorkspaceFileDrag(f *fileWorkspace, it fileDrag) bool {
	return f != nil && !f.closed && it.workspace == f && layoutPath(f.root, it.path) != ""
}
func (a *application) dropWorkspaceFile(f *fileWorkspace, it fileDrag, col *fileColumn, at, beside int, terminal bool) {
	if !validWorkspaceFileDrag(f, it) || a.fileSpace() != f || col != nil && !slices.Contains(f.columns, col) {
		return
	}
	if terminal && beside == 0 && col != nil && col.terminalActive {
		// Same-host remote paths are already on the host; no local upload.
		s := col.terminal
		if s != nil && s.running && s.term != nil && a.knownTerminal(s) {
			s.term.Paste(quoteWorkspaceTerminalPath(it.path))
		}
		return
	}
	a.beginFileBatch(f, []string{it.path}, col, at, beside, false, true, it.selection, 0, 0)
}
func (a *application) takeWorkspaceFileDrop(e ui.Element, f *fileWorkspace, col *fileColumn, at, beside int, terminal bool) {
	if drag, over := ui.DragOver[tabDrag](e); over && drag.file != nil && validWorkspaceFileDrag(f, *drag.file) {
		e.Border(1, accent).Background(accent.Alpha(.12))
	}
	if drag, ok := ui.Drop[tabDrag](e); ok && drag.file != nil {
		it := *drag.file
		// The process identity is captured at the drop, before posting to UI.
		if terminal && beside == 0 && col != nil && col.terminalActive && col.terminal != nil {
			a.queueWorkspaceTerminalDrop(f, col.terminal, it)
		} else {
			a.post(func() { a.dropWorkspaceFile(f, it, col, at, beside, terminal) })
		}
	}
}
func (a *application) selectSearchDrop(f *fileWorkspace, d *editor.Document, s searchDropSelection) {
	text := d.Text()
	if sha256.Sum256([]byte(text)) != s.fingerprint || s.start < 0 || s.end < s.start || s.end > len(text) || text[s.start:s.end] != s.text {
		a.status = "Search result changed; refreshing results."
		a.scheduleSearch(f)
		return
	}
	d.Select(utf8.RuneCountInString(text[:s.start]), utf8.RuneCountInString(text[:s.end]))
}
