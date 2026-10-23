package main

import (
	"fmt"
	"mana/internal/instance"
	"mana/internal/mayoi/launch"
	"slices"
)

type launchTarget struct {
	path         string
	line, column int
}

func (a *application) acceptLaunchRequest(request instance.Request) {
	a.launchReceived++
	if len(request.Paths) == 0 {
		target := a
		if a.windows != nil && a.windows.front() != nil {
			target = a.windows.front()
		}
		if target != a {
			target.launchReceived++
		}
		target.showLaunchWindow()
		return
	}
	received := map[*application]bool{a: true}
	for _, path := range request.Paths {
		target := launchTarget{path: path}
		if p := request.Position; p != nil && p.Path == path {
			target.line, target.column = p.Line, p.Column
		}
		owner := a
		if a.windows != nil {
			if existing := a.windows.ownerForPath(path); existing != nil {
				owner = existing
			} else if a.windows.front() != nil {
				owner = a.windows.front()
			}
		}
		if !received[owner] {
			owner.launchReceived++
			received[owner] = true
		}
		owner.showLaunchWindow()
		owner.launchFolders = append(owner.launchFolders, target)
		// The IPC callback may run in another window's update. A focused
		// destination still needs its own redraw to advance this queue.
		if owner != a {
			owner.post(func() {})
		}
	}
}
func (a *application) advanceLaunchRequests() {
	if len(a.launchFolders) == 0 || a.busy || a.scopeClose != nil || a.fileBusyRoot != "" || a.hunkBusyRoot != "" {
		return
	}
	for _, f := range a.files {
		if f.fileBatch != nil || len(f.opening) > 0 || f.layout != nil && f.layout.restoring {
			return
		}
	}
	if a.sourcePathLocked(a.launchFolders[0].path) {
		return
	}
	target := a.launchFolders[0]
	a.launchFolders = a.launchFolders[1:]
	if a.windows != nil {
		if owner := a.windows.ownerForPath(target.path); owner != nil && owner != a {
			owner.launchReceived++
			owner.launchFolders = append(owner.launchFolders, target)
			owner.showLaunchWindow()
			owner.post(func() {})
			return
		}
	}
	a.openLaunchTarget(target)
}

func (a *application) openLaunchTarget(target launchTarget) {
	path := target.path
	// A buffer already owned anywhere wins over directory inference. It may
	// be dirty or missing on disk, so do not stat/reload it before revealing.
	var owned *fileWorkspace
	best := 0
	for _, f := range a.files {
		if f.closed {
			continue
		}
		for _, d := range f.docs {
			if d.Untitled() || fileIdentity(d.Path()) != fileIdentity(path) {
				continue
			}
			score := 1
			if !f.loose && layoutPath(f.root, path) != "" {
				score = 2
			}
			if d.Dirty() {
				score = 3
			}
			if a.fileRoot() == f.root {
				score = 4
			}
			if score > best || score == best && (owned == nil || f.root < owned.root) {
				owned, best = f, score
			}
		}
	}
	if owned != nil {
		if owned.loose {
			a.openLooseFiles()
		} else {
			found := false
			for _, s := range a.sessions {
				if s.data.Dir == owned.root {
					a.selectSession(s)
					a.showFiles = true
					found = true
					break
				}
			}
			if !found {
				a.addProject(owned.root)
				a.selected = nil
				a.showFiles = true
				a.scmVisible = false
				a.keepActiveProject()
			}
		}
		col := a.fileOpenColumn(owned)
		at := 0
		if col != nil {
			at = slices.Index(col.orderedTabs(), col.activeTab()) + 1
		}
		a.beginFileBatch(owned, []string{path}, col, at, 0, false, false, nil, target.line, target.column)
		return
	}
	ownerRoot := ""
	var session *sessionView
	for _, root := range a.projects {
		if layoutPath(root, path) != "" && !a.workspaceClosed(root, root) && len(root) > len(ownerRoot) {
			ownerRoot = root
		}
	}
	for _, s := range a.sessions {
		if layoutPath(s.data.Dir, path) != "" && !a.workspaceClosed(s.data.Project, s.data.Dir) && len(s.data.Dir) > len(ownerRoot) {
			ownerRoot, session = s.data.Dir, s
		}
	}
	lookup := a.folderLookup()
	a.job("Opening launch target…", func() (func(), error) {
		if mapped, ok := lookup.rebase(path); ok {
			target.path = mapped
			return func() { a.requeueResolvedLaunch(target) }, nil
		}
		folders, files := launch.SplitPaths([]string{path})
		root := ""
		sessions := false
		var err error
		folder := len(folders) > 0
		if folder {
			root, sessions, err = lookup.resolve(path)
		} else if len(files) == 0 {
			err = fmt.Errorf("file or folder is unavailable: %s", path)
		} else {
			err = validateLocalFile(path)
			if err == nil && ownerRoot != "" {
				root, sessions, err = lookup.resolve(ownerRoot)
			}
		}
		return func() {
			if folder {
				a.switchFolder(root, sessions)
				return
			}
			if session != nil && slices.Contains(a.sessions, session) {
				a.selectSession(session)
				a.showFiles = true
			} else if root != "" && slices.Contains(a.projects, ownerRoot) {
				a.activateFolder(root, sessions)
			} else {
				a.openLooseFiles()
			}
			f := a.fileSpace()
			if f.layout != nil && f.layout.restoring {
				a.launchFolders = append([]launchTarget{target}, a.launchFolders...)
				return
			}
			col := a.fileOpenColumn(f)
			at := 0
			if col != nil {
				at = slices.Index(col.orderedTabs(), col.activeTab()) + 1
			}
			a.beginFileBatch(f, []string{path}, col, at, 0, false, false, nil, target.line, target.column)
		}, err
	})
}
