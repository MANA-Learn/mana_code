// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi transfer.go askUpload/askDownload/download and
// main.go desktop.choosePaths to MANA's scoped transfer worker.
package main

import (
	"errors"
	"mana/internal/physicalpath"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
)

func (a *application) askRemoteTransfer(f *fileWorkspace, path string, download bool) {
	if f == nil || f.closed || a.fileSpace() != f || a.busy || !remote.Is(f.root) || !sshOnline(f.root) {
		return
	}
	chooser := a.openDialog
	if chooser == nil {
		chooser = mygo.Dialog.Open
	}
	home, _ := os.UserHomeDir()
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: "Upload to " + remote.Display(path), ButtonLabel: "Upload", DefaultPath: home, Multiple: true}
	if download {
		opts.Title, opts.ButtonLabel = "Download "+filepath.Base(path), "Download"
		opts.DefaultPath = filepath.Join(home, "Downloads")
		opts.Directory, opts.Multiple, opts.CreateDirectories = true, false, true
	}
	a.job("Choosing file transfer paths…", func() (func(), error) {
		paths, err := chooser(opts)
		paths = slices.Clone(paths)
		return func() {
			if f.closed || a.fileSpace() != f {
				return
			}
			if len(paths) == 0 {
				a.status = "File transfer selection canceled"
				return
			}
			if download {
				a.copyPathsInto(f, []string{path}, paths[0], true)
			} else {
				a.copyPathsInto(f, paths, path)
			}
		}, err
	})
}

func validateDownloadDirectory(dir string) error {
	if !filepath.IsAbs(dir) || remote.Is(dir) {
		return errors.New("choose an absolute local download directory")
	}
	physical, err := physicalpath.Resolve(dir)
	if err != nil {
		return err
	}
	for _, candidate := range []string{dir, physical} {
		for _, part := range strings.Split(filepath.ToSlash(candidate), "/") {
			if strings.EqualFold(part, ".git") {
				return errors.New("Git metadata is protected")
			}
		}
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("download target is not a directory")
	}
	return nil
}
