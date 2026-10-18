// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Folder switching follows sorrycc/Mayoi
// 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/app.go openFolder.
// MANA retains all previously opened workspaces and isolates agent sessions.
package main

import (
	"errors"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"path/filepath"
	"strings"
)

func resolveFolder(path string) (root string, sessions bool, err error) {
	if c, rp, ok := remote.Lookup(path); ok {
		out, e := c.Run(nil, `cd -- "$1" && pwd -P`, rp)
		if e != nil {
			return "", false, e
		}
		root = remote.Path(c.Host, strings.TrimSpace(string(out)))
	} else {
		root, err = filepath.Abs(path)
		if err != nil {
			return "", false, err
		}
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			return "", false, err
		}
	}
	info, e := vfs.Stat(root)
	if e != nil {
		return "", false, e
	}
	if !info.IsDir() {
		return "", false, errors.New("choose a folder")
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if strings.EqualFold(part, ".git") {
			return "", false, errors.New("Git metadata is protected")
		}
	}
	_, e = workspace.Git(root, "rev-parse", "--verify", "HEAD")
	return root, e == nil, nil
}

func (a *application) activateFolder(root string, sessions bool) {
	a.scmVisible = false
	a.addProject(root)
	if a.folderSessions == nil {
		a.folderSessions = map[string]bool{}
	}
	a.folderSessions[root] = sessions
	a.selected = nil
	a.preview = nil
	a.hunkPreview = nil
	a.showFiles = true
	a.showSearch = false
	a.tabTerminal = false
	a.settingsOpen = false
	a.ensureSettings()
	a.settings.AddRecent(root)
	a.keepActiveProject()
	a.status = "Opened " + remote.Display(root)
	if e := a.settings.PersistState(); e != nil {
		a.status += " · Recent folders could not save: " + e.Error()
	}
}

func (a *application) openFolderPath(path string) {
	if a.busy {
		return
	}
	if remote.Is(path) {
		a.sshURL = remote.URL(path)
		a.sshDialog = true
		a.connectProject()
		return
	}
	a.job("Opening folder…", func() (func(), error) {
		root, sessions, e := resolveFolder(path)
		return func() { a.activateFolder(root, sessions) }, e
	})
}

func (a *application) sessionFolderAvailable() bool {
	allowed, known := a.folderSessions[a.project]
	return a.project != "" && (!known || allowed)
}

func (a *application) refreshFolderCapability(root string) {
	if root == "" || a.busy {
		return
	}
	a.job("Refreshing folder…", func() (func(), error) {
		_, e := workspace.Git(root, "rev-parse", "--verify", "HEAD")
		return func() {
			if a.folderSessions == nil {
				a.folderSessions = map[string]bool{}
			}
			a.folderSessions[root] = e == nil
		}, nil
	})
}
