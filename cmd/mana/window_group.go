// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi main.go mayoi.wins membership to MANA's single state
// owner. UI-thread only; a window must never acquire a separate Store writer.
package main

import (
	"errors"
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
	"slices"
)

type windowGroup struct {
	apps           []*application
	index          *sourcecontrol.Manager
	store          *workspace.Store
	quitting       bool
	openNative     func(*application)
	seed           *application
	emptyQuit      bool
	sessionsDirty  bool
	restoring      bool
	frames         []*nativeFrame
	layoutReady    bool
	layoutChanging bool
	pendingLayout  bool
	openPhysical   func(*application, int) *nativeFrame
	menu           *nativeMenuSnapshot
}

func (g *windowGroup) attach(a *application) error {
	if a == nil || a.store == nil {
		return errors.New("window needs the shared state owner")
	}
	if a.windows != nil && a.windows != g {
		return errors.New("window already belongs to another state owner")
	}
	if g.store != nil && g.store != a.store {
		return errors.New("windows must share one Store instance")
	}
	if g.index != nil && a.sourceIndex != nil && g.index != a.sourceIndex {
		return errors.New("windows must share one recovery manager")
	}
	if g.index == nil {
		g.index = a.sourceIndex
		if g.index == nil {
			g.index = &sourcecontrol.Manager{Dir: a.store.Root}
		}
	}
	a.sourceIndex = g.index
	g.store = a.store
	if !slices.Contains(g.apps, a) {
		g.apps = append(g.apps, a)
	}
	a.windows = g
	if g.seed == nil {
		g.seed = a
	}
	return nil
}

func (g *windowGroup) detach(a *application) error {
	if a == nil || a.windows != g {
		return nil
	}
	if a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.sourceBusyScope != "" {
		return errors.New("window still owns a file operation")
	}
	a.pruneTerminals()
	active := len(a.terminalLifetimes) > 0
	a.eachTerminal(func(s *sessionView) {
		if s.term != nil {
			select {
			case <-s.term.Done():
			default:
				active = true
			}
		} else if s.running {
			active = true
		}
	})
	if active {
		return errors.New("window terminals have not exited")
	}
	g.apps = slices.DeleteFunc(g.apps, func(w *application) bool { return w == a })
	a.windows = nil
	return nil
}

func (a *application) eachWindow(fn func(*application)) {
	if a.windows == nil {
		fn(a)
		return
	}
	for _, w := range a.windows.apps {
		fn(w)
	}
}
