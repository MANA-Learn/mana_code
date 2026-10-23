// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi main.go desktop.choosePaths and columns.go openFileIn at
// 119343b4458453c0a52f9bce8238fc5903cd9eff to MANA's guarded async opens.
package main

import (
	"os"
	"slices"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
)

func (a *application) chooseLocalFiles() {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy {
		return
	}
	chooser := a.openDialog
	if chooser == nil {
		chooser = mygo.Dialog.Open
	}
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: "Open Files", DefaultPath: f.root, Multiple: true}
	if f.loose || remote.Is(f.root) {
		opts.DefaultPath, _ = os.UserHomeDir()
	}
	a.job("Choosing files…", func() (func(), error) {
		paths, err := chooser(opts)
		paths = slices.Clone(paths)
		return func() {
			if f.closed || a.fileSpace() != f {
				return
			}
			col := a.fileOpenColumn(f)
			at := 0
			if col != nil {
				at = slices.Index(col.orderedTabs(), col.activeTab()) + 1
			}
			a.openFileBatch(f, paths, col, at, 0)
		}, err
	})
}
