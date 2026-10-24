// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi search.go replaceInDoc/replaceMatches/replaceAllInFiles adapted from
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA freezes the search and replacement,
// protects overlapping workspaces, bounds plans and retains existing save CAS.
package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/find"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/search"
	"mana/internal/sourcecontrol"
)

type searchReplacePrompt struct {
	files                           []search.File
	options                         search.Options
	with                            string
	only, generation, count, closed int
}

// Mayoi view.go plural (used with occurrence/file).
func replacementPlural(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func (a *application) openReplaceInFiles() {
	a.openSearch()
	f := a.fileSpace()
	if f == nil {
		return
	}
	f.search.replacing = true
	f.search.options.Preview = true
	if d := f.active; d != nil {
		from, to := d.Selection()
		if from != to {
			text := d.Snapshot().Slice(from, to)
			if len(text) < 200 && !strings.Contains(text, "\n") {
				f.search.options.Query = text
				a.scheduleSearch(f)
			}
		}
	}
	f.search.input.Focus()
}

// Mayoi search.go matchPreview, with full-source capture expansion supplied
// by the worker so anchors and word boundaries survive snippet cropping.
func (a *application) searchMatchSpans(s *searchState, m search.Match) []ui.Span {
	pre := strings.TrimLeft(m.Pre, " \t")
	runes := []rune(pre)
	if len(runes) > 28 {
		pre = "…" + string(runes[len(runes)-28:])
	}
	oneLine := func(t string) string { return strings.ReplaceAll(strings.ReplaceAll(t, "\t", " "), "\n", "⏎") }
	spans := []ui.Span{{Text: oneLine(pre)}}
	old := ui.Span{Text: oneLine(m.Hit), Color: accent}
	if s.replacing {
		old.Strikethrough = true
		old.Background = a.pal.Removed.Alpha(.22)
		spans = append(spans, old)
		if with := search.PreviewReplacement(m, s.previewRE, s.with, s.options.Regex); with != "" {
			spans = append(spans, ui.Span{Text: oneLine(with), Background: a.pal.Added.Alpha(.22)})
		}
	} else {
		spans = append(spans, old)
	}
	return append(spans, ui.Span{Text: oneLine(m.Post)})
}

func (a *application) searchReplaceAllowed(f *fileWorkspace) error {
	if f == nil || f.closed || a.fileRoot() != f.root || a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || !sshOnline(f.root) {
		return errors.New("wait for file operations and reconnect before replacing")
	}
	if a.runningTerminalIn(f.root) {
		return errors.New("stop overlapping workspace terminals before replacing")
	}
	if len(f.opening) > 0 || f.layout != nil && f.layout.restoring {
		return errors.New("wait for files to finish opening")
	}
	for _, d := range f.docs {
		if d.Saving || d.ReadOnly() {
			return errors.New("wait for saves and file operations to finish")
		}
	}
	for _, other := range a.files {
		if other == f || other.closed || len(other.docs) == 0 && len(other.opening) == 0 {
			continue
		}
		if sourcecontrol.WithinScope(other.root, f.root) || sourcecontrol.WithinScope(f.root, other.root) {
			return errors.New("close overlapping file workspaces before replacing; their buffers stay protected")
		}
	}
	return nil
}

func (a *application) askSearchReplace(f *fileWorkspace, files []search.File, only int) {
	if err := a.searchReplaceAllowed(f); err != nil {
		a.reportError("Replace: " + err.Error())
		return
	}
	s := &f.search
	if s.running || s.err != "" || s.options.Query == "" || len(files) == 0 || s.key != fmt.Sprintf("%#v", s.options) {
		return
	}
	if only < -1 || only >= 0 && (len(files) != 1 || only >= len(files[0].Matches)) {
		return
	}
	if s.result.Limited && len(files) > 1 {
		a.reportError("Replace: search reached its result limit; narrow the query first")
		return
	}
	p := &searchReplacePrompt{files: slices.Clone(files), options: s.options, with: s.with, only: only, generation: s.generation}
	open := searchOpenDocuments(f)
	for i, file := range p.files {
		p.files[i].Matches = slices.Clone(file.Matches)
		n := len(file.Matches)
		if only >= 0 {
			n = 1
		}
		p.count += n
		if open[replacementPathKey(file.Path)] == nil {
			p.closed++
		}
	}
	if p.count > 0 {
		s.replacePrompt = p
	}
}

func replacementPathKey(p string) string {
	if host, path, ok := remote.Split(p); ok {
		return remote.Path(host, path)
	}
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

func searchOpenDocuments(f *fileWorkspace) map[string]*editor.Document {
	docs := make(map[string]*editor.Document, len(f.docs))
	for _, d := range f.docs {
		docs[replacementPathKey(d.Path())] = d
	}
	return docs
}

type openReplacement struct {
	doc     *editor.Document
	edits   []find.Edit
	version uint64
	n       int
}

func (a *application) performSearchReplace(f *fileWorkspace, p *searchReplacePrompt) {
	if f == nil || f.closed || p == nil || f.search.replacePrompt != p {
		return
	}
	if err := a.searchReplaceAllowed(f); err != nil {
		a.reportError("Replace: " + err.Error())
		return
	}
	if f.search.generation != p.generation || f.search.running {
		f.search.replacePrompt = nil
		a.reportError("Replace: search changed; refresh and confirm again")
		return
	}
	var open []openReplacement
	var closed []search.File
	size := 0
	docs := searchOpenDocuments(f)
	for _, file := range p.files {
		d := docs[replacementPathKey(file.Path)]
		if d == nil {
			closed = append(closed, file)
			continue
		}
		text := d.Text()
		edits, n, err := search.ReplacementEdits(text, file, p.options, p.with, p.only)
		if err != nil {
			f.search.replacePrompt = nil
			a.reportError("Replace: " + file.Rel + ": " + err.Error())
			return
		}
		size += len(text)
		for _, e := range edits {
			size += len(e.Text)
		}
		if size > 64<<20 {
			a.reportError("Replace: open-buffer plan exceeds 64 MiB; narrow the query")
			return
		}
		open = append(open, openReplacement{d, edits, d.Version(), n})
	}
	f.search.replacePrompt = nil
	n, changed := 0, 0
	for _, plan := range open {
		if err := plan.doc.ApplyEdits(plan.edits, plan.version); err != nil {
			a.reportError("Replace: " + err.Error())
			return
		}
		n += plan.n
		changed++
	}
	finish := func(failed []string) {
		summary := fmt.Sprintf("Replaced %s in %s", replacementPlural(n, "occurrence"), replacementPlural(changed, "file"))
		if len(failed) > 0 {
			summary += fmt.Sprintf(" · %s failed: %s", replacementPlural(len(failed), "file"), failed[0])
			a.reportError(summary)
		} else {
			a.status = summary
		}
		f.search.replaceResult = summary
		if f.scm != nil {
			f.scm.stale = true
		}
		a.scheduleSearch(f)
		for _, s := range a.sessions {
			if s.data.Dir == f.root {
				a.refreshSession(s)
			}
		}
	}
	if len(closed) == 0 {
		finish(nil)
		return
	}
	a.setBusy(true)
	a.lockSourceIndex(f, true)
	a.status = "Replacing workspace matches…"
	go func() {
		var failed []string
		count, filesChanged := 0, 0
		for _, file := range closed {
			k, err := search.ReplaceFile(f.root, file, p.options, p.with, p.only)
			if err != nil {
				failed = append(failed, file.Rel+": "+err.Error())
				continue
			}
			count += k
			filesChanged++
		}
		a.post(func() {
			a.setBusy(false)
			defer func() {
				if a.windows != nil {
					a.windows.reconcileSessions()
				}
			}()
			a.lockSourceIndex(f, false)
			n += count
			changed += filesChanged
			finish(failed)
		})
	}()
}

func (a *application) searchReplacePromptView(c *ui.Context, f *fileWorkspace) {
	if f == nil {
		return
	}
	p := f.search.replacePrompt
	if p == nil {
		return
	}
	ui.Column(c.Key("confirm-search-replace")).Padding(12).Gap(6).Background(panel).Border(1, amber).Children(func() {
		ui.Text(c, fmt.Sprintf(a.tr("Replace %s in %s?"), replacementPlural(p.count, "occurrence"), replacementPlural(len(p.files), "file"))).Bold()
		name := filepath.Base(f.root)
		if a.selected != nil && a.selected.data.Dir == f.root {
			name = a.selected.data.Name
		}
		ui.Text(c, a.tr("Workspace · ")+name).Tooltip(f.root).SingleLine().FontSize(11).TextColor(muted)
		ui.Text(c, a.tr("Open files change as one undo step each. Save them when ready.")).FontSize(11)
		if p.closed > 0 {
			ui.Text(c, fmt.Sprintf(a.tr("%s not open will be written now. Editor undo cannot restore those disk writes. Errors may leave a partial result."), replacementPlural(p.closed, "file"))).FontSize(11).TextColor(amber)
		}
		with := p.with
		if with == "" {
			with = "(delete matches)"
		}
		if len(with) > 200 {
			with = string([]rune(with)[:min(200, len([]rune(with)))]) + "…"
		}
		ui.Text(c, a.tr("Replace with: ")+with).FontSize(11).SingleLine()
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Button(c, a.tr("Cancel replacement")).OnClick(func() { a.cancelCommandMacro(); f.search.replacePrompt = nil })
			ui.Button(c, a.tr("Confirm replacement")).Disabled(a.busy || f.search.running).OnClick(func() { a.performSearchReplace(f, p) })
		})
	})
}
