// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff projects.go frame,
// newFrame, activate and projectTabsChanged, adapted to MANA state ownership.
package main

import (
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type nativeFrame struct {
	g               *windowGroup
	id              int
	win             *mygo.Window
	tabs            []*application
	active          *application
	shown           *application
	merged, closing bool
	menu            *nativeMenuSnapshot
}

func (a *application) windowUnavailable() bool {
	return a.nativeClosed || a.nativeClosing || a.nativeFrame != nil && a.nativeFrame.closing
}

func (f *nativeFrame) add(a *application) {
	if !slices.Contains(f.tabs, a) {
		f.tabs = append(f.tabs, a)
	}
	a.nativeFrame, a.nativeHostID, a.win = f, f.id, f.win
	a.setPostWindow(f.win)
	if f.active == nil {
		f.active = a
	}
}
func (a *application) parkNativeProject() {
	a.blurred = true
	a.cancelCommandMacro()
	a.resetKeys()
	for _, f := range a.files {
		for _, d := range f.docs {
			d.Park()
		}
		for _, col := range f.columns {
			for _, d := range col.tabs {
				d.Park()
			}
		}
		if f.tree != nil {
			f.tree.SetIdle(true)
		}
		a.persistFileLayout(f)
	}
}
func (f *nativeFrame) activate(a *application) {
	if f.closing || !slices.Contains(f.tabs, a) {
		return
	}
	if f.active != a {
		if old := f.active; old != nil {
			old.autoSaveAll()
			old.parkNativeProject()
		}
		f.active = a
	}
	a.blurred = false
	for _, space := range a.files {
		if space.tree != nil {
			space.tree.SetIdle(false)
		}
	}
	f.g.focus(a)
	if f.win != nil {
		f.win.Update(func() {})
	}
}
func (f *nativeFrame) view(c *ui.Context) {
	for _, a := range slices.Clone(f.tabs) {
		a.services = c.Services()
		a.drainPosts()
		if a != f.active && !a.windowUnavailable() {
			a.advanceLaunchRequests()
		}
	}
	a := f.active
	if a == nil || f.closing {
		return
	}
	a.applyPalette(c)
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		if a.settings.ProjectTabs && len(f.tabs) > 1 {
			f.projectRailView(c)
		}
		ui.Column(c.Key(fmt.Sprintf("native-project-%d", a.nativeFrameID))).Grow(1).MinWidth(0).FillHeight().Children(func() { a.view(c) })
	})
	f.shown = a
	f.syncNativeMenu(a)
}

// Legacy project order remains the rail order after startup partitions its
// owners. MRU/focus order is independent and remains in NativeFrames.
func (g *windowGroup) orderProjectTabs() {
	if g.seed == nil || g.seed.settings == nil {
		return
	}
	order := g.seed.settings.ProjectOrder
	rank := func(a *application) int {
		best := len(order)
		for _, root := range a.projects {
			if at := slices.Index(order, root); at >= 0 && at < best {
				best = at
			}
		}
		return best
	}
	for _, f := range g.frames {
		slices.SortStableFunc(f.tabs, func(a, b *application) int { return rank(a) - rank(b) })
	}
}
func (g *windowGroup) newPhysicalFrame(a *application) *nativeFrame {
	id := a.nativeHostID
	if id <= 0 {
		id = a.nativeFrameID
	}
	if slices.ContainsFunc(g.frames, func(f *nativeFrame) bool { return f.id == id }) {
		used := map[int]bool{}
		for _, member := range g.apps {
			used[member.nativeFrameID] = true
		}
		for _, frame := range g.frames {
			used[frame.id] = true
		}
		for id = 1; used[id]; id++ {
		}
	}
	if g.openPhysical != nil {
		f := g.openPhysical(a, id)
		g.frames = append(g.frames, f)
		f.add(a)
		return f
	}
	f := &nativeFrame{g: g, id: id}
	key := fmt.Sprintf("mana:%x:%d", sha256.Sum256([]byte(a.store.Root)), id)
	f.win = mygo.NewWindow(mygo.WindowOptions{Title: "MANA Code · Prototype 0.42", Width: 1280, Height: 820, MinWidth: 640, MinHeight: 420, TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: &mygo.Point{X: 14, Y: 13}, StateKey: key, Content: ui.View(f.view)})
	g.frames = append(g.frames, f)
	f.add(a)
	f.win.OnFocus(func() {
		if f.active != nil {
			f.activate(f.active)
		}
	})
	f.win.OnBlur(func() {
		if a := f.active; a != nil {
			a.blurred = true
			a.resetKeys()
			if !g.quitting {
				a.autoSaveAll()
			}
		}
	})
	f.win.OnClose(func(e *mygo.CloseEvent) {
		if !f.prepareClose() {
			e.PreventDefault()
		}
	})
	f.win.OnClosed(func() {
		g.frames = slices.DeleteFunc(g.frames, func(other *nativeFrame) bool { return other == f })
		if f.merged {
			return
		}
		f.closing = true
		for _, a := range slices.Clone(f.tabs) {
			a.setPostWindow(nil)
			g.closedNative(a)
		}
	})
	return f
}

func (f *nativeFrame) prepareClose() bool {
	if f.merged {
		return true
	}
	for _, a := range f.tabs {
		if a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.sourceBusyScope != "" || a.anySaving() {
			a.allowQuit = false
			a.status = "Wait for file operations before closing."
			f.activate(a)
			return false
		}
		if !a.allowQuit && a.anyDirty() {
			a.quitPrompt = true
			f.activate(a)
			return false
		}
	}
	for _, a := range f.tabs {
		for _, space := range a.files {
			a.persistFileLayout(space)
		}
	}
	f.g.keepNativeFrames()
	return true
}

// Reparent the live applications, never their buffers, watches or PTYs.
func (g *windowGroup) syncProjectTabs() {
	if !g.layoutReady || g.layoutChanging || g.quitting {
		return
	}
	front := g.front()
	if front == nil || front.nativeFrame == nil {
		return
	}
	for _, a := range g.apps {
		if a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.anySaving() || a.scopeClose != nil {
			g.pendingLayout = true
			return
		}
	}
	g.pendingLayout = false
	g.layoutChanging = true
	defer func() { g.layoutChanging = false; g.keepNativeFrames() }()
	if front.settings.ProjectTabs {
		into := front.nativeFrame
		for _, from := range slices.Clone(g.frames) {
			if from == into || from.closing {
				continue
			}
			for _, a := range slices.Clone(from.tabs) {
				a.parkNativeProject()
				into.add(a)
			}
			from.tabs = nil
			from.active = nil
			from.merged = true
			if from.win != nil {
				from.win.Close()
			} else {
				g.frames = slices.DeleteFunc(g.frames, func(other *nativeFrame) bool { return other == from })
			}
		}
		into.activate(front)
	} else {
		for _, f := range slices.Clone(g.frames) {
			for _, a := range slices.Clone(f.tabs) {
				if a == f.active {
					continue
				}
				f.tabs = slices.DeleteFunc(f.tabs, func(other *application) bool { return other == a })
				a.parkNativeProject()
				a.nativeHostID = 0
				g.createNativeWindow(a)
				if a.win != nil {
					a.win.Show()
				}
			}
		}
		front.showLaunchWindow()
	}
}
