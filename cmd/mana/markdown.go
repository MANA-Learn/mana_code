package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	md "mana/internal/mayoi/markdown"
	"sync/atomic"
	"time"
)

// Per-document previews follow Mayoi's debounce/generation/cache lifecycle.
// Workers receive immutable text and publish only into the same live buffer.
type markdownState struct {
	enabled, seen, running bool
	observed               uint64
	generation             atomic.Uint64
	timer                  *time.Timer
	preview                *md.Preview
	err                    string
}

func (m *markdownState) cancel() {
	m.generation.Add(1)
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.seen = false
}
func (a *application) markdownState(f *fileWorkspace, d *editor.Document) *markdownState {
	if f.previews == nil {
		f.previews = map[*editor.Document]*markdownState{}
	}
	m := f.previews[d]
	if m == nil {
		m = &markdownState{}
		f.previews[d] = m
	}
	return m
}
func (a *application) followMarkdown(f *fileWorkspace, d *editor.Document, m *markdownState) {
	if !m.enabled || f.closed {
		return
	}
	version := d.Version()
	if m.seen && m.observed == version {
		return
	}
	m.seen = true
	m.observed = version
	gen := m.generation.Add(1)
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	source, path, root := d.Text(), d.Path(), d.Root
	if len(source) > md.MaxBytes {
		m.preview = nil
		m.err = "Markdown preview limit: 2 MiB. The source remains editable."
		return
	}
	m.err = ""
	start := func() {
		if m.generation.Load() != gen || f.closed || !m.enabled || !f.containsDocument(d) {
			return
		}
		m.timer = nil
		if m.running {
			return
		}
		m.running = true
		previous := m.preview
		go func() {
			p := md.Parse(source, path, root, previous, func() bool { return m.generation.Load() == gen })
			a.post(func() {
				m.running = false
				if f.closed || !m.enabled || f.previews[d] != m || !f.containsDocument(d) {
					return
				}
				if m.generation.Load() != gen || d.Version() != version {
					m.seen = false
					a.followMarkdown(f, d, m)
					return
				}
				p.KeepPosition(m.preview)
				m.preview = p
			})
		}()
	}
	if m.preview == nil && !m.running {
		start()
	} else {
		m.timer = time.AfterFunc(250*time.Millisecond, func() { a.post(start) })
	}
}
func (a *application) markdownView(c *ui.Context, f *fileWorkspace, d *editor.Document, m *markdownState) {
	a.followMarkdown(f, d, m)
	ui.Column(c.Key(d.Path() + ":preview")).Grow(1).MinWidth(0).MinHeight(0).Background(panel).Children(func() {
		label := "MARKDOWN PREVIEW · buffer"
		if m.running || m.timer != nil {
			label += " · updating…"
		}
		ui.Text(c, label).FontSize(10).TextColor(muted).Padding(6)
		if m.err != "" {
			ui.Text(c, m.err).TextColor(amber)
			return
		}
		if m.preview == nil {
			ui.Text(c, a.tr("Loading Markdown…")).TextColor(muted)
			return
		}
		m.preview.ViewStyled(c, func(path string) {
			if d.Root != f.root {
				a.openFileRoot(f, path, d.Root)
			} else {
				a.openFile(f, path)
			}
		}, a.pal, a.settings.Prefs)
	})
}
