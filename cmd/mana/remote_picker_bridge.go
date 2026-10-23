// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned theme.go dialogBack and view.go keycaps/caps to MANA.
package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *application) ownsRemotePick(r *remotePicker) bool {
	return r != nil && a.remotePick == r && r.open && !a.windowUnavailable()
}

// Invalidation and input use the same actor dispatch/key routing as the
// existing MANA controls. No native connection callback mutates UI state.
func (a *application) remotePickInvalidate() { a.post(func() {}) }

// The upstream invalidator coalesces frames. MANA's actor queue must not
// enqueue one timer for every rebuild: keep one outstanding update until
// its UI callback actually runs, including during a slow/failed connection.
func (a *application) scheduleRemotePickTick() {
	r := a.remotePick
	if !a.ownsRemotePick(r) || r.stage != pickConnecting || r.tick != nil {
		return
	}
	gen := r.tickGen
	r.tick = time.AfterFunc(time.Second-time.Since(r.since)%time.Second, func() {
		a.post(func() {
			if a.ownsRemotePick(r) && r.tickGen == gen {
				r.tick = nil
			}
		})
	})
}

func (a *application) stopRemotePickTick(r *remotePicker) {
	if r == nil {
		return
	}
	r.tickGen++
	if r.tick != nil {
		r.tick.Stop()
		r.tick = nil
	}
}
func (a *application) remotePickInput(in ui.Element) ui.Element {
	return a.takeKeys(in, placeInput)
}

func (a *application) remotePickBackdrop(c *ui.Context, label string) ui.Element {
	back := ui.Column(c).Absolute().Left(0).Right(0).Bottom(0).AlignItems(ui.Center).Modal().Label(label)
	r := a.remotePick
	if !r.appeared {
		r.appeared = true
		back.Animate("in", 0, 0)
	}
	k := back.Animate("in", 1, 130*time.Millisecond)
	return back.Top(-6 * (1 - k)).Opacity(k)
}

func (a *application) remotePickKeycaps(c *ui.Context, keys string) {
	var caps []string
	ascii := true
	for _, r := range keys {
		if r > 127 {
			ascii = false
			break
		}
	}
	if ascii && len(keys) > 1 && strings.ToLower(keys) == keys && !strings.ContainsAny(keys, "`") {
		caps = []string{keys}
	} else {
		for _, k := range keys {
			caps = append(caps, string(k))
		}
	}
	p := a.pal
	ui.Row(c).Gap(3).Shrink(0).Children(func() {
		for _, k := range caps {
			ui.Text(c, k).FontSize(11).TextColor(p.Muted).TextAlign(ui.Center).MinWidth(18).Height(18).Padding(1, 4, 0).Radius(4).Background(p.Hover).Border(1, p.Border)
		}
	})
}
