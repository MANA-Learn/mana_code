// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Command argument actions adapted from Mayoi cmd/mayoi/keymap.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA keeps current-workspace
// path validation and its existing async open/confirmed file actions.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/transfer"
	"mana/internal/mayoi/remote"
)

func (a *application) openBindingFile(args json.RawMessage) bool {
	var path string
	if e := json.Unmarshal(args, &path); e != nil || path == "" {
		a.reportError("vscode.open needs a file path as args")
		return false
	}
	f := a.fileSpace()
	if f == nil {
		a.reportError("vscode.open needs an open workspace")
		return false
	}
	if strings.HasPrefix(path, "file://") {
		d, e := transfer.URLData(path)
		if e != nil {
			a.reportError(e.Error())
			return false
		}
		paths, e := d.Files()
		if e != nil || len(paths) != 1 {
			a.reportError("vscode.open requires a local file URI")
			return false
		}
		path = paths[0]
	}
	if strings.HasPrefix(path, "~/") && !remote.Is(f.root) {
		home, e := os.UserHomeDir()
		if e != nil {
			a.reportError(e.Error())
			return false
		}
		path = filepath.Join(home, path[2:])
	}
	if !filepath.IsAbs(path) && !remote.Is(path) {
		path = filepath.Join(f.root, filepath.FromSlash(path))
	}
	a.openFile(f, filepath.Clean(path))
	return true // Existing worker validates containment, symlinks and file type.
}

func (a *application) bindingExplorerAction(name string) bool {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy {
		a.reportError("Explorer action needs an available workspace")
		return false
	}
	path := ""
	if f.treeRow >= 0 && f.treeRow < f.outline.Rows() {
		path = f.outline.Item(f.treeRow)
	}
	switch name {
	case "deleteFile", "moveFileToTrash", "renameFile":
		if path == "" {
			a.reportError("Choose an Explorer entry first")
			return false
		}
		action := "Delete"
		if name == "renameFile" {
			action = "Rename"
		}
		a.askFileAction(f, action, path)
	case "explorer.newFile", "explorer.newFolder":
		dir := f.root
		if path != "" {
			dir = path
			if !f.tree.IsDir(path) {
				dir = filepath.Dir(path)
			}
		}
		action := "New file"
		if name == "explorer.newFolder" {
			action = "New folder"
		}
		a.askFileAction(f, action, "")
		if dir != f.root {
			rel, e := filepath.Rel(f.root, dir)
			if e != nil {
				a.reportError(e.Error())
				return false
			}
			a.filePrompt.value = filepath.ToSlash(rel) + "/"
		}
	}
	return a.filePrompt != nil
}
