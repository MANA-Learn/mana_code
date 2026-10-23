// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi main.go launch and settings.Window identity/session
// restoration to MANA's physical frames, shared store and agent worktrees.
package main

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
)

func validFrameRoot(root string) bool {
	if root == "" || len(root) > 4096 || strings.ContainsRune(root, 0) || !filepath.IsAbs(root) && !remote.Is(root) {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}

func (g *windowGroup) ensureFrameID(a *application) {
	if a.nativeFrameID > 0 {
		return
	}
	used := map[int]bool{}
	for _, member := range g.apps {
		used[member.nativeFrameID] = true
	}
	if a.settings != nil {
		for _, saved := range a.settings.NativeFrames {
			used[saved.ID] = true
			used[saved.HostID] = true
		}
	}
	for id := 1; ; id++ {
		if !used[id] {
			a.nativeFrameID = id
			return
		}
	}
}

func (g *windowGroup) rememberNativeFrames() bool {
	if g.restoring || g.quitting || g.layoutChanging || g.front() == nil || g.seed == nil || g.seed.settings == nil {
		return false
	}
	var frames []settings.NativeFrame
	for _, a := range g.apps {
		if a.windowUnavailable() {
			continue
		}
		g.ensureFrameID(a)
		frame := settings.NativeFrame{ID: a.nativeFrameID, Projects: slices.Clone(a.projects), ActiveProject: a.project}
		frame.HostID = a.nativeHostID
		if a.nativeFrame != nil {
			frame.HostID = a.nativeFrame.id
		}
		if a.selected != nil {
			frame.ActiveSession = a.selected.data.ID
		}
		frames = append(frames, frame)
	}
	if reflect.DeepEqual(g.seed.settings.NativeFrames, frames) {
		return false
	}
	g.seed.settings.NativeFrames = frames
	return true
}

func (g *windowGroup) keepNativeFrames() {
	if g.rememberNativeFrames() {
		if err := g.seed.settings.PersistState(); err != nil {
			g.seed.reportError("Window state: " + err.Error())
		}
	}
}

// Startup only, before any native frame, watcher or document is created. Session
// views are partitioned, never recreated; disk worktrees and legacy layout state
// keep their identities. Restoring an SSH root does not initiate a connection.
func (g *windowGroup) restoreNativeFrames(seed *application, explicitRoot string) bool {
	if len(g.apps) != 1 || g.apps[0] != seed || seed.win != nil || len(seed.files) != 0 {
		return false
	}
	seed.ensureSettings()
	if len(seed.settings.NativeFrames) == 0 {
		return false
	}
	g.restoring = true
	defer func() { g.restoring = false }()
	oldProjects, oldSessions := slices.Clone(seed.projects), seed.sessions
	var frames []settings.NativeFrame
	owned, ids := map[string]bool{}, map[int]bool{}
	for _, saved := range seed.settings.NativeFrames {
		if len(frames) >= 128 {
			break
		}
		if saved.ID <= 0 || saved.ID > 1<<30 || ids[saved.ID] {
			continue
		}
		frame := settings.NativeFrame{ID: saved.ID, HostID: saved.HostID, ActiveSession: saved.ActiveSession}
		if frame.HostID <= 0 || frame.HostID > 1<<30 {
			frame.HostID = frame.ID
		}
		for _, root := range saved.Projects {
			if len(frame.Projects) >= 256 {
				break
			}
			if !validFrameRoot(root) || slices.Contains(seed.settings.ClosedProjects, root) {
				continue
			}
			identity := fileIdentity(root)
			if owned[identity] {
				continue
			}
			owned[identity] = true
			frame.Projects = append(frame.Projects, root)
			if fileIdentity(saved.ActiveProject) == identity {
				frame.ActiveProject = root
			}
		}
		ids[frame.ID] = true
		frames = append(frames, frame)
	}
	if len(frames) == 0 {
		return false
	}
	owners := map[string]*application{}
	for i, saved := range frames {
		a := seed
		if i > 0 {
			a = &application{store: seed.store, settings: seed.settings, agents: seed.agents, name: "New task", showFiles: true, explicitFolder: true}
			if err := g.attach(a); err != nil {
				panic(err)
			}
		}
		a.nativeFrameID = saved.ID
		a.nativeHostID = saved.HostID
		a.projects, a.sessions, a.selected = slices.Clone(saved.Projects), nil, nil
		a.project, a.projectRestorePending = saved.ActiveProject, ""
		a.restoredProjects = map[string]bool{}
		for _, root := range a.projects {
			owners[fileIdentity(root)] = a
			a.restoredProjects[root] = true
		}
	}
	// Preserve older/unpartitioned roots without opening closed projects again.
	for _, root := range oldProjects {
		if !owned[fileIdentity(root)] && !slices.Contains(seed.settings.ClosedProjects, root) {
			seed.projects = append(seed.projects, root)
			owners[fileIdentity(root)] = seed
			owned[fileIdentity(root)] = true
			seed.restoredProjects[root] = true
		}
	}
	for _, s := range oldSessions {
		a := owners[fileIdentity(s.data.Project)]
		if a == nil {
			a = seed
		}
		a.sessions = append(a.sessions, s)
	}
	for i, a := range g.apps {
		for _, s := range a.sessions {
			if s.data.ID == frames[i].ActiveSession && s.data.Project == a.project && !a.workspaceClosed(s.data.Project, s.data.Dir) {
				a.selected = s
				break
			}
		}
		if a.project != "" {
			a.showFiles = a.selected == nil
		}
	}
	if explicitRoot != "" {
		owner := owners[fileIdentity(explicitRoot)]
		if owner == nil {
			owner = seed
		}
		owner.addProject(explicitRoot)
		owner.selected, owner.showFiles = nil, true
		g.focus(owner)
	}
	return true
}
