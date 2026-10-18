package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/find"
	"mana/internal/mayoi/search"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type searchRow struct{ file, match int }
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
func (a *application) openAt(f *fileWorkspace, path string, cb func(*editor.Document)) {
	if f.afterOpen == nil {
		f.afterOpen = map[string]func(*editor.Document){}
	}
	f.afterOpen[path] = cb
	a.openFile(f, path)
}
func (a *application) scheduleSearch(f *fileWorkspace) {
	if f.closed {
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
	s.key = fmt.Sprintf("%#v", s.options)
	if s.options.Query == "" {
		s.result = search.Result{}
		s.rows = nil
		s.err = ""
		s.running = false
		return
	}
	s.running = true
	s.err = ""
	s.result = search.Result{}
	s.rows = nil
	s.selected = 0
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
}
func (a *application) openSearchRow(f *fileWorkspace, i int) {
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
	a.openAt(f, file.Path, func(d *editor.Document) {
		text := d.Text()
		if sha256.Sum256([]byte(text)) != file.Fingerprint || m.Start < 0 || m.End > len(text) || text[m.Start:m.End] != m.Text {
			a.status = "Search result changed; refreshing results."
			a.scheduleSearch(f)
			return
		}
		d.Select(utf8.RuneCountInString(text[:m.Start]), utf8.RuneCountInString(text[:m.End]))
	})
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
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, file.Rel).Bold().SingleLine().FontSize(11).Grow(1).MinWidth(0)
					if s.replacing {
						a.iconButton(c, iconReplace, "Replace file: "+file.Rel).Disabled(a.busy || s.running).OnClick(func() { a.askSearchReplace(f, []search.File{file}, -1) })
					}
				})
				return
			}
			m := file.Matches[r.match]
			b := ui.Row(c.Key(fmt.Sprint(i))).Height(30).Gap(5).AlignItems(ui.Center)
			if b.Clicked() {
				a.openSearchRow(f, i)
			}
			b.Children(func() {
				ui.Text(c, fmt.Sprintf("%d:%d", m.Line+1, m.Col+1)).Width(46).FontSize(10).TextColor(muted)
				ui.RichText(c, a.searchMatchSpans(s, m)...).FontSize(11).SingleLine().Grow(1).MinWidth(0)
				if s.replacing {
					a.iconButton(c, iconReplace, fmt.Sprintf("Replace match: %s:%d:%d", file.Rel, m.Line+1, m.Col+1)).Disabled(a.busy || s.running).OnClick(func() { a.askSearchReplace(f, []search.File{file}, r.match) })
				}
			})
		}).Grow(1)
		if list.Submitted() {
			a.openSearchRow(f, s.selected)
		}
	})
}
