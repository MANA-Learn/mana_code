// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi main.go launch (one app per project) to legacy MANA
// multi-project applications, before any files, monitors or PTYs exist.
package main

import "slices"

// Partition only at startup. A managed worktree alias remains with its source
// project's session owner; no callbacks of a running application are moved.
func (g *windowGroup) splitStartupProjects() bool {
	if len(g.frames) > 0 {
		return false
	}
	for _, a := range g.apps {
		if a.win != nil || a.watchContext != nil || len(a.files) > 0 {
			return false
		}
		for _, s := range a.sessions {
			if s.monitor != nil || s.term != nil || s.running {
				return false
			}
		}
	}
	wasRestoring := g.restoring
	g.restoring = true
	defer func() { g.restoring = wasRestoring }()
	changed := false
	for _, a := range slices.Clone(g.apps) {
		roots, views := slices.Clone(a.projects), a.sessions
		if len(roots) == 0 {
			a.sessions = slices.DeleteFunc(slices.Clone(views), func(s *sessionView) bool { return a.workspaceClosed(s.data.Project, s.data.Dir) })
			continue
		}
		g.ensureFrameID(a)
		host := a.nativeHostID
		if host <= 0 {
			host = a.nativeFrameID
		}
		keys := map[string]string{}
		for _, root := range roots {
			keys[fileIdentity(root)] = fileIdentity(root)
		}
		for _, root := range roots {
			for _, s := range views {
				base := fileIdentity(s.data.Project)
				if _, ok := keys[base]; ok && (fileIdentity(root) == fileIdentity(s.data.Dir) || layoutPath(s.data.Dir, root) != "") {
					keys[fileIdentity(root)] = base
					break
				}
			}
		}
		active := a.project
		if active == "" && a.projectRestorePending != "" {
			active = a.projectRestorePending
		}
		keep := keys[fileIdentity(active)]
		if keep == "" {
			keep = keys[fileIdentity(roots[0])]
		}
		owners := map[string]*application{keep: a}
		a.projects = nil
		a.sessions = nil
		a.nativeHostID = host
		for _, root := range roots {
			key := keys[fileIdentity(root)]
			owner := owners[key]
			if owner == nil {
				owner = &application{store: a.store, settings: a.settings, agents: a.agents, name: "New task", showFiles: true, explicitFolder: true, nativeHostID: host, project: root, restoredProjects: map[string]bool{}}
				if err := g.attach(owner); err != nil {
					panic(err)
				}
				g.ensureFrameID(owner)
				owners[key] = owner
				changed = true
			}
			owner.projects = append(owner.projects, root)
			if owner.restoredProjects == nil {
				owner.restoredProjects = map[string]bool{}
			}
			owner.restoredProjects[root] = true
		}
		selected := a.selected
		a.selected = nil
		for _, s := range views {
			owner := owners[keys[fileIdentity(s.data.Project)]]
			if owner == nil {
				// Closed sessions remain in the manifest. Reopening creates a fresh
				// view over that same ID/worktree instead of retaining a stale owner.
				if a.workspaceClosed(s.data.Project, s.data.Dir) {
					continue
				}
				owner = a
			}
			owner.sessions = append(owner.sessions, s)
			if s == selected {
				owner.selected = s
				owner.showFiles = false
			}
		}
		if active != "" && slices.Contains(a.projects, active) {
			a.project = active
			a.projectRestorePending = ""
		}
	}
	return changed
}
