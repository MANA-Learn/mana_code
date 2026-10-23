// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi cmd/mayoi/filecopy.go copiedRemote/explorerInput/copyFiles/
// clipboardSources/pasteFiles at 119343b4458453c0a52f9bce8238fc5903cd9eff.
package main

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
)

var copiedRemote struct {
	sync.Mutex
	text  string
	paths []string
}

// A mouse preview keeps Explorer keyboard ownership. Explicit Enter/double
// click still focuses the editor; late file reads must not take focus back.
func (a *application) keepExplorerFocus(f *fileWorkspace) {
	a.clearColumnFocus(f)
	f.focusTree = true
}

func (a *application) clearColumnFocus(f *fileWorkspace) {
	f.columnFocus, f.focusTerminal = false, false
	f.focusTerminalTarget = nil
	for _, col := range f.columns {
		col.body.CancelFocus()
		col.terminalView.CancelFocus()
		for _, d := range col.tabs {
			d.ClearFocus()
		}
		for _, v := range col.images {
			v.focus = false
		}
	}
}

func (a *application) copyFiles(paths ...string) {
	if len(paths) == 0 {
		return
	}
	if slices.ContainsFunc(paths, remote.Is) {
		lines := slices.Clone(paths)
		for i, path := range lines {
			if _, raw, ok := remote.Split(path); ok {
				lines[i] = raw
			}
		}
		text := strings.Join(lines, "\n")
		copiedRemote.Lock()
		copiedRemote.text, copiedRemote.paths = text, slices.Clone(paths)
		copiedRemote.Unlock()
		a.services.WriteClipboard(text)
		return
	}
	data, err := transfer.FileData(paths...)
	if err != nil {
		a.reportError("Copy files: " + err.Error())
		return
	}
	a.services.WriteClipboardData(data)
}

func (a *application) clipboardSources() []string {
	data := a.services.ReadClipboardData(transfer.FileList, transfer.URIList)
	if files, err := data.Files(); err == nil && len(files) > 0 {
		return files
	}
	copiedRemote.Lock()
	text, paths := copiedRemote.text, slices.Clone(copiedRemote.paths)
	copiedRemote.Unlock()
	if text == "" || a.services.ReadClipboard() != text {
		return nil
	}
	return paths
}

func (a *application) explorerInput(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputCommand || ev.Text != "copy" && ev.Text != "paste" {
		return false
	}
	f := a.fileSpace()
	if f == nil || f.closed || f.loose {
		return false
	}
	path := f.root
	selected := f.treeRow >= 0 && f.treeRow < f.outline.Rows()
	if selected {
		path = f.outline.Item(f.treeRow)
	}
	if ev.Text == "copy" {
		if !selected {
			return false
		}
		a.copyFiles(path)
		return true
	}
	if selected && !f.tree.IsDir(path) {
		path = filepath.Dir(path)
	}
	sources := a.clipboardSources()
	a.post(func() { a.copyPathsInto(f, sources, path) })
	return true
}
