// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Terminal identity follows Mayoi panel.go/keymap.go keyTerm, adapted to MANA's
// existing isolated agent owner and guarded transfer generations.
package main

import (
	"github.com/egoist/mygo/plugins/terminal"
	"mana/internal/sourcecontrol"
	"slices"
)

func (s *sessionView) terminalDirectory() string {
	if s.standalone && s.shellDirectory != "" {
		return s.shellDirectory
	}
	return s.data.Dir
}

func (a *application) knownTerminal(s *sessionView) bool {
	if s == nil {
		return false
	}
	if slices.Contains(a.sessions, s) {
		return true
	}
	if !s.standalone || s.data == nil {
		return false
	}
	f := a.files[s.data.Dir]
	return f != nil && !f.closed && slices.Contains(f.terminals, s)
}

func (a *application) eachTerminal(fn func(*sessionView)) {
	for _, s := range a.sessions {
		fn(s)
	}
	for _, f := range a.files {
		if !f.closed {
			for _, s := range f.terminals {
				fn(s)
			}
		}
	}
}

func (a *application) runningTerminalIn(root string) bool {
	running := false
	a.eachWindow(func(owner *application) {
		owner.pruneTerminals()
		for _, dir := range owner.terminalLifetimes {
			if sourcecontrol.WithinScope(dir, root) || sourcecontrol.WithinScope(root, dir) {
				running = true
			}
		}
		owner.eachTerminal(func(s *sessionView) {
			if s.running && s.data != nil && (sourcecontrol.WithinScope(s.terminalDirectory(), root) || sourcecontrol.WithinScope(root, s.terminalDirectory())) {
				running = true
			}
		})
	})
	return running
}

func (a *application) trackTerminal(root string, term *terminal.Terminal) {
	if term == nil {
		return
	}
	if a.terminalLifetimes == nil {
		a.terminalLifetimes = map[*terminal.Terminal]string{}
	}
	a.terminalLifetimes[term] = root
}

func (a *application) pruneTerminals() {
	for term := range a.terminalLifetimes {
		select {
		case <-term.Done():
			delete(a.terminalLifetimes, term)
		default:
		}
	}
}

func (a *application) sessionAttention(owner *sessionView) int {
	count := owner.attention
	a.eachTerminal(func(s *sessionView) {
		if s.standalone && s.owner == owner {
			count += s.attention
		}
	})
	return count
}

func (a *application) clearSessionAttention(owner *sessionView) {
	owner.attention = 0
	a.eachTerminal(func(s *sessionView) {
		if s.standalone && s.owner == owner {
			s.attention = 0
		}
	})
}

func (a *application) currentTerminal() *sessionView {
	root := a.fileRoot()
	if s := a.keyTerm; s != nil && s.data != nil && s.data.Dir == root && a.knownTerminal(s) {
		if !s.standalone && a.selected == s || s.standalone && (s.owner == nil || s.owner == a.selected) {
			return s
		}
	}
	if f := a.files[root]; f != nil && !f.closed {
		if col := f.currentColumn(); col != nil && col.terminalActive && a.knownTerminal(col.terminal) {
			return col.terminal
		}
		if a.knownTerminal(f.panelTerminal) {
			return f.panelTerminal
		}
	}
	return a.selected
}
