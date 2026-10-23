// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi sidebar.go file-row DroppedFiles and filecopy.go
// copyPathsInto/pasted to MANA's scoped asynchronous workspace lifecycle.
package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"mana/internal/mayoi/filecopy"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
)

func (a *application) copyPathsInto(f *fileWorkspace, sources []string, dir string, download ...bool) {
	if f == nil || f.closed || f.loose || a.fileSpace() != f || a.busy || len(sources) == 0 {
		return
	}
	if !sshOnline(f.root) {
		a.reportError("Reconnect SSH before copying files")
		return
	}
	sources = slices.Clone(sources)
	external := len(download) > 0 && download[0]
	progress := remote.NewProgress()
	f.copyProgress = progress
	f.copyRemote = remote.Is(f.root) || slices.ContainsFunc(sources, remote.Is)
	a.fileBusyRoot = f.root
	a.job("Copying files into Explorer…", func() (func(), error) {
		defer progress.Cancel()
		var copied []string
		root := f.root
		var err error
		if external {
			if !remote.Is(f.root) || len(sources) != 1 || layoutPath(f.root, sources[0]) == "" {
				err = errors.New("download source leaves the selected remote workspace")
			} else if err = validateDownloadDirectory(dir); err == nil {
				rel, e := filepath.Rel(f.root, sources[0])
				err = e
				if err == nil {
					// Download preserves a final symlink rather than following
					// it. Check its parent scope without excluding that entry.
					check := filepath.Join(filepath.Dir(rel), ".mana-download-source")
					_, err = workspace.ResolvePath(f.root, filepath.ToSlash(check))
				}
				if err == nil {
					_, err = vfs.Lstat(sources[0])
				}
			}
			root = dir
		}
		if err == nil {
			err = validateCopyDestination(root, dir, sources)
		}
		if err == nil {
			copied, err = filecopy.Into(sources, dir, progress)
		}
		return func() {
			if f.copyProgress == progress {
				f.copyProgress = nil
				f.copyRemote = false
			}
			a.fileBusyRoot = ""
			if !f.closed && len(copied) > 0 {
				if external {
					f.downloaded = copied[0]
					a.status = "Downloaded " + filepath.Base(copied[0])
				} else {
					if dir != f.root {
						f.outline.Open.Add(dir)
					}
					f.tree.Refresh()
					f.stale = true
					f.revealPath = copied[0]
					a.status = fmt.Sprintf("Copied %d item(s) into Explorer", len(copied))
				}
			}
			if err != nil {
				if errors.Is(err, remote.ErrCanceled) {
					a.status = "File transfer canceled"
				} else {
					a.reportError("Explorer copy: " + err.Error())
				}
			}
		}, nil
	})
}

func validateCopyDestination(root, dir string, sources []string) error {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return err
	}
	// Resolve a hypothetical child so the actual directory is checked as a
	// parent, including redirected directories and protected Git metadata.
	if _, err = workspace.ResolvePath(root, filepath.ToSlash(filepath.Join(rel, ".mana-copy-target"))); err != nil {
		return err
	}
	info, err := vfs.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("copy target is not a directory")
	}
	for _, source := range sources {
		if !filepath.IsAbs(source) && !remote.Is(source) {
			return errors.New("copy source must be an absolute file path")
		}
		name := filepath.Base(source)
		if _, raw, ok := remote.Split(source); ok {
			name = filepath.Base(raw)
		}
		if _, err = workspace.ResolvePath(root, filepath.ToSlash(filepath.Join(rel, name))); err != nil {
			return err
		}
	}
	return nil
}
