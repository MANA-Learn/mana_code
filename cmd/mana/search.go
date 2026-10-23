// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Search preview/keep behavior adapts Mayoi search.go openMatch at the
// UPSTREAM.md pin; asynchronous fingerprints and refresh continuity are MANA.
package main

import (
	"context"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/find"
	"mana/internal/mayoi/search"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type searchRow struct{ file, match int }
type searchSelection struct {
	path, text string
	start, end int
	match      bool
}
type searchState struct {
	replacing           bool
	with, replaceResult string
	replacePrompt       *searchReplacePrompt
	previewKey          string
	previewRE           *regexp.Regexp
	options             search.Options
	key                 string
	versions            string
	generation          int
	timer               *time.Timer
	cancel              context.CancelFunc
	running             bool
	err                 string
	result              search.Result
	rows                []searchRow
	list                ui.ListState
	selected            int
	selection           *searchSelection
	input               ui.Handle
	watched             map[string]bool
}

func (a *application) openSearch() {
	a.closePreferences()
	a.scmVisible = false
	f := a.fileSpace()
	if f == nil {
		return
	}
	a.showFiles = true
	a.showSearch = true
	a.showFileSidebar(f)
	a.tabTerminal = false
	f.search.input.Focus()
	a.scheduleSearch(f)
}
func (a *application) finishOpen(f *fileWorkspace, d *editor.Document) {
	if cb := f.afterOpen[d.Path()]; cb != nil {
		delete(f.afterOpen, d.Path())
		cb(d)
	}
}
func (a *application) openAt(f *fileWorkspace, path string, cb func(*editor.Document), preview ...bool) {
	if f.afterOpen == nil {
		f.afterOpen = map[string]func(*editor.Document){}
	}
	f.afterOpen[path] = cb
	a.openFileRoot(f, path, "", preview...)
}
func (a *application) scheduleSearch(f *fileWorkspace) {
	if f.closed || f.loose {
		return
	}
	s := &f.search
	if s.timer != nil {
		s.timer.Stop()
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.generation++
	gen := s.generation
	key := fmt.Sprintf("%#v", s.options)
	changed := key != s.key
	s.key = key
	if s.options.Query == "" {
		s.result = search.Result{}
		s.rows = nil
		s.err = ""
		s.running = false
		return
	}
	s.running = true
	s.err = ""
	if changed {
		s.result = search.Result{}
		s.rows = nil
		s.selected, s.selection = 0, nil
	} else if s.selected >= 0 && s.selected < len(s.rows) {
		row := s.rows[s.selected]
		file := s.result.Files[row.file]
		anchor := &searchSelection{path: file.Path}
		if row.match >= 0 {
			m := file.Matches[row.match]
			anchor.start, anchor.end, anchor.text, anchor.match = m.Start, m.End, m.Text, true
		}
		s.selection = anchor
	}
	s.timer = time.AfterFunc(150*time.Millisecond, func() {
		a.post(func() {
			if !f.closed && s.generation == gen {
				a.startSearch(f, gen)
			}
		})
	})
}
func (a *application) startSearch(f *fileWorkspace, gen int) {
	s := &f.search
	options := s.options
	options.Preview = s.replacing
	texts := map[string]string{}
	for _, d := range f.docs {
		if d.Dirty() {
			rel, e := filepath.Rel(f.root, d.Path())
			if e == nil && filepath.IsLocal(rel) {
				texts[filepath.ToSlash(rel)] = d.Text()
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		result, err := search.Run(ctx, f.root, options, texts)
		a.post(func() { a.takeSearch(f, gen, result, err) })
	}()
}
func (a *application) takeSearch(f *fileWorkspace, gen int, r search.Result, err error) {
	s := &f.search
	if f.closed || gen != s.generation {
		return
	}
	s.running = false
	if err != nil {
		s.err = err.Error()
		return
	}
	s.result = r
	s.rows = nil
	s.selected = 0
	for i, file := range r.Files {
		s.rows = append(s.rows, searchRow{i, -1})
		for j := range file.Matches {
			s.rows = append(s.rows, searchRow{i, j})
		}
		dir := filepath.Dir(file.Path)
		if s.watched == nil {
			s.watched = map[string]bool{}
		}
		if !s.watched[dir] && len(s.watched) < 256 {
			f.tree.Watch(file.Path)
			s.watched[dir] = true
		}
	}
	if anchor := s.selection; anchor != nil {
		for i, row := range s.rows {
			file := r.Files[row.file]
			if file.Path != anchor.path || (row.match >= 0) != anchor.match {
				continue
			}
			if row.match >= 0 {
				m := file.Matches[row.match]
				if m.Start != anchor.start || m.End != anchor.end || m.Text != anchor.text {
					continue
				}
			}
			s.selected = i
			break
		}
		s.selection = nil
	}
}
func (a *application) openSearchRow(f *fileWorkspace, i int, preview ...bool) {
	s := &f.search
	if i < 0 || i >= len(s.rows) {
		return
	}
	row := s.rows[i]
	if row.match < 0 {
		return
	}
	file := s.result.Files[row.file]
	m := file.Matches[row.match]
	s.selected = i
	s.selection = &searchSelection{path: file.Path, text: m.Text, start: m.Start, end: m.End, match: true}
	a.openAt(f, file.Path, func(d *editor.Document) {
		a.selectSearchDrop(f, d, searchDropSelection{file.Fingerprint, m.Start, m.End, m.Text})
	}, preview...)
}
func (a *application) searchView(c *ui.Context, f *fileWorkspace) {
	s := &f.search
	previewKey := fmt.Sprintf("%#v", s.options)
	if s.previewKey != previewKey {
		s.previewKey = previewKey
		s.previewRE, _ = find.CompileQuery(s.options.Query, s.options.MatchCase, s.options.WholeWord, s.options.Regex)
	}
	ui.Column(c.Key("search:" + f.root)).FillWidth().Grow(1).MinHeight(0).Background(panel).Padding(8).Gap(8).Children(func() {
		ui.Text(c, "SEARCH").Bold()
		ui.Checkbox(c, &s.replacing, "Replace in files")
		s.options.Preview = s.replacing
		ui.Text(c, "Current workspace · includes unsaved buffers").FontSize(10).TextColor(muted)
		in := a.textInput(c, &s.options.Query).Label("Search workspace").Placeholder("Search text").Bind(&s.input)
		if in.Submitted() {
			a.scheduleSearch(f)
		}
		if s.replacing {
			a.textInput(c, &s.with).Label("Replace workspace matches with").Placeholder("Replace with (empty deletes)")
			ui.Button(c, "Replace all matches…").Disabled(a.busy || s.running || s.result.Count == 0 || s.result.Limited).OnClick(func() { a.askSearchReplace(f, s.result.Files, -1) })
		}
		if s.replaceResult != "" {
			ui.Text(c, s.replaceResult).FontSize(11).TextColor(amber)
		}
		ui.Row(c).Wrap().Gap(10).Children(func() {
			ui.Checkbox(c, &s.options.MatchCase, "Case")
			ui.Checkbox(c, &s.options.WholeWord, "Word")
			ui.Checkbox(c, &s.options.Regex, "Regex")
		})
		a.textInput(c, &s.options.Include).Label("Include files").Placeholder("Include: *.go, src/**")
		a.textInput(c, &s.options.Exclude).Label("Exclude files").Placeholder("Exclude: *_test.go")
		ui.Button(c, "Refresh search").OnClick(func() { a.scheduleSearch(f) })
		var versions strings.Builder
		for _, d := range f.docs {
			fmt.Fprintf(&versions, "%q:%d;", d.Path(), d.Version())
		}
		key := fmt.Sprintf("%#v", s.options)
		if key != s.key || versions.String() != s.versions {
			s.versions = versions.String()
			a.scheduleSearch(f)
		}
		summary := fmt.Sprintf("%d results in %d files", s.result.Count, len(s.result.Files))
		if s.running {
			summary = "Searching…"
		}
		if s.result.Limited {
			summary += " · limit reached"
		}
		if s.err != "" {
			summary = s.err
		}
		ui.Text(c, summary).FontSize(11).TextColor(amber)
		if s.result.Skipped > 0 {
			ui.Text(c, fmt.Sprintf("%d inaccessible or unsafe files skipped", s.result.Skipped)).FontSize(10).TextColor(muted)
		}
		s.list.Selected = &s.selected
		rows, result := s.rows, s.result // A stale-result click may schedule and clear the next search.
		list := ui.List(c, &s.list, len(rows), func(i int) {
			r := rows[i]
			file := result.Files[r.file]
			if r.match < 0 {
				header := ui.Row(c).Gap(4).AlignItems(ui.Center).Label("Drag search file " + file.Rel)
				a.dragWorkspaceFile(header, fileDrag{workspace: f, path: file.Path})
				header.Children(func() {
					ui.Text(c, file.Rel).Bold().SingleLine().FontSize(11).Grow(1).MinWidth(0)
					if s.replacing {
						a.iconButton(c, iconReplace, "Replace file: "+file.Rel).Disabled(a.busy || s.running).OnClick(func() { a.askSearchReplace(f, []search.File{file}, -1) })
					}
				})
				return
			}
			m := file.Matches[r.match]
			b := ui.Row(c.Key(fmt.Sprint(i))).Height(30).Gap(5).AlignItems(ui.Center)
			a.dragWorkspaceFile(b.Label(fmt.Sprintf("Drag search match %s:%d:%d", file.Rel, m.Line+1, m.Col+1)), fileDrag{workspace: f, path: file.Path, selection: &searchDropSelection{file.Fingerprint, m.Start, m.End, m.Text}})
			if b.DoubleClicked() {
				a.openSearchRow(f, i)
			} else if b.Clicked() {
				a.openSearchRow(f, i, true)
			}
			b.Children(func() {
				ui.Text(c, fmt.Sprintf("%d:%d", m.Line+1, m.Col+1)).Width(46).FontSize(10).TextColor(muted)
				ui.RichText(c, a.searchMatchSpans(s, m)...).FontSize(11).SingleLine().Grow(1).MinWidth(0)
				if s.replacing {
					a.iconButton(c, iconReplace, fmt.Sprintf("Replace match: %s:%d:%d", file.Rel, m.Line+1, m.Col+1)).Disabled(a.busy || s.running).OnClick(func() { a.askSearchReplace(f, []search.File{file}, r.match) })
				}
			})
		}).Grow(1).Focusable().Label("Search results")
		a.takeKeys(list, placeSearchResults)
		if f.focusTree && s.list.Focus(c) {
			f.focusTree = false
		}
		if list.Submitted() {
			a.openSearchRow(f, s.selected)
		}
	})
}
