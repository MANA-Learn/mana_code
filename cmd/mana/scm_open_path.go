// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff
// cmd/mayoi/scm.go scmFileMenu/openLabel, retaining MANA folder ownership.
package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
)

func scmOpenPathLabel(entry git.Entry) string {
	if entry.Submodule() {
		return "Open Folder"
	}
	return "Open File"
}

func (a *application) openSCMEntryPath(f *fileWorkspace, entry git.Entry) {
	if f == nil || f.closed || a.busy || a.fileSpace() != f {
		return
	}
	if !entry.Submodule() {
		for _, doc := range f.docs {
			if fileIdentity(doc.Path()) == fileIdentity(entry.Path) {
				a.openFile(f, entry.Path)
				return
			}
		}
	}
	repo := f.sourceControl().repo
	if repo == nil {
		return
	}
	lookup := a.folderLookup()
	a.job("Opening SCM path…", func() (func(), error) {
		rel, err := filepath.Rel(f.root, entry.Path)
		if err == nil {
			_, err = workspace.ResolvePath(f.root, filepath.ToSlash(rel))
		}
		if err != nil {
			return nil, err
		}
		info, err := vfs.Lstat(entry.Path)
		if err != nil {
			return nil, err
		}
		if !entry.Submodule() && !info.IsDir() {
			return func() {
				if !f.closed && a.fileSpace() == f {
					a.openFile(f, entry.Path)
				}
			}, nil
		}
		if err == nil {
			_, _, err = readSCMWorkSubproject(f.root, repo, entry.Path, false)
		}
		var root string
		var sessions bool
		if err == nil {
			root, sessions, err = lookup.resolve(entry.Path)
		}
		if err != nil {
			return nil, err
		}
		if root == "" {
			return nil, errors.New("could not resolve submodule folder")
		}
		return func() {
			if f.closed || a.fileSpace() != f {
				return
			}
			owner := a.switchFolder(root, sessions)
			if owner != nil {
				if remote.Is(root) {
					owner.watchSSH(remote.HostOf(root))
				}
				owner.fileSpace()
			}
		}, nil
	})
}

// A commit's name-status list may not carry its old gitlink mode. Opening
// still checks the working path's type on the worker, as Mayoi openPath does.
func scmReviewOpenEntry(f *fileWorkspace, view *sessionView, path, layer string) (git.Entry, bool) {
	g := reviewSCMState(f, view)
	if g == nil {
		return git.Entry{}, false
	}
	if g.live != nil {
		staged := layer == "Staged" || !g.choice.all && g.choice.group == groupStaged
		if file := g.live.byKey[fmt.Sprintf("%t\x00%s", staged, path)]; file != nil {
			return file.spec.entry, true
		}
	}
	return git.Entry{Path: filepath.Join(f.root, filepath.FromSlash(path))}, true
}
