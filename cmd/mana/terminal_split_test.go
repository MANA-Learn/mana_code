// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts fixed Mayoi columns.go splitRight and panel.go newTerminalTab,
// retaining MANA's agent generation and failure/ownership guards.
package main

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func TestTerminalSplitSSHStartsShellInRemoteDirectory(t *testing.T) {
	reviewNativeTerminal(t)
	h := sshtest.Start(t)
	if _, err := h.Conn.Run(nil, `cd "$1" && git init`, remoteRaw(h.Dir)); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, h.Dir)
	t.Cleanup(func() {
		for _, host := range a.sshHosts {
			host.unsubscribe()
		}
	})
	a.scmVisible, a.showFiles = false, true
	source := a.shellPlaceholder(f)
	a.terminalToColumn(f, source, a.terminalTargetColumn(f))
	tt.Frame()
	if !a.runCommand("view.splitRight") {
		t.Fatal("remote split unavailable")
	}
	pump(func() bool { return !a.busy })
	if len(f.columns) != 2 || len(f.terminals) != 2 || f.terminals[1].term == nil {
		t.Fatal("remote shell split failed", a.status)
	}
	fresh := f.terminals[1]
	cleanupShellProcess(t, fresh.term)
	// sshtest accepts pty-req but pipes the remote shell; unlike a real PTY,
	// its input has no terminal driver translating Enter's CR into LF.
	fresh.term.Send([]byte("printf '\\115\\101\\116\\101\\137\\123\\123\\110\\137\\123\\120\\114\\111\\124\\n'; pwd\n"))
	waitShellText(t, tt, fresh.term, "MANA_SSH_SPLIT")
	expectedDir := remoteRaw(h.Dir)
	// The Windows fixture's login shell reports a drive path, while its
	// batch host probe maps the same directory into Git Bash's /c namespace.
	if runtime.GOOS == "windows" && len(expectedDir) > 3 && expectedDir[0] == '/' && expectedDir[2] == '/' {
		expectedDir = strings.ToUpper(expectedDir[1:2]) + ":" + expectedDir[2:]
	}
	waitShellText(t, tt, fresh.term, expectedDir)
	if source.term != nil || source.running || fresh.data.Dir != h.Dir || a.activeTerminalTab() != fresh {
		t.Fatal("remote split changed source or directory")
	}
	h.Conn.Disconnect()
	count, weight := len(f.columns), f.currentColumn().weight
	a.splitTerminalRight(f, fresh)
	if len(f.columns) != count || len(f.terminals) != 2 || f.currentColumn().weight != weight {
		t.Fatal("offline SSH split changed layout")
	}
}

func TestTerminalSplitStartsFreshShellAndKeepsAgentVT(t *testing.T) {
	original, wire := reviewNativeTerminal(t)
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep unsaved split agent\n")
	agent := a.addSession(&workspace.Session{ID: "split-agent", Name: "Agent", Dir: f.root, Project: f.root})
	agent.term, agent.running, agent.generation, agent.attention = original, true, 9, 2
	from := f.currentColumn()
	a.terminalToColumn(f, agent, from)
	tt.Frame()
	if !a.runCommand("view.splitRight") {
		t.Fatal("terminal split unavailable")
	}
	pump(func() bool { return !a.busy })
	if len(f.columns) != 2 || len(f.terminals) != 1 {
		t.Fatal("split did not create shell column", a.status)
	}
	fresh := f.terminals[0]
	if fresh == agent || !fresh.standalone || fresh.term == nil || fresh.term == original || !fresh.running || fresh.data.Dir != f.root || fresh.owner != agent {
		t.Fatal("split did not create isolated shell", a.status)
	}
	cleanupShellProcess(t, fresh.term)
	if agent.term != original || agent.generation != 9 || agent.attention != 2 || !d.Dirty() || a.sourceIndexAllowed(f) {
		t.Fatal("split changed agent/buffer or bypassed index guard")
	}
	fresh.term.Send([]byte("echo MANA_FRESH_SPLIT_SHELL\r"))
	waitShellText(t, tt, fresh.term, "MANA_FRESH_SPLIT_SHELL")
	select {
	case input := <-wire.input:
		t.Fatalf("shell command reached agent %q", input)
	default:
	}
	a.focusFileColumn(-1)
	tt.Frame()
	tt.Type("z")
	select {
	case input := <-wire.input:
		if string(input) != "z" {
			t.Fatal(string(input))
		}
	case <-time.After(time.Second):
		t.Fatal("original agent lost input")
	}
	if original != agent.term || !fresh.running {
		t.Fatal("switching columns replaced terminal")
	}
}

func TestTerminalSplitFailureRestoresColumnWeightAndOriginalInput(t *testing.T) {
	original, wire := reviewNativeTerminal(t)
	a, f, d, tt, pump := keyEditor(t)
	s := a.shellPlaceholder(f)
	s.term, s.running, s.generation = original, true, 4
	from := f.currentColumn()
	a.terminalToColumn(f, s, from)
	d.SetText("keep unsaved failed split\n")
	weight := from.weight
	// Resolve no executable without spawning another program or calling a model.
	if runtime.GOOS == "windows" {
		t.Setenv("PATH", t.TempDir())
	} else {
		t.Setenv("SHELL", "/mana-no-such-shell")
	}
	a.splitTerminalRight(f, s)
	pump(func() bool { return !a.busy })
	if len(f.columns) != 1 || len(f.terminals) != 1 || f.currentColumn() != from || from.weight != weight || a.activeTerminalTab() != s || s.term != original || s.generation != 4 || !s.running || !d.Dirty() {
		t.Fatal("failed split damaged original state", a.status)
	}
	if !strings.Contains(a.status, "Terminal error:") {
		t.Fatal("failure not reported", a.status)
	}
	tt.Frame()
	tt.Type("q")
	select {
	case input := <-wire.input:
		if string(input) != "q" {
			t.Fatal(string(input))
		}
	case <-time.After(time.Second):
		t.Fatal("failed split lost original input")
	}
}

func TestTerminalSplitCapacityDoesNotMutateLayout(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	s := a.shellPlaceholder(f)
	col := f.currentColumn()
	a.terminalToColumn(f, s, col)
	for len(f.terminals) < 16 {
		a.shellPlaceholder(f)
	}
	a.splitTerminalRight(f, s)
	if len(f.columns) != 1 || len(f.terminals) != 16 || col.weight != 1 || a.busy {
		t.Fatal("terminal limit mutated layout")
	}
	for len(f.columns) < 8 {
		f.nextColumn++
		f.columns = append(f.columns, &fileColumn{id: f.nextColumn, weight: 1})
	}
	a.splitTerminalRight(f, s)
	if len(f.columns) != 8 || len(f.terminals) != 16 || col.weight != 1 || a.busy {
		t.Fatal("column limit mutated layout")
	}
}

func TestTerminalSplitLaunchResultRejectsClosedGeneration(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, _, _, pump := keyEditor(t)
	s := a.shellPlaceholder(f)
	called := false
	a.launchWithResult(s, []string{"mana-deliberately-missing-shell"}, func(bool) { called = true })
	a.closeShell(s)
	s.message = "closed generation"
	pump(func() bool { return !a.busy })
	if called || s.running || len(f.terminals) != 0 || s.message != "closed generation" {
		t.Fatal("late launch failure changed closed generation")
	}
}
