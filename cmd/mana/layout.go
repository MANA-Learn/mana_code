// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// rememberTabs/restoreTabs/restoreEditor/restoreExpanded adapted from Mayoi
// cmd/mayoi/columns.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// MANA uses guarded asynchronous reads, shared buffers and state-only writes.
package main

import (
	"context"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
	md "mana/internal/mayoi/markdown"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
)

type fileLayout struct {
	loaded, restoring, dirty, failed bool
	generation                       uint64
	saveVersion                      uint64
	timer                            *time.Timer
	cancel                           context.CancelFunc
	changed                          func()
	openDirs                         int
}

func (a *application) layoutState(f *fileWorkspace) *fileLayout {
	if f.layout == nil {
		f.layout = &fileLayout{openDirs: f.outline.Open.Len()}
		f.layout.changed = func() { a.scheduleFileLayout(f) }
	}
	return f.layout
}

func (a *application) bindLayoutView(f *fileWorkspace, d *editor.Document) {
	d.SetViewChangeListener(a.layoutState(f).changed)
}

func (a *application) scheduleFileLayout(f *fileWorkspace) {
	if f.closed || a.settings == nil || a.settings.Path() == "" || (a.win == nil && a.dispatch == nil) {
		return
	}
	s := a.layoutState(f)
	if s.restoring || s.failed {
		return
	}
	s.dirty = true
	s.saveVersion++
	version := s.saveVersion
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(250*time.Millisecond, func() {
		a.post(func() {
			if f.closed || s.saveVersion != version {
				return
			}
			s.timer = nil
			a.persistFileLayout(f)
		})
	})
}

func layoutPath(root, path string) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) && !remote.Is(path) {
		path = filepath.Join(root, filepath.FromSlash(path))
	}
	path = filepath.Clean(path)
	if remote.Is(root) && !remote.Within(root, path) {
		return ""
	}
	rel, e := filepath.Rel(root, path)
	if e != nil || !filepath.IsLocal(rel) || rel == "." {
		return ""
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return ""
		}
	}
	return path
}

func layoutRelative(root, path string) string {
	if layoutPath(root, path) == "" {
		return ""
	}
	rel, e := filepath.Rel(root, path)
	if e != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

func (a *application) snapshotFileLayout(f *fileWorkspace) ([]settings.Column, int, []string) {
	cols := make([]settings.Column, 0, max(1, len(f.columns)))
	appendColumn := func(tabs []*editor.Document, active *editor.Document, weight float32, locked bool) {
		cs := settings.Column{Active: -1, Weight: weight, Locked: locked}
		for _, d := range tabs {
			ts := d.ViewState()
			ts.Wrap = d.WrapOverride(a.settings.WrapGen)
			ts.File = layoutRelative(f.root, d.Path())
			if ts.File == "" {
				continue
			}
			if s := f.svg[d]; s != nil && s.enabled {
				ts.Preview = true
			}
			if m := f.previews[d]; m != nil && m.enabled {
				ts.Preview = true
			}
			if d == active {
				cs.Active = len(cs.Tabs)
			}
			cs.Tabs = append(cs.Tabs, ts)
		}
		cols = append(cols, cs)
	}
	column := 0
	if len(f.columns) > 0 {
		for _, col := range f.columns {
			appendColumn(col.tabs, col.active, col.weight, col.locked)
			for _, terminal := range columnTerminals(col) {
				cs := &cols[len(cols)-1]
				if col.terminalActive && col.terminal == terminal {
					cs.Active = len(cs.Tabs)
				}
				kind := ""
				if terminal.standalone {
					kind = "shell"
				}
				cs.Tabs = append(cs.Tabs, settings.Tab{Terminal: true, TerminalKind: kind})
			}
		}
		column = min(max(f.column, 0), len(cols)-1)
	} else if len(f.docs) > 0 {
		appendColumn(f.docs, f.active, 1, false)
	}
	if len(f.images) > 0 {
		if len(cols) == 0 {
			cols = append(cols, settings.Column{Active: -1, Weight: 1})
		}
		for _, v := range f.images {
			path := layoutRelative(f.root, v.path)
			if path == "" {
				continue
			}
			if f.activeImage == v {
				cols[column].Active = len(cols[column].Tabs)
			}
			cols[column].Tabs = append(cols[column].Tabs, settings.Tab{File: path})
		}
	}
	var expanded []string
	for path := range f.outline.Open.All() {
		if rel := layoutRelative(f.root, path); rel != "" {
			expanded = append(expanded, rel)
		}
	}
	slices.Sort(expanded)
	return cols, column, expanded
}

func (a *application) persistFileLayout(f *fileWorkspace) {
	if f.closed || f.layout == nil || f.layout.restoring || f.layout.failed || !f.layout.dirty {
		return
	}
	s := f.layout
	s.saveVersion++
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	cols, column, expanded := a.snapshotFileLayout(f)
	old := a.settings.Sessions
	next := maps.Clone(old)
	if next == nil {
		next = map[string]*settings.Session{}
	}
	state := settings.Session{}
	if previous := old[f.root]; previous != nil {
		state = *previous
	}
	state.Columns, state.Column, state.FileColumn, state.Expanded = cols, column, column, expanded
	if f.sidebar != nil {
		state.Layout = *f.sidebar
	}
	if i := slices.Index(f.columns, f.fileColumn); i >= 0 {
		state.FileColumn = i
	}
	next[f.root] = &state
	a.settings.Sessions = next
	if e := a.settings.PersistState(); e != nil {
		a.settings.Sessions = old
		a.reportError("File layout: " + e.Error())
		return
	}
	s.dirty = false
}

func (a *application) cancelLayoutRestore(f *fileWorkspace) {
	s := a.layoutState(f)
	keep := s.restoring || s.failed
	if !s.loaded && a.settings != nil {
		if previous := a.settings.Sessions[f.root]; previous != nil && len(previous.Columns) > 0 {
			keep = true
		}
	}
	s.loaded, s.restoring, s.failed = true, false, keep
	s.generation++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

type restoredFile struct {
	path  string
	doc   *editor.Document
	image *imageview.Image
	err   error
}

func (a *application) beginFileLayout(f *fileWorkspace) {
	s := a.layoutState(f)
	if s.loaded || s.restoring || f.closed || !sshOnline(f.root) {
		return
	}
	a.ensureSettings()
	previous := a.settings.Sessions[f.root]
	if previous == nil || len(previous.Columns) == 0 && len(previous.Expanded) == 0 || len(f.docs) > 0 || len(f.images) > 0 {
		s.loaded = true
		return
	}
	saved := *previous
	saved.Columns = slices.Clone(previous.Columns[:min(len(previous.Columns), 8)])
	for i := range saved.Columns {
		saved.Columns[i].Tabs = slices.Clone(saved.Columns[i].Tabs)
	}
	saved.Expanded = slices.Clone(saved.Expanded[:min(len(saved.Expanded), 256)])
	paths := []string{}
	seen := map[string]bool{}
	for i := range saved.Columns {
		cs := &saved.Columns[i]
		cs.Tabs = cs.Tabs[:min(len(cs.Tabs), 256)]
		for _, ts := range cs.Tabs {
			path := layoutPath(f.root, ts.File)
			if path != "" && !ts.Terminal && ts.Diff == "" && !seen[path] && len(paths) < 256 {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.restoring = cancel, true
	s.generation++
	gen, root := s.generation, f.root
	go func() {
		jobs := make(chan string, len(paths))
		results := make(chan restoredFile, 2)
		var workers sync.WaitGroup
		for range 2 {
			workers.Go(func() {
				for path := range jobs {
					if ctx.Err() != nil {
						continue
					}
					r := restoredFile{path: path}
					if imageview.IsImage(path) {
						r.image, r.err = imageview.Load(root, path)
					} else {
						r.doc, r.err = editor.Open(root, path, func() { a.post(func() {}) })
					}
					results <- r
				}
			})
		}
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
		go func() { workers.Wait(); close(results) }()
		files := map[string]restoredFile{}
		var bitmapBytes int64
		var bitmapOrder []string
		for result := range results {
			files[result.path] = result
			if result.image != nil {
				bitmapBytes += int64(result.image.Width) * int64(result.image.Height) * 4
				bitmapOrder = append(bitmapOrder, result.path)
				for bitmapBytes > 128<<20 && len(bitmapOrder) > 1 {
					path := bitmapOrder[0]
					bitmapOrder = bitmapOrder[1:]
					r := files[path]
					bitmapBytes -= int64(r.image.Width) * int64(r.image.Height) * 4
					r.image.Bitmap = nil
				}
			}
		}
		var expanded []string
		for _, rel := range saved.Expanded {
			if ctx.Err() != nil {
				break
			}
			path := layoutPath(root, rel)
			if path == "" {
				continue
			}
			if remote.Is(root) {
				if _, e := vfs.ResolveUnder(root, path, true); e == nil {
					expanded = append(expanded, path)
				}
			} else {
				base, e := filepath.EvalSymlinks(root)
				if e != nil {
					continue
				}
				actual, e := filepath.EvalSymlinks(path)
				if e != nil {
					continue
				}
				inside, e := filepath.Rel(base, actual)
				if e != nil || !filepath.IsLocal(inside) {
					continue
				}
				if info, e := os.Stat(path); e == nil && info.IsDir() {
					expanded = append(expanded, path)
				}
			}
		}
		a.post(func() {
			if f.closed || s.generation != gen || ctx.Err() != nil || len(f.docs) > 0 || len(f.images) > 0 {
				for _, r := range files {
					if r.doc != nil {
						r.doc.Close()
					}
				}
				return
			}
			a.applyFileLayout(f, saved, files, expanded, len(paths))
		})
	}()
}

func (a *application) applyFileLayout(f *fileWorkspace, saved settings.Session, files map[string]restoredFile, expanded []string, requested int) {
	s := f.layout
	seenDocs := map[string]bool{}
	seenImages := map[string]*imageTab{}
	var activeImage *imageTab
	var focused *fileColumn
	terminalRestored := false
	for i, cs := range saved.Columns {
		f.nextColumn++
		weight := cs.Weight
		if weight <= 0 || weight > 1_000_000 || math.IsNaN(float64(weight)) || math.IsInf(float64(weight), 0) {
			weight = 1
		}
		col := &fileColumn{id: f.nextColumn, weight: weight, locked: cs.Locked}
		for k, ts := range cs.Tabs {
			if ts.Terminal {
				if ts.TerminalKind == "shell" {
					if shell := a.shellPlaceholder(f); shell != nil {
						col.terminals = append(col.terminals, shell)
						if col.terminal == nil || k == cs.Active {
							col.terminal = shell
						}
						if k == cs.Active {
							col.terminalActive = true
						}
					}
					continue
				}
				if !terminalRestored {
					for _, s := range a.sessions {
						if s.data.Dir == f.root {
							if col.terminal == nil || k == cs.Active {
								col.terminal = s
							}
							col.terminals = append(col.terminals, s)
							if k == cs.Active {
								col.terminalActive = true
							}
							terminalRestored = true
							break
						}
					}
				}
				continue
			}
			if ts.Diff != "" {
				continue
			}
			path := layoutPath(f.root, ts.File)
			r, ok := files[path]
			if !ok || r.err != nil {
				continue
			}
			if r.doc != nil {
				if slices.ContainsFunc(col.tabs, func(d *editor.Document) bool { return d.Path() == path }) {
					continue
				}
				d := r.doc
				if seenDocs[path] {
					d = d.Fork()
				} else {
					seenDocs[path] = true
					f.docs = append(f.docs, d)
					f.tree.Watch(path)
				}
				d.SetWrapGeneration(a.settings.WrapGen)
				d.RestoreViewState(ts)
				a.bindLayoutView(f, d)
				col.tabs = append(col.tabs, d)
				if k == cs.Active {
					col.active = d
				}
				if ts.Preview {
					if isSVG(path) {
						a.svgState(f, d).enabled = true
					} else if md.IsMarkdown(path) {
						a.markdownState(f, d).enabled = true
					}
				}
			} else if r.image != nil {
				v := seenImages[path]
				if v == nil {
					v = &imageTab{path: path}
					if r.image.Bitmap != nil {
						v.image = r.image
						v.view.Set(r.image.Bitmap, r.image.Width, r.image.Height)
					}
					f.images = append(f.images, v)
					seenImages[path] = v
					f.tree.Watch(path)
				}
				if i == saved.Column && k == cs.Active {
					activeImage = v
				}
			}
		}
		if len(col.tabs) > 0 || col.locked || col.terminal != nil {
			if col.active == nil && len(col.tabs) > 0 {
				col.active = col.tabs[len(col.tabs)-1]
			}
			f.columns = append(f.columns, col)
			if i == saved.FileColumn && !col.locked {
				f.fileColumn = col
			}
			if i == saved.Column {
				focused = col
			}
		}
	}
	if len(f.columns) > 0 {
		if focused == nil {
			focused = f.columns[0]
		}
		a.activateColumn(f, focused, a.fileRoot() == f.root)
	}
	if activeImage != nil {
		a.selectImage(f, activeImage)
	}
	if len(f.columns) > 0 {
		a.fileOpenColumn(f)
	}
	trimImageCache(f)
	for _, path := range expanded {
		f.outline.Open.Add(path)
		f.tree.Load(path)
	}
	s.openDirs = f.outline.Open.Len()
	s.restoring, s.loaded = false, true
	s.cancel = nil
	s.failed = requested > 0 && len(f.docs)+len(f.images) == 0
	for _, d := range f.docs {
		a.checkDisk(f, d, false)
	}
	if !s.failed {
		a.scheduleFileLayout(f)
	}
	if a.fileRoot() == f.root {
		a.status = fmt.Sprintf("Restored %d file buffers and %d images", len(f.docs), len(f.images))
	}
}

func (a *application) fileLayoutBanner(c *ui.Context, f *fileWorkspace) {
	s := a.layoutState(f)
	if s.restoring {
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, "Restoring saved tabs…").TextColor(muted).Grow(1)
			ui.Button(c, "Cancel restoring tabs").OnClick(func() { a.cancelLayoutRestore(f) })
		})
	} else if s.failed {
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, "Saved tabs are not loaded; their layout is kept.").TextColor(muted).Grow(1)
			ui.Button(c, "Retry restoring tabs").OnClick(func() { s.failed, s.loaded = false, false; a.beginFileLayout(f) })
		})
	}
}
