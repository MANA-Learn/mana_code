// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi view.go toggleSidebar/toggleSidebarRight/splitter adapted at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA state merges retain reviews.
package main

import (
	"maps"
	"math"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func (a *application) fileSidebarLayout(f *fileWorkspace) *settings.Layout {
	a.ensureSettings()
	if f.sidebar == nil {
		p := settings.DefaultLayout
		if previous := a.settings.Sessions[f.root]; previous != nil {
			p = previous.Layout
			if p.SidebarWidth == 0 {
				p.SidebarWidth = settings.DefaultLayout.SidebarWidth
			}
		}
		if math.IsNaN(float64(p.SidebarWidth)) || math.IsInf(float64(p.SidebarWidth), 0) {
			p.SidebarWidth = 248
		}
		p.Normalize(settings.DefaultLayout)
		f.sidebar = &p
	}
	return f.sidebar
}

func (a *application) toggleFileSidebar() {
	f := a.fileSpace()
	if f == nil {
		return
	}
	p := a.fileSidebarLayout(f)
	p.SidebarClosed = !p.SidebarClosed
	f.focusTree = false
	if p.SidebarClosed && f.active != nil {
		f.active.Focus()
	}
	a.keepFileSidebar(f)
}

func (a *application) showFileSidebar(f *fileWorkspace) {
	p := a.fileSidebarLayout(f)
	if !p.SidebarClosed {
		return
	}
	p.SidebarClosed = false
	a.keepFileSidebar(f)
}

// Sidebar edits can be saved while old file tabs are unavailable, without
// replacing those tabs with an empty snapshot.
func (a *application) keepFileSidebar(f *fileWorkspace) {
	a.ensureSettings()
	old := a.settings.Sessions
	next := maps.Clone(old)
	if next == nil {
		next = map[string]*settings.Session{}
	}
	state := settings.Session{}
	if previous := old[f.root]; previous != nil {
		state = *previous
	}
	state.Layout = *a.fileSidebarLayout(f)
	next[f.root] = &state
	a.settings.Sessions = next
	if e := a.settings.PersistState(); e != nil {
		a.settings.Sessions = old
		a.reportError("Sidebar layout: " + e.Error())
	}
}

func (a *application) fileSidebarView(c *ui.Context, f *fileWorkspace) {
	p := a.fileSidebarLayout(f)
	if p.SidebarClosed {
		return
	}
	ui.Column(c).Width(p.SidebarWidth).MinWidth(160).MaxWidthPercent(55).MinHeight(0).Shrink(0).Clip().Label(a.tr("Files sidebar")).Children(func() {
		a.fileSidebarHeader(c, f)
		a.fileSidebarContents(c, f)
		h := ui.Box(c).Absolute().Top(0).Bottom(0).Width(5).Cursor(ui.CursorResizeEW).Focusable().Label(a.tr("Resize files sidebar"))
		if a.settings.SidebarRight {
			h.Left(0)
		} else {
			h.Right(0)
		}
		if h.Hovered() || h.Dragging() {
			h.Background(accent.Alpha(.35))
		}
		dx, _, held := h.Dragged()
		if a.settings.SidebarRight {
			dx = -dx
		}
		changed := false
		if held && dx != 0 {
			p.SidebarWidth = min(max(p.SidebarWidth+dx, 160), 600)
		}
		if h.Shortcut(0, ui.KeyLeft) {
			if a.settings.SidebarRight {
				p.SidebarWidth += 10
			} else {
				p.SidebarWidth -= 10
			}
			changed = true
		}
		if h.Shortcut(0, ui.KeyRight) {
			if a.settings.SidebarRight {
				p.SidebarWidth -= 10
			} else {
				p.SidebarWidth += 10
			}
			changed = true
		}
		p.SidebarWidth = min(max(p.SidebarWidth, 160), 600)
		if changed || f.sidebarDragging && !held {
			a.keepFileSidebar(f)
		}
		f.sidebarDragging = held
	})
}
