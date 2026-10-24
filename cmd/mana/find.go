// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/find.go: versioned async search, match navigation and replacement.
// MANA: per-document/worktree state and existing mutation guards.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	match "mana/internal/mayoi/find"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type findState struct {
	open, replacing, matchCase, word, regex bool
	query, with, key, err                   string
	matches                                 [][2]int
	cur                                     int
	version                                 uint64
	requestVersion                          uint64
	generation                              uint64
	running, stale                          bool
	re                                      *regexp.Regexp
	input                                   ui.Handle
}

func (f *fileWorkspace) finder(d *editor.Document) *findState {
	if f.find == nil {
		f.find = map[*editor.Document]*findState{}
	}
	s := f.find[d]
	if s == nil {
		s = &findState{cur: -1}
		f.find[d] = s
	}
	return s
}
func (a *application) openFind(replace bool) {
	a.scmVisible = false
	f := a.fileSpace()
	if f == nil || f.active == nil {
		return
	}
	a.settingsOpen = false
	a.showFiles = true
	a.showSearch = false
	a.tabTerminal = false
	d := f.active
	s := f.finder(d)
	from, to := d.Selection()
	if from != to {
		value := d.Snapshot().Slice(from, to)
		if len(value) < 200 && !strings.Contains(value, "\n") {
			s.query = value
		}
	}
	if !s.open {
		s.stale = true
	}
	s.open, s.replacing = true, replace || s.replacing
	s.input.Focus()
}
func (a *application) followFind(f *fileWorkspace, d *editor.Document, s *findState) {
	if !s.open || f.closed {
		return
	}
	key := fmt.Sprintf("%t|%t|%t|%s", s.matchCase, s.word, s.regex, s.query)
	if !s.stale && key == s.key && s.version == d.Version() {
		return
	}
	if s.running && !s.stale && key == s.key && s.requestVersion == d.Version() {
		return
	}
	s.generation++
	gen := s.generation
	s.key, s.stale, s.err = key, false, ""
	s.requestVersion = d.Version()
	s.matches = nil
	s.cur = -1
	d.SetFindMatches(nil, -1, d.Version())
	if s.query == "" {
		s.version = d.Version()
		return
	}
	re, e := match.CompileQuery(s.query, s.matchCase, s.word, s.regex)
	if e != nil {
		s.err = e.Error()
		s.version = d.Version()
		return
	}
	s.re = re
	if s.running {
		return
	}
	s.running = true
	snap := d.Snapshot()
	version := d.Version()
	go func() {
		matches := match.ScanMatches(re, snap)
		a.post(func() {
			s.running = false
			if f.closed || !f.containsDocument(d) || !s.open {
				return
			}
			if gen != s.generation || d.Version() != version {
				s.stale = true
				a.followFind(f, d, s)
				return
			}
			s.version, s.matches = version, matches
			if len(matches) > 0 {
				caret, _ := d.Selection()
				s.cur = sort.Search(len(matches), func(i int) bool { return matches[i][1] > caret })
				if s.cur == len(matches) {
					s.cur = 0
				}
				d.SelectKeepFocus(matches[s.cur][0], matches[s.cur][1])
			}
			d.SetFindMatches(matches, s.cur, version)
		})
	}()
}
func (a *application) stepFind(f *fileWorkspace, d *editor.Document, s *findState, by int) {
	a.followFind(f, d, s)
	if s.running || s.version != d.Version() || len(s.matches) == 0 {
		return
	}
	s.cur = (max(s.cur, 0) + by + len(s.matches)) % len(s.matches)
	d.SelectKeepFocus(s.matches[s.cur][0], s.matches[s.cur][1])
	d.SetFindMatches(s.matches, s.cur, s.version)
}
func (a *application) replaceFind(f *fileWorkspace, d *editor.Document, s *findState, all bool) {
	if a.busy || a.hunkBusyRoot == f.root || s.running || s.re == nil || s.version != d.Version() {
		return
	}
	ranges := slices.Clone(s.matches)
	if !all {
		if s.cur < 0 || s.cur >= len(ranges) {
			return
		}
		ranges = ranges[s.cur : s.cur+1]
	}
	if len(ranges) == 0 {
		return
	}
	snap, version, re, template := d.Snapshot(), d.Version(), s.re, match.ReplaceTemplate(s.with, s.regex)
	a.job("Preparing replacements…", func() (func(), error) {
		edits, e := match.Replacements(snap, re, ranges, template)
		return func() {
			if f.closed || !f.containsDocument(d) {
				return
			}
			if e == nil {
				e = d.ApplyEdits(edits, version)
			}
			if e != nil {
				a.reportError("Replace refused: " + e.Error())
			} else {
				a.status = fmt.Sprintf("Replaced %d occurrences · undo restores this edit", len(edits))
			}
			s.stale = true
			a.followFind(f, d, s)
		}, nil
	})
}
func (a *application) findView(c *ui.Context, f *fileWorkspace, d *editor.Document) {
	s := f.finder(d)
	if !s.open {
		return
	}
	a.followFind(f, d, s)
	ui.Column(c.Key(d.Path() + ":find")).Gap(6).Padding(8).Background(panel).Children(func() {
		row := ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center)
		if a.escapeOverlay(row) {
			s.open = false
			s.generation++
			d.SetFindMatches(nil, -1, d.Version())
			d.Focus()
		}
		row.Children(func() {
			input := a.textInput(c, &s.query).Label(a.tr("Find in document")).Bind(&s.input).MinWidth(160).Grow(1)
			if input.Changed() {
				s.stale = true
			}
			if input.Submitted() {
				a.stepFind(f, d, s, 1)
			}
			ui.Checkbox(c, &s.matchCase, a.tr("Case")).OnClick(func() { s.stale = true })
			ui.Checkbox(c, &s.word, a.tr("Word")).OnClick(func() { s.stale = true })
			ui.Checkbox(c, &s.regex, a.tr("Regex")).OnClick(func() { s.stale = true })
			ui.Text(c, fmt.Sprintf(a.tr("%d / %d"), max(0, s.cur+1), len(s.matches))).FontSize(11)
			ui.Button(c, a.tr("Previous match")).Disabled(s.running).OnClick(func() { a.stepFind(f, d, s, -1) })
			ui.Button(c, a.tr("Next match")).Disabled(s.running).OnClick(func() { a.stepFind(f, d, s, 1) })
			ui.Button(c, a.tr("Close find")).OnClick(func() { s.open = false; s.generation++; d.SetFindMatches(nil, -1, d.Version()); d.Focus() })
		})
		if s.replacing {
			ui.Row(c).Wrap().Gap(6).Children(func() {
				a.textInput(c, &s.with).Label(a.tr("Replace with")).MinWidth(160).Grow(1)
				disabled := a.busy || s.running || s.version != d.Version() || len(s.matches) == 0 || a.hunkBusyRoot == f.root
				ui.Button(c, a.tr("Replace match")).Disabled(disabled).OnClick(func() { a.replaceFind(f, d, s, false) })
				ui.Button(c, a.tr("Replace all in document")).Disabled(disabled).OnClick(func() { a.replaceFind(f, d, s, true) })
			})
		}
		if s.err != "" {
			ui.Text(c, s.err).TextColor(amber)
		} else if s.running {
			ui.Text(c, a.tr("Finding…")).FontSize(11).TextColor(muted)
		}
	})
}
