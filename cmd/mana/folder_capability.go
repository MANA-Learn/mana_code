// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Reuses the pinned Mayoi Git Head/context implementation. Startup directory
// identity and saved aliases are validated before any capability read starts.
package main

import (
	"context"
	"time"

	"mana/internal/mayoi/git"
	"mana/internal/physicalpath"
)

type folderCapabilityProbe struct{ cancel context.CancelFunc }

func (a *application) setFolderCapability(root string, allowed bool) {
	if p := a.folderProbes[root]; p != nil {
		p.cancel()
		delete(a.folderProbes, root)
	}
	if a.folderSessions == nil {
		a.folderSessions = map[string]bool{}
	}
	a.folderSessions[root] = allowed
}

func readFolderHead(ctx context.Context, physical string) bool {
	r := (&git.Repo{Root: physical}).WithContext(ctx)
	return r.Head() != ""
}

// beginFolderCapability is UI-thread only. A pending read denies new isolated
// sessions but never owns the global mutation lock: ordinary file reads and
// edits remain available. Its result is information, not write authority.
func (a *application) beginFolderCapability(root, physical string, read func(context.Context, string) bool) {
	if a.windowUnavailable() || root == "" || physical == "" {
		return
	}
	a.setFolderCapability(root, false)
	if a.folderProbes == nil {
		a.folderProbes = map[string]*folderCapabilityProbe{}
	}
	parent := a.watchContext
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	p := &folderCapabilityProbe{cancel: cancel}
	a.folderProbes[root] = p
	go func() {
		defer cancel()
		same := func() bool {
			if ctx.Err() != nil {
				return false
			}
			actual, err := physicalpath.Resolve(root)
			return err == nil && fileIdentity(actual) == fileIdentity(physical)
		}
		allowed := same() && read(ctx, physical) && same()
		a.post(func() {
			if a.folderProbes[root] != p {
				return // A newer open/refresh owns the capability now.
			}
			delete(a.folderProbes, root)
			if parent.Err() != nil || a.windowUnavailable() || a.workspaceClosed(root, root) {
				return
			}
			// The UI queue may have been delayed after the worker's final stat.
			// Recheck the alias at publication without keeping the Git process
			// or a canceled worker context alive on the UI thread.
			actual, err := physicalpath.Resolve(root)
			allowed = allowed && err == nil && fileIdentity(actual) == fileIdentity(physical)
			a.folderSessions[root] = allowed
		})
	}()
}
