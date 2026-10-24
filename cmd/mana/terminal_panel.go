// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Panel sizing, maximize/hide and top-edge splitter adapted from Mayoi
// cmd/mayoi/view.go main/splitter and panel.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA keeps the existing
// isolated session terminal and persists panel state per workspace.
package main

import (
	"maps"
	"math"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
)

func (a *application) terminalPanel(f *fileWorkspace) *settings.TerminalPanel {
	a.ensureSettings()
	if f.panel == nil {
		p := settings.TerminalPanel{Height: 230}
		if saved := a.settings.Sessions[f.root]; saved != nil && saved.TerminalPanel != nil {
			p = *saved.TerminalPanel
		}
		if math.IsNaN(float64(p.Height)) || math.IsInf(float64(p.Height), 0) || p.Height < 100 {
			p.Height = 230
		}
		p.Height = min(p.Height, 2000)
		f.panel = &p
	}
	return f.panel
}

func (a *application) keepTerminalPanel(f *fileWorkspace) {
	old := a.settings.Sessions
	next := maps.Clone(old)
	if next == nil {
		next = map[string]*settings.Session{}
	}
	s := settings.Session{}
	if previous := old[f.root]; previous != nil {
		s = *previous
	}
	p := *a.terminalPanel(f)
	s.TerminalPanel = &p
	next[f.root] = &s
	a.settings.Sessions = next
	if e := a.settings.PersistState(); e != nil {
		a.settings.Sessions = old
		a.reportError("Terminal layout: " + e.Error())
	}
}

func (a *application) toggleTerminalPanel() {
	if f := a.fileSpace(); f != nil {
		s := a.currentTerminal()
		if s == nil {
			a.newShell()
			return
		}
		if terminalColumn(f, s) != nil {
			a.terminalToPanel(f, s)
			return
		}
		p := a.terminalPanel(f)
		p.Hidden = !p.Hidden
		if p.Hidden {
			a.tabTerminal = false
		} else {
			a.scmVisible = false
			a.closePreferences()
			f.focusTerminal = true
			f.focusTerminalTarget = s
		}
		a.keepTerminalPanel(f)
	}
}

func (a *application) moveTerminalPanel() {
	if f := a.fileSpace(); f != nil {
		s := a.currentTerminal()
		if s == nil {
			a.newShell()
			return
		}
		if terminalColumn(f, s) != nil {
			a.terminalToPanel(f, s)
			return
		}
		p := a.terminalPanel(f)
		if p.Hidden {
			p.Hidden = false
			a.keepTerminalPanel(f)
		}
		a.scmVisible = false
		a.closePreferences()
		a.tabTerminal = !a.tabTerminal
		f.focusTerminal = true
		f.focusTerminalTarget = s
	}
}

func (a *application) toggleSessionFullscreen(s *sessionView) {
	f := a.fileSpace()
	if f == nil || s == nil || s.data.Dir != f.root {
		return
	}
	if terminalColumn(f, s) != nil {
		a.terminalToPanel(f, s)
		a.tabTerminal = true
	} else {
		f.panelTerminal = s
		a.tabTerminal = !a.tabTerminal
	}
	a.terminalPanel(f).Hidden = false
	f.focusTerminal = true
	f.focusTerminalTarget = s
	a.keyTerm = s
	a.keepTerminalPanel(f)
}

func (a *application) terminalPanelView(c *ui.Context, s *sessionView) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	owner := s
	s = a.panelSession(f, owner)
	if s == nil && len(f.terminals) == 0 && terminalColumn(f, owner) == nil {
		s = owner
	}
	if s == nil {
		a.terminalDropTray(c, f)
		return
	}
	if terminalColumn(f, s) != nil {
		return
	}
	p := a.terminalPanel(f)
	if p.Hidden {
		if a.tabDraggingTerminal {
			a.terminalDropTray(c, f)
			return
		}
		ui.Button(c, a.tr("Show terminal panel")).OnClick(a.toggleTerminalPanel)
		return
	}
	if !s.standalone {
		a.agentBar(c, s)
	}
	a.terminalPanelHeader(c, f, owner, s)
	_, h := c.Size()
	height := min(p.Height, max(h-420, 100))
	box := ui.Column(c.Key(s.data.ID + "-terminal")).Label(a.tr("Terminal panel drop area")).Background(a.pal.Panel).Radius(8).MinHeight(100).MinWidth(0).Shrink(0)
	a.takeTerminalDrop(box, f)
	if a.tabTerminal {
		box.Grow(1)
	} else {
		box.Height(height)
	}
	box.Children(func() {
		a.sessionTerminalView(c, f, s, nil)
		if !a.tabTerminal {
			handle := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(6).Cursor(ui.CursorResizeNS).Focusable().Label(a.tr("Resize terminal panel"))
			if handle.Hovered() || handle.Dragging() {
				handle.Background(accent.Alpha(0.35))
			}
			_, dy, held := handle.Dragged()
			changed := false
			if held && dy != 0 {
				p.Height = min(max(height-dy, 100), max(h-420, 100))
			}
			if handle.Shortcut(0, ui.KeyUp) {
				p.Height = min(height+10, max(h-420, 100))
				changed = true
			}
			if handle.Shortcut(0, ui.KeyDown) {
				p.Height = max(height-10, 100)
				changed = true
			}
			if changed || f.panelDragging && !held {
				a.keepTerminalPanel(f)
			}
			f.panelDragging = held
		}
	})
}

func (a *application) panelSession(f *fileWorkspace, owner *sessionView) *sessionView {
	candidates := append([]*sessionView{f.panelTerminal, owner}, f.terminals...)
	for _, s := range candidates {
		if !a.knownTerminal(s) || terminalColumn(f, s) != nil || s == owner && s.term == nil && !s.running {
			continue
		}
		return s
	}
	return nil
}
