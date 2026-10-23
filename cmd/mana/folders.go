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
	"mana/internal/physicalpath"
	"mana/internal/workspace"
	"path/filepath"
	"slices"
	"strings"
)

func resolveFolderLocation(path string) (root string, err error) {
	if c, rp, ok := remote.Lookup(path); ok {
		out, e := c.Run(nil, `cd -- "$1" && pwd -P`, rp)
		if e != nil {
			return "", e
		}
		root = remote.Path(c.Host, strings.TrimSpace(string(out)))
	} else {
		root, err = filepath.Abs(path)
		if err != nil {
			return "", err
		}
		root, err = physicalpath.Resolve(root)
		if err != nil {
			return "", err
		}
	}
	info, e := vfs.Stat(root)
	if e != nil {
		return "", e
	}
	if !info.IsDir() {
		return "", errors.New("choose a folder")
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if strings.EqualFold(part, ".git") {
			return "", errors.New("Git metadata is protected")
		}
	}
	return root, nil
}

func resolveFolder(path string) (string, bool, error) {
	root, err := resolveFolderLocation(path)
	if err != nil {
		return "", false, err
	}
	_, err = workspace.Git(root, "rev-parse", "--verify", "HEAD")
	return root, err == nil, nil
}
func (a *application) activateFolder(root string, sessions bool) {
	if a.windows != nil {
		owner := a.windows.exactFolder(root)
		if owner != nil && owner != a {
			owner.activateFolder(root, sessions)
			owner.showLaunchWindow()
			return
		}
	}
	a.scmVisible = false
	a.recoverWindowSessions(root)
	a.addProject(root)
	a.setFolderCapability(root, sessions)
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

// Mayoi commands.go switchFolder/newWindow, adapted to retain MANA's existing
// project buffers. Runtime new projects have an owner of their own.
func (a *application) switchFolder(root string, sessions bool) *application {
	if g := a.windows; g != nil {
		if owner := g.exactFolder(root); owner != nil {
			owner.activateFolder(root, sessions)
			owner.showLaunchWindow()
			return owner
		}
		if g.layoutReady && a.nativeFrame != nil && (len(a.projects) > 0 || a.hasLooseFiles()) {
			return a.openFolderWindow(root, sessions)
		}
	}
	a.activateFolder(root, sessions)
	return a
}

func (a *application) openFolderBackground(root string, sessions bool) {
	if g := a.windows; g != nil && g.layoutReady && a.nativeFrame != nil {
		if owner := g.exactFolder(root); owner != nil {
			if !slices.Contains(owner.projects, root) {
				owner.addFolderBehind(root, sessions)
			}
			return
		}
		if len(a.projects) > 0 || a.hasLooseFiles() {
			front := g.front()
			a.switchFolder(root, sessions)
			if front != nil {
				front.showLaunchWindow()
			}
			return
		}
	}
	a.addFolderBehind(root, sessions)
}

func (a *application) addFolderBehind(root string, sessions bool) {
	project, selected := a.project, a.selected
	a.addProject(root)
	a.project, a.selected = project, selected
	a.setFolderCapability(root, sessions)
	if a.windows != nil {
		a.windows.keepNativeFrames()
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
	lookup := a.folderLookup()
	a.job("Opening folder…", func() (func(), error) {
		root, sessions, e := lookup.resolve(path)
		return func() { a.switchFolder(root, sessions) }, e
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
			a.setFolderCapability(root, e == nil)
		}, nil
	})
}
