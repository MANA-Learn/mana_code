// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// followSVG/preview adapted from Mayoi cmd/mayoi/viewer.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA parses immutable buffer
// snapshots off the UI thread, with generation/closed-document guards.
package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
)

type svgState struct {
	enabled, seen, running bool
	version                uint64
	generation             atomic.Uint64
	timer                  *time.Timer
	svg                    *ui.SVG
	w, h                   float32
	err                    string
	view                   imageview.View
}

func isSVG(path string) bool { return strings.EqualFold(filepath.Ext(path), ".svg") }
func (s *svgState) cancel() {
	s.generation.Add(1)
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.seen = false
}
func (a *application) svgState(f *fileWorkspace, d *editor.Document) *svgState {
	if f.svg == nil {
		f.svg = map[*editor.Document]*svgState{}
	}
	s := f.svg[d]
	if s == nil {
		s = &svgState{}
		f.svg[d] = s
	}
	return s
}
func (a *application) activeSVG() *svgState {
	if a.scmVisible || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.selected != nil && !a.showFiles {
		return nil
	}
	if f, d := a.activeDocument(); d != nil && isSVG(d.Path()) {
		if s := f.svg[d]; s != nil && s.enabled {
			return s
		}
	}
	return nil
}
func (a *application) activeViewer() any {
	if v := a.activeImage(); v != nil {
		return v
	}
	if s := a.activeSVG(); s != nil {
		return s
	}
	return nil
}
func parseSVG(source string) (*ui.SVG, float32, float32, error) {
	if len(source) > 2<<20 {
		return nil, 0, 0, fmt.Errorf("SVG preview limit: 2 MiB; source remains editable")
	}
	s, e := ui.ParseSVG([]byte(source))
	if e != nil {
		return nil, 0, 0, e
	}
	w, h := s.Size()
	if w <= 0 || h <= 0 || w > 1_000_000 || h > 1_000_000 || math.IsNaN(float64(w)) || math.IsNaN(float64(h)) || math.IsInf(float64(w), 0) || math.IsInf(float64(h), 0) {
		return nil, 0, 0, fmt.Errorf("SVG requires a finite positive size of at most 1,000,000 DIPs")
	}
	return s, w, h, nil
}
func (a *application) followSVG(f *fileWorkspace, d *editor.Document, s *svgState) {
	if !s.enabled || f.closed {
		return
	}
	version := d.Version()
	if s.seen && s.version == version {
		return
	}
	s.seen, s.version = true, version
	gen := s.generation.Add(1)
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	source := d.Text()
	start := func() {
		if f.closed || !s.enabled || s.generation.Load() != gen || !f.containsDocument(d) {
			return
		}
		s.timer = nil
		if s.running {
			return
		}
		s.running = true
		go func() {
			img, w, h, e := parseSVG(source)
			a.post(func() {
				s.running = false
				if f.closed || !s.enabled || f.svg[d] != s || !f.containsDocument(d) {
					return
				}
				if s.generation.Load() != gen || d.Version() != version {
					s.seen = false
					a.followSVG(f, d, s)
					return
				}
				if e != nil {
					s.err = e.Error()
					return
				}
				s.err = ""
				s.svg, s.w, s.h = img, w, h
				s.view.SetSource(img, w, h)
			})
		}()
	}
	if s.svg == nil && !s.running {
		start()
	} else {
		s.timer = time.AfterFunc(250*time.Millisecond, func() { a.post(start) })
	}
}
func (a *application) svgView(c *ui.Context, f *fileWorkspace, d *editor.Document, s *svgState) {
	a.followSVG(f, d, s)
	ui.Column(c.Key(d.Path()+":svg-preview")).Basis(0).Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Clip().BorderWidth(0, 0, 0, 1).BorderColor(a.pal.Border).Padding(0, 0, 0, 8).Children(func() {
		ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf(a.tr("SVG PREVIEW · %g × %g"), s.w, s.h)).FontSize(10).TextColor(muted).Grow(1).MinWidth(0).SingleLine()
			ui.Button(c, a.tr("Zoom out SVG")).OnClick(func() { s.view.Zoom(-1) })
			ui.Text(c, s.view.Percent()).FontSize(10)
			ui.Button(c, a.tr("Zoom in SVG")).OnClick(func() { s.view.Zoom(1) })
			ui.Button(c, a.tr("Fit SVG")).OnClick(func() { s.view.Zoom(0) })
		})
		if s.err != "" {
			ui.Text(c, s.err).TextColor(amber)
		}
		if s.svg == nil {
			ui.Text(c, a.tr("Waiting for a valid SVG…")).TextColor(muted)
			return
		}
		pane := s.view.Render(c, a.pal, "SVG preview "+filepath.Base(d.Path())).Height(0).Grow(1).MinHeight(0)
		if pane.Focused() {
			a.keys.focus = placeViewer
		}
		if len(a.keys.mapping.Bindings) > 0 {
			input := func(ev ui.InputEvent) bool {
				if a.keyInput(ev, placeViewer) {
					return true
				}
				return s.view.Input(ev)
			}
			pane.HandleInput(input).HandleKeyFirst(input)
		}
	})
}
