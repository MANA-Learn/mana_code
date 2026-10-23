// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Shared document/newEditor and splitRight view cloning adapted from Mayoi
// cmd/mayoi/document.go and columns.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Public IO state is shared.
package editor

import (
	"mana/internal/mayoi/settings"
	"math"
	"slices"
)

func (d *Document) takeTypingView() {
	d.observe()
	if d.typist != d.editor {
		d.hist.typing = false
		d.hist.group = groupNone
	}
	d.typist = d.editor
}

// Fork creates another cursor/scroll view over the same buffer and history.
// It does not reopen or copy disk contents.
func (d *Document) Fork() *Document {
	if d == nil || d.closed {
		return nil
	}
	ed := newEditor(d.document)
	ed.sel = d.sel
	ed.pending = &[2]int{d.sel[0], d.sel[1]}
	ed.vscroll.Y, ed.hscroll.X = d.vscroll.Y, d.hscroll.X
	ed.font, ed.style, ed.pal = d.font, d.style, d.pal
	ed.vimEnabled = d.vimEnabled
	return &Document{editor: ed, documentState: d.documentState, wrapOverride: d.WrapOverride(d.wrapGeneration), wrapGeneration: d.wrapGeneration}
}

func (d *Document) Primary() *Document { return d.primary }
func (d *Document) SameBuffer(other *Document) bool {
	return d != nil && other != nil && d.document == other.document
}
func (d *Document) ViewClosed() bool { return d.viewClosed || d.closed }

// CloseView releases only this view; Close releases the entire file buffer.
func (d *Document) CloseView() {
	if d.ViewClosed() {
		return
	}
	d.observe()
	d.viewClosed = true
	d.onViewChange = nil
	d.focusNext = false
	d.vscroll.CancelFocus()
	d.views = slices.DeleteFunc(d.views, func(v *editor) bool { return v == d.editor })
	if d.typist == d.editor {
		d.typist = nil
		if len(d.views) > 0 {
			d.typist = d.views[0]
		}
	}
}

func (d *Document) ClearFocus() { d.focusNext = false; d.vscroll.CancelFocus() }

// Park follows pinned Mayoi view.go hideEditor before reparenting its frame.
func (d *Document) Park() {
	d.revealFrame = 0
	d.resync = true
	d.ClearFocus()
}

func (d *Document) SetViewChangeListener(changed func()) { d.onViewChange = changed }

// ViewState/RestoreViewState adapt Mayoi rememberTabs/restoreEditor. Only
// file identity and view geometry are serialized, never unsaved text.
func (d *Document) ViewState() settings.Tab {
	sel := d.sel
	if d.pending != nil {
		sel = *d.pending
	}
	return settings.Tab{File: d.path, Sel: sel, ScrollX: d.hscroll.X, ScrollY: d.vscroll.Y, Wrap: d.wrapOverride}
}

func (d *Document) RestoreViewState(s settings.Tab) {
	d.revealFrame = 0
	d.wrapOverride = nil
	if s.Wrap != nil {
		w := *s.Wrap
		d.wrapOverride = &w
	}
	n := d.buf.Len()
	d.sel = [2]int{min(max(s.Sel[0], 0), n), min(max(s.Sel[1], 0), n)}
	d.pending = nil
	d.caretSeen = true
	d.resync = true
	d.parked = -1
	finite := func(v float32) float32 {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return 0
		}
		return min(max(v, 0), 10_000_000)
	}
	d.hscroll.X, d.vscroll.Y = finite(s.ScrollX), finite(s.ScrollY)
}

// Per-tab wrap follows Mayoi wrap.go: a global WordWrap change clears the
// view's choice, including views that were hidden when settings changed.
func (d *Document) SetWrapGeneration(gen int) {
	if d.wrapGeneration != gen {
		d.wrapOverride = nil
		d.wrapGeneration = gen
	}
}

func (d *Document) ToggleWrap() {
	w := !d.style.WordWrap
	d.wrapOverride = &w
	d.style.WordWrap = w
}

func (d *Document) WrapOverride(gen int) *bool {
	if d.wrapOverride == nil || d.wrapGeneration != gen {
		return nil
	}
	w := *d.wrapOverride
	return &w
}

func (d *Document) WordWrap() bool { return d.style.WordWrap }

// ShowFrame follows Mayoi's shownFrame check when a tab or panel returns
// after the native TextArea was absent. The application's frame is per window.
func (d *Document) ShowFrame(frame uint64) {
	if d.shownFrame != 0 && frame > d.shownFrame+1 {
		d.resync = true
	}
	d.shownFrame = frame
}
