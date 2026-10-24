// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/{symbols,quickopen}.go documentSymbols/quickSymbols.
// MANA scans immutable snapshots off the UI thread and rejects stale results.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/markdown"
	"mana/internal/mayoi/symbols"
	"mana/internal/mayoi/workspace"
	"strings"
	"unicode/utf8"
)

type symbolState struct {
	doc     *editor.Document
	version uint64
	path    string
	running bool
	items   []symbols.Symbol
	names   []string
}

func (a *application) followSymbols(f *fileWorkspace) {
	d := f.active
	if d == nil {
		return
	}
	s := &a.quickSymbols
	if s.doc == d && s.version == d.Version() && s.path == d.Path() {
		return
	}
	// One scan at a time; the next frame requests the current buffer on completion.
	if s.running {
		return
	}
	snap := d.Snapshot()
	path := d.Path()
	version := d.Version()
	*s = symbolState{doc: d, version: version, path: path, running: true}
	go func() {
		items := symbols.Find(snap, markdown.IsMarkdown(path))
		names := make([]string, len(items))
		for i, item := range items {
			names[i] = item.Name
		}
		a.post(func() {
			s.running = false
			if f.closed || d.Version() != version || d.Path() != path {
				s.doc = nil
				return
			}
			s.items, s.names = items, names
		})
	}()
}

func (a *application) symbolView(c *ui.Context, f *fileWorkspace) {
	a.followSymbols(f)
	s := &a.quickSymbols
	valid := f.active != nil && s.doc == f.active && s.version == f.active.Version() && s.path == f.active.Path() && !s.running
	query := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(a.quickQuery), "@"))
	var results []workspace.Match
	if valid {
		results = workspace.Fuzzy(s.names, query, 200)
	}
	choose := func(i int) {
		if !valid || i < 0 || i >= len(results) {
			return
		}
		sym := s.items[results[i].Index]
		d := f.active
		start, _ := d.Snapshot().LineRange(sym.Line)
		d.SelectKeepFocus(start+sym.Col, start+sym.Col+utf8.RuneCountInString(sym.Name))
		a.settingsOpen = false
		a.showFiles = true
		a.tabTerminal = false
		a.closeQuick()
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.9))
		if a.escapeOverlay(back) {
			a.closeQuick()
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label(a.tr("Go to Symbol")).Children(func() {
				in := a.textInput(c, &a.quickQuery).Label(a.tr("Go to Symbol")).Placeholder(a.tr("@ Declaration or Markdown heading")).AutoFocus()
				if in.Changed() {
					a.quickSelection = 0
				}
				if a.defaultShortcut(in, "picker.next", 0, ui.KeyDown) {
					a.quickSelection = min(a.quickSelection+1, len(results)-1)
				}
				if a.defaultShortcut(in, "picker.previous", 0, ui.KeyUp) {
					a.quickSelection = max(a.quickSelection-1, 0)
				}
				if in.Submitted() {
					choose(a.quickSelection)
				}
				switch {
				case f.active == nil:
					ui.Text(c, a.tr("Open a file to go to its symbols")).TextColor(muted)
				case s.running:
					ui.Text(c, a.tr("Reading declarations…")).TextColor(muted)
				case len(results) == 0:
					ui.Text(c, a.tr("No matching symbols")).TextColor(muted)
				}
				ui.Scroll(c).MaxHeight(380).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for i, m := range results {
							sym := s.items[m.Index]
							row := ui.ButtonBase(c.Key(fmt.Sprint(sym.Line))).Label(sym.Name).FillWidth().MinHeight(30).Padding(5, 8).Gap(10)
							if i == a.quickSelection {
								row.Background(a.pal.Active)
								row.ScrollIntoView()
							}
							if row.Clicked() {
								choose(i)
							}
							row.Children(func() {
								if query == "" && sym.Depth > 0 {
									ui.Box(c).Width(float32(min(sym.Depth, 24)) * 4)
								}
								ui.Text(c, a.tr(sym.Kind)).FontSize(11).TextColor(accent).Width(65)
								ui.Text(c, sym.Name).SingleLine()
								ui.Text(c, sym.Detail).FontSize(12).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
								ui.Text(c, fmt.Sprint(sym.Line+1)).FontSize(11).TextColor(muted)
							})
						}
					})
				})
				ui.Text(c, a.tr("↑ ↓ select · Enter go to · Esc close")).FontSize(11).TextColor(muted)
			})
		})
	})
}
