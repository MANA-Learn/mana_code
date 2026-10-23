// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/main.go
// showing/openFile routing. MANA adds MRU ownership and private-buffer priority.
package main

import "slices"

func (g *windowGroup) focus(a *application) {
	if a == nil || a.windowUnavailable() || a.windows != g {
		return
	}
	g.seed = a
	at := slices.Index(g.apps, a)
	if at <= 0 {
		g.keepNativeFrames()
		return
	}
	g.apps = slices.Delete(g.apps, at, at+1)
	g.apps = slices.Insert(g.apps, 0, a)
	g.keepNativeFrames()
}
func (g *windowGroup) front() *application {
	for _, a := range g.apps {
		if !a.windowUnavailable() {
			return a
		}
	}
	return nil
}

func (g *windowGroup) ownerForPath(path string) *application {
	var owner *application
	best, depth := 0, 0
	identity := fileIdentity(path)
	for _, a := range g.apps {
		if a.windowUnavailable() {
			continue
		}
		// A dirty document wins over containment or focus. Opening a CLI target
		// must reveal that document rather than read another copy from disk.
		for _, f := range a.files {
			if f.closed {
				continue
			}
			for _, d := range f.docs {
				if d.Untitled() || fileIdentity(d.Path()) != identity {
					continue
				}
				score := 3
				if d.Dirty() {
					score = 4
				}
				if score > best {
					owner, best = a, score
				}
			}
		}
		roots := slices.Clone(a.projects)
		for _, s := range a.sessions {
			if s.data != nil && !a.workspaceClosed(s.data.Project, s.data.Dir) {
				roots = append(roots, s.data.Dir)
			}
		}
		for _, root := range roots {
			if a.workspaceClosed(root, root) {
				continue
			}
			if fileIdentity(root) == identity {
				if best < 2 {
					owner, best, depth = a, 2, len(root)
				}
			} else if layoutPath(root, path) != "" && best < 2 && len(root) > depth {
				owner, best, depth = a, 1, len(root)
			}
		}
	}
	return owner
}

func (a *application) showLaunchWindow() {
	if a.windowUnavailable() {
		return
	}
	if a.nativeFrame != nil {
		a.nativeFrame.activate(a)
	}
	if a.windows != nil {
		a.windows.focus(a)
	}
	if a.win != nil {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
	}
}

// Reordering one window's projects must not drop a sibling's saved roots.
func (g *windowGroup) projectOrder(caller *application, previous []string) []string {
	return g.projectOrderRoots(caller.projects, previous)
}

func (g *windowGroup) projectOrderRoots(roots, previous []string) []string {
	all := map[string]bool{}
	for _, a := range g.apps {
		if !a.nativeClosed {
			for _, root := range a.projects {
				all[root] = true
			}
		}
	}
	used := map[string]bool{}
	var order []string
	next := 0
	appendRoot := func(root string) {
		if all[root] && !used[root] {
			order = append(order, root)
			used[root] = true
		}
	}
	for _, root := range previous {
		if slices.Contains(roots, root) {
			if next < len(roots) {
				appendRoot(roots[next])
				next++
			}
		} else {
			appendRoot(root)
		}
	}
	for _, root := range roots {
		appendRoot(root)
	}
	for _, a := range g.apps {
		for _, root := range a.projects {
			appendRoot(root)
		}
	}
	return order
}
