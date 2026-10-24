// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/egoist/mygo/ui"
)

type attentionTarget struct {
	owner   *application
	session *sessionView
}

// Navigation observes pending work; acknowledgement is a separate action.
// Keep order independent of fileWorkspace's map iteration and span all owners.
func (a *application) attentionTargets() ([]attentionTarget, []*application) {
	owners := []*application{a}
	if a.windows != nil {
		owners = slices.Clone(a.windows.apps)
	}
	var targets []attentionTarget
	for _, owner := range owners {
		if owner == nil || owner.windowUnavailable() {
			continue
		}
		seen := map[*sessionView]bool{}
		add := func(s *sessionView) {
			if s == nil || s.data == nil || seen[s] || s.attention <= 0 || !owner.knownTerminal(s) {
				return
			}
			if !s.standalone && owner.workspaceClosed(s.data.Project, s.data.Dir) {
				return
			}
			seen[s] = true
			targets = append(targets, attentionTarget{owner, s})
		}
		for _, s := range owner.sessions {
			add(s)
		}
		for _, root := range slices.Sorted(maps.Keys(owner.files)) {
			f := owner.files[root]
			if f == nil || f.closed {
				continue
			}
			for _, s := range f.terminals {
				add(s)
			}
		}
	}
	return targets, owners
}

func (a *application) navigateAttention() {
	targets, owners := a.attentionTargets()
	if len(targets) == 0 {
		a.attentionCursor = nil
		a.status = "No sessions need attention."
		return
	}
	cursor := a.attentionCursor
	if cursor == nil {
		cursor = a.currentTerminal()
	}
	start := -1
	for i, target := range targets {
		if target.session == cursor {
			start = i
			break
		}
	}
	target := targets[(start+1)%len(targets)]
	owner, s := target.owner, target.session
	if s.standalone {
		if s.data.Dir == owner.looseID() {
			owner.openLooseFiles()
		} else {
			owner.project, owner.selected = s.data.Project, s.owner
		}
		owner.scmVisible, owner.showFiles = false, true
		f := owner.files[s.data.Dir]
		if col := terminalColumn(f, s); col != nil {
			// Reveal the existing tab without moving it or changing panel state.
			col.selectTab(columnTab{term: s})
			owner.tabTerminal = false
			owner.activateColumn(f, col, true)
			f.focusTerminal, f.focusTerminalTarget = true, s
		} else {
			owner.terminalToPanel(f, s)
		}
		owner.keepActiveProject()
	} else {
		owner.selectSession(s)
	}
	for _, app := range owners {
		if app != nil {
			app.attentionCursor = s
		}
	}
	owner.showLaunchWindow()
}

func (a *application) markTerminalHandled(s *sessionView) {
	if !a.knownTerminal(s) {
		return
	}
	s.attention = 0
	s.message = "Handled"
}

func (a *application) terminalAttentionAction(c *ui.Context, s *sessionView) {
	if s.attention > 0 {
		a.iconButton(c, iconCheck, fmt.Sprintf(a.tr("Mark terminal handled (%d)"), s.attention)).
			OnClick(func() { a.markTerminalHandled(s) })
	}
}
