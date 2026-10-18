// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from Mayoi internal/gitmarks/gitmarks.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA adds bounded blob reads,
// cancellation and identity/generation checks; comparison remains off the UI.
package gitmarks

import (
	"context"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/linediff"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

type Marks struct {
	Lines                                             []linediff.Kind
	Version                                           uint64
	Revision                                          uint64
	Hunks                                             []linediff.Hunk
	Root                                              string
	Dir                                               string
	base, of                                          []string
	loaded, loading, diffed, running, waiting, closed bool
	path                                              string
	generation                                        uint64
	started                                           time.Time
	cancel                                            context.CancelFunc
	timer                                             *time.Timer
}

const diffPause = 150 * time.Millisecond

func (g *Marks) Refresh(path string, snap ui.TextSnapshot, post func(func())) {
	if path == "" || g.closed {
		return
	}
	if g.path != path {
		g.HeadMoved()
		g.path = path
	}
	if !g.loaded && !g.loading {
		g.loading = true
		gen := g.generation
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		g.cancel = cancel
		go func() {
			defer cancel()
			r, err := git.OpenContext(ctx, filepath.Dir(path))
			var data []byte
			ok, root, dir := false, "", ""
			if err == nil {
				root = r.Root
				dir = r.Dir
				data, ok, err = r.ReadBlob("HEAD", path, 64<<20)
			}
			var base []string
			if err == nil && ok && utf8.Valid(data) && !strings.ContainsRune(string(data), '\x00') {
				base = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			}
			post(func() {
				g.loading = false
				if g.closed || g.generation != gen {
					return
				}
				g.cancel = nil
				g.loaded = true
				g.diffed = false
				g.Root = root
				g.Dir = dir
				if base != nil {
					g.base = base
				} else {
					g.base = nil
					g.Lines = nil
					g.Hunks = nil
					g.of = nil
				}
			})
		}()
	}
	if !g.loaded || g.base == nil || g.running || g.waiting || g.diffed && g.Version == snap.Version() {
		return
	}
	if wait := diffPause - time.Since(g.started); g.diffed && wait > 0 {
		g.waiting = true
		gen := g.generation
		g.timer = time.AfterFunc(wait, func() {
			post(func() {
				if gen == g.generation {
					g.waiting = false
				}
			})
		})
		return
	}
	g.running = true
	g.started = time.Now()
	base, gen := g.base, g.generation
	go func() {
		lines := strings.Split(snap.String(), "\n")
		hunks := linediff.Hunks(base, lines)
		marks := linediff.Marks(hunks, len(lines))
		post(func() {
			g.running = false
			if !g.closed && g.loaded && gen == g.generation {
				g.Revision++
				g.Lines, g.Hunks, g.of, g.Version, g.diffed = marks, hunks, base, snap.Version(), true
			}
		})
	}()
}

func (g *Marks) Base() []string { return g.of }
func (g *Marks) HeadMoved() {
	g.Revision++
	g.generation++
	g.loaded = false
	g.diffed = false
	g.waiting = false
	g.base, g.of, g.Lines, g.Hunks = nil, nil, nil, nil
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
}
func (g *Marks) Close() { g.closed = true; g.HeadMoved() }
