// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi panel.go startTerminal/spawnTerminal/newTerminal at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Shells retain MANA scope guards.
package main

import (
	"fmt"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
	"slices"
)

func (a *application) newShell() {
	f := a.fileSpace()
	if f == nil || f.closed || a.busy || !sshOnline(f.root) {
		return
	}
	if len(f.terminals) >= 16 {
		a.reportError("At most sixteen shell terminals per workspace")
		return
	}
	f.nextTerminal++
	s := &sessionView{standalone: true, owner: a.selected, data: &workspace.Session{
		ID: fmt.Sprintf("shell-%d", f.nextTerminal), Name: fmt.Sprintf("Shell %d", f.nextTerminal), Dir: f.root, Project: a.project}}
	f.terminals = append(f.terminals, s)
	f.panelTerminal, a.keyTerm = s, s
	a.terminalPanel(f).Hidden = false
	a.scmVisible = false
	f.focusTerminal = true
	command := shell("")
	if c, dir, ok := remote.Lookup(f.root); ok {
		command = c.TerminalCommand(dir)
	}
	a.launch(s, command)
}

func (a *application) closeShell(s *sessionView) {
	if s == nil || !s.standalone || !a.knownTerminal(s) {
		return
	}
	f := a.files[s.data.Dir]
	a.cancelTerminalTransfers(s)
	s.generation++
	s.running = false
	if s.term != nil {
		s.term.Close()
		s.term = nil
	}
	if col := terminalColumn(f, s); col != nil {
		col.terminalView.CancelFocus()
		col.terminal = nil
		col.terminalActive = false
	}
	f.terminals = slices.DeleteFunc(f.terminals, func(v *sessionView) bool { return v == s })
	if f.panelTerminal == s {
		f.panelTerminal = nil
		if len(f.terminals) > 0 {
			f.panelTerminal = f.terminals[len(f.terminals)-1]
		}
	}
	if a.keyTerm == s {
		a.keyTerm = nil
	}
	a.scheduleFileLayout(f)
}
