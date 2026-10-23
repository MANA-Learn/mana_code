// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/workspace"
)

func TestAttentionQueueCyclesOwnersWithoutAcknowledging(t *testing.T) {
	for _, shared := range []bool{true, false} {
		t.Run(fmt.Sprint(shared), func(t *testing.T) {
			a, f, d, _, _ := keyEditor(t)
			d.SetText("private source 中文\n")
			peer, other, _ := routingPeer(t, a, t.TempDir())
			g := a.windows
			g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
			g.ensureFrameID(a)
			g.ensureFrameID(peer)
			frame := g.newPhysicalFrame(a)
			if shared {
				frame.add(peer)
			} else {
				g.newPhysicalFrame(peer)
			}
			agent := &sessionView{data: &workspace.Session{ID: "queue-agent", Name: "Agent", Dir: f.root, Project: f.root}}
			a.sessions, a.selected = append(a.sessions, agent), agent
			local, remote := a.shellPlaceholder(f), peer.shellPlaceholder(other)
			a.alert(agent, "agent needs review")
			a.alert(local, "local shell needs input")
			peer.alert(remote, "remote owner needs input")
			a.attentionCursor = agent
			g.focus(a)
			for _, want := range []*sessionView{local, remote, agent, local} {
				g.front().nextAttention()
				owner := a
				if want == remote {
					owner = peer
				}
				if g.front() != owner || owner.nativeFrame.active != owner || owner.attentionCursor != want {
					t.Fatal("next attention failed to cycle all pending owners")
				}
				if want.standalone && owner.currentTerminal() != want || !want.standalone && owner.selected != want {
					t.Fatal("wrong terminal or agent revealed")
				}
				if agent.attention != 1 || local.attention != 1 || remote.attention != 1 || d.Text() != "private source 中文\n" || !d.Dirty() {
					t.Fatal("navigation acknowledged pending work or changed a private buffer")
				}
			}
			a.markTerminalHandled(local)
			if local.attention != 0 || agent.attention != 1 || remote.attention != 1 {
				t.Fatal("terminal acknowledgement changed another target")
			}
			a.clearSessionAttention(agent)
			if agent.attention != 0 || remote.attention != 1 {
				t.Fatal("session acknowledgement crossed owner boundary")
			}
			peer.nativeClosed = true
			g.focus(a)
			a.nextAttention()
			if g.front() != a || a.status != "No sessions need attention." || remote.attention != 1 {
				t.Fatal("closed owner was revived or its pending work acknowledged")
			}
		})
	}
}

func TestTerminalAttentionRequiresExplicitHandlingInPanel(t *testing.T) {
	for _, width := range []int{360, 640, 1200} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a, f, d, tt, _ := keyEditor(t)
			first, _ := reviewNativeTerminal(t)
			second, _ := reviewNativeTerminal(t)
			one := &sessionView{standalone: true, data: &workspace.Session{ID: "pending-one", Name: "First", Dir: f.root, Project: f.root}, term: first, attention: 2}
			two := &sessionView{standalone: true, data: &workspace.Session{ID: "pending-two", Name: "Second", Dir: f.root, Project: f.root}, term: second, attention: 1}
			f.terminals, f.panelTerminal, a.keyTerm = []*sessionView{one, two}, one, one
			// Native windows have a verified 640-DIP minimum. Below it,
			// stress the handling control with the target already selected.
			if width < 640 {
				f.panelTerminal, a.keyTerm = two, two
			}
			d.SetText("keep private selection 中文 😀\n")
			tt.SetSize(width, 760)
			tt.Frame()
			if width >= 640 {
				if err := tt.Click("Second •"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if two.attention != 1 || one.attention != 2 || a.currentTerminal() != two {
				t.Fatalf("viewing changed pending state: one=%d two=%d selectedSecond=%v", one.attention, two.attention, a.currentTerminal() == two)
			}
			header, ok := tt.Find("Terminal panel header")
			button, visible := tt.Find("Mark terminal handled (1)")
			if !ok || !visible || button.X < header.X || button.Y < header.Y || button.X+button.W > header.X+header.W+1 || button.Y+button.H > header.Y+header.H+1 {
				t.Fatal("explicit handling action is clipped", header, button)
			}
			if dir := os.Getenv("MANA_TEST_SCREENSHOTS"); dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(filepath.Join(dir, fmt.Sprintf("attention-panel-%d.png", width)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, tt.Image())
				closeErr := file.Close()
				if err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			}
			if err := tt.Click("Mark terminal handled (1)"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if two.attention != 0 || one.attention != 2 || a.projectAttention(f.root) != 2 || !d.Dirty() || d.Text() != "keep private selection 中文 😀\n" {
				t.Fatal("handling did not clear only the selected terminal")
			}
		})
	}
}

func TestTerminalHandlingRejectsForeignAndClosedTargets(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	s := a.shellPlaceholder(f)
	a.alert(s, "pending")
	foreign := &sessionView{standalone: true, data: &workspace.Session{ID: "foreign", Dir: f.root}, attention: 1}
	a.markTerminalHandled(foreign)
	f.closed = true
	a.markTerminalHandled(s)
	if foreign.attention != 1 || s.attention != 1 {
		t.Fatal("stale handling changed an unavailable or foreign target")
	}
}

func TestAttentionRevealsExistingTerminalColumnWithoutMovingIt(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	term, _ := reviewNativeTerminal(t)
	s := a.shellPlaceholder(f)
	s.term, s.running, s.generation = term, true, 7
	col := a.terminalTargetColumn(f)
	a.terminalToColumn(f, s, col)
	col.locked = true
	col.selectTab(columnTab{doc: d})
	a.keyTerm = nil
	d.SetText("private locked-column draft\n")
	tt.Frame()
	before := slices.Clone(col.orderedTabs())
	panel, hidden := f.panelTerminal, a.terminalPanel(f).Hidden
	a.alert(s, "column needs attention")
	a.nextAttention()
	tt.Frame()
	if terminalColumn(f, s) != col || !col.locked || !col.terminalActive || a.activeTerminalTab() != s || a.currentTerminal() != s || !slices.Equal(before, col.orderedTabs()) {
		t.Fatal("attention moved or reordered the existing terminal tab")
	}
	if s.term != term || !s.running || s.generation != 7 || s.attention != 1 || f.panelTerminal != panel || a.terminalPanel(f).Hidden != hidden {
		t.Fatal("attention changed terminal lifetime, pending state or panel layout")
	}
	if err := tt.Click("Mark terminal handled (1)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.attention != 0 || terminalColumn(f, s) != col || !d.Dirty() || d.Text() != "private locked-column draft\n" {
		t.Fatal("column acknowledgement changed the layout or private editor")
	}
}

func TestTerminalHandlingCommandAndCustomShortcutKeepOtherPendingWork(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	one, two := a.shellPlaceholder(f), a.shellPlaceholder(f)
	one.attention, two.attention = 1, 2
	f.panelTerminal, a.keyTerm = one, one
	d.SetText("private keyboard draft 中文\n")
	if !a.runCommand("session.markTerminalHandled") || one.attention != 0 || two.attention != 2 {
		t.Fatal("command did not acknowledge only the current terminal")
	}
	if a.runCommand("session.markTerminalHandled") {
		t.Fatal("command remains enabled without pending work")
	}
	f.panelTerminal, a.keyTerm = two, two
	withKeys(t, a, `[{"key":"ctrl+alt+h","command":"session.markTerminalHandled"}]`)
	d.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyH)
	pump(func() bool { return two.attention == 0 })
	if two.attention != 0 || !d.Dirty() || d.Text() != "private keyboard draft 中文\n" {
		t.Fatal("custom acknowledgement shortcut changed the private document")
	}
	// A posted key must not acknowledge the terminal selected afterwards.
	one.attention, two.attention = 1, 2
	f.panelTerminal, a.keyTerm = one, one
	d.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyH)
	f.panelTerminal, a.keyTerm = two, two
	drained := false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if one.attention != 1 || two.attention != 2 {
		t.Fatal("queued acknowledgement applied to a different terminal")
	}
	f.panelTerminal, a.keyTerm = one, one
	d.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyH)
	one.generation++ // A replacement process is a different notification source.
	drained = false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if one.attention != 1 || two.attention != 2 || d.Text() != "private keyboard draft 中文\n" {
		t.Fatal("queued acknowledgement applied to a replacement generation")
	}
	f.panelTerminal, a.keyTerm = two, two
	f.closed, two.attention = true, 1
	if a.runCommand("session.markTerminalHandled") || two.attention != 1 {
		t.Fatal("command acknowledged an unavailable terminal")
	}
}
