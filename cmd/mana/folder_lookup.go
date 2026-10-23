// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"path/filepath"
	"slices"
	"strings"

	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/physicalpath"
)

// folderLookup is an immutable UI snapshot plus a worker-owned metadata cache.
// Stored roots remain layout/session identities; physical paths only match them.
type folderLookup struct {
	roots, files []string
	stateFile    string
	physical     map[string]string
	fileScopes   map[string]string
	rootScopes   map[string]string
}

func (p *folderLookup) add(root string) {
	if root == "" || remote.Is(root) || !filepath.IsAbs(root) {
		return
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if strings.EqualFold(part, ".git") {
			return
		}
	}
	for _, old := range p.roots {
		if fileIdentity(old) == fileIdentity(root) {
			return
		}
	}
	p.roots = append(p.roots, root)
}

func (p *folderLookup) state(s *settings.Settings) {
	if s == nil {
		return
	}
	for _, root := range s.ProjectOrder {
		p.add(root)
	}
	var roots []string
	for root := range s.Sessions {
		roots = append(roots, root)
	}
	slices.Sort(roots)
	for _, root := range roots {
		p.add(root)
	}
}

func (a *application) folderLookup() *folderLookup {
	p := &folderLookup{physical: map[string]string{}, fileScopes: map[string]string{}, rootScopes: map[string]string{}}
	var clean []string
	a.eachWindow(func(owner *application) {
		if owner.windowUnavailable() {
			return
		}
		p.add(owner.project)
		for _, root := range owner.projects {
			p.add(root)
		}
		var roots []string
		for root := range owner.files {
			roots = append(roots, root)
		}
		slices.Sort(roots)
		for _, root := range roots {
			f := owner.files[root]
			if f.closed {
				continue
			}
			p.add(f.root)
			for _, d := range f.docs {
				if d.Untitled() || d.ViewClosed() || remote.Is(d.Path()) {
					continue
				}
				if physical := d.DiskPath(); physical != "" {
					p.fileScopes[d.Path()] = physical
				}
				if physical := d.DiskRoot(); physical != "" {
					key := fileIdentity(d.Root)
					if prior, ok := p.rootScopes[key]; ok && fileIdentity(prior) != fileIdentity(physical) {
						p.rootScopes[key] = "" // Conflicting opened identities must not select a root.
					} else if !ok {
						p.rootScopes[key] = physical
					}
				}
				if d.Dirty() {
					p.files = append(p.files, d.Path())
				} else {
					clean = append(clean, d.Path())
				}
			}
		}
	})
	p.files = append(p.files, clean...)
	if a.store != nil {
		for _, session := range a.store.Sessions {
			p.add(session.Project)
			p.add(session.Dir)
		}
		if a.settings == nil {
			p.stateFile = filepath.Join(a.store.Root, "settings.json")
		}
	}
	p.state(a.settings)
	return p
}

func (p *folderLookup) loadState() {
	if p.stateFile == "" {
		return
	}
	path := p.stateFile
	p.stateFile = ""
	s := settings.Load(path)
	if s.ReadState() == nil {
		p.state(s)
	}
}

func (p *folderLookup) canonical(path string) (string, error) {
	if value, ok := p.physical[path]; ok {
		return value, nil
	}
	value, err := physicalpath.Resolve(path)
	if err == nil {
		p.physical[path] = value
	}
	return value, err
}

func (p *folderLookup) resolve(path string) (string, bool, error) {
	root, sessions, err := resolveFolder(path)
	return p.matchFolder(root, sessions, err)
}

// Startup validates directory identity without waiting for Git. Capability is
// denied until the separate cancellable read completes after the window opens.
func (p *folderLookup) resolveForStartup(path string) (root, physical string, err error) {
	physical, err = resolveFolderLocation(path)
	root, _, err = p.matchFolder(physical, false, err)
	return root, physical, err
}

func (p *folderLookup) matchFolder(root string, sessions bool, err error) (string, bool, error) {
	if err != nil || remote.Is(root) {
		return root, sessions, err
	}
	p.loadState()
	for _, old := range p.roots {
		if fileIdentity(old) == fileIdentity(root) {
			return old, sessions, nil
		}
	}
	for _, old := range p.roots {
		// A saved name is not authority: a junction may have been retargeted
		// since another lookup in this worker snapshot.
		actual, e := physicalpath.Resolve(old)
		if e == nil {
			p.physical[old] = actual
		}
		if e == nil && p.matchesOpenedRoot(old, actual) && fileIdentity(actual) == fileIdentity(root) {
			return old, sessions, nil
		}
	}
	return root, sessions, nil
}

func (p *folderLookup) matchesOpenedRoot(root, actual string) bool {
	expected, pinned := p.rootScopes[fileIdentity(root)]
	return !pinned || expected != "" && fileIdentity(expected) == fileIdentity(actual)
}

// Match the parent, not the leaf: a private buffer can outlive its disk file.
// The ordinary file-validation path still runs for files that are not owned.
func (p *folderLookup) rebase(path string) (string, bool) {
	if remote.Is(path) || !filepath.IsAbs(path) {
		return path, false
	}
	p.loadState()
	parent, err := p.canonical(filepath.Dir(path))
	if err != nil {
		return path, false
	}
	key := filepath.Join(parent, filepath.Base(path))
	for _, owned := range p.files {
		if actual, pinned := p.fileScopes[owned]; pinned {
			if fileIdentity(actual) == fileIdentity(key) {
				return owned, true
			}
			continue
		}
		dir, e := p.canonical(filepath.Dir(owned))
		if e == nil && fileIdentity(filepath.Join(dir, filepath.Base(owned))) == fileIdentity(key) {
			return owned, true
		}
	}
	best, mapped := "", path
	for _, root := range p.roots {
		actual, e := p.canonical(root)
		if _, pinned := p.rootScopes[fileIdentity(root)]; pinned {
			// A worker cache cannot authorize a retargeted workspace.
			actual, e = physicalpath.Resolve(root)
		}
		if e != nil || !p.matchesOpenedRoot(root, actual) {
			continue
		}
		rel, e := filepath.Rel(actual, key)
		if e == nil && filepath.IsLocal(rel) && len(actual) > len(best) {
			best, mapped = actual, filepath.Join(root, rel)
		}
	}
	return mapped, fileIdentity(mapped) != fileIdentity(path)
}

func (a *application) requeueResolvedLaunch(target launchTarget) {
	owner := a
	if a.windows != nil {
		if found := a.windows.ownerForPath(target.path); found != nil {
			owner = found
		}
	}
	if owner != a {
		owner.launchReceived++
	}
	owner.launchFolders = append([]launchTarget{target}, owner.launchFolders...)
	owner.showLaunchWindow()
	if owner != a {
		owner.post(func() {})
	}
}
