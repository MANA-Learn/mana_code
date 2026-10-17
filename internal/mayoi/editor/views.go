// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Shared document/newEditor and splitRight view cloning adapted from Mayoi
// cmd/mayoi/document.go and columns.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Public IO state is shared.
package editor

import "slices"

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
	return &Document{editor: ed, documentState: d.documentState}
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

// ShowFrame follows Mayoi's shownFrame check when a tab or panel returns
// after the native TextArea was absent. The application's frame is per window.
func (d *Document) ShowFrame(frame uint64) {
	if d.shownFrame != 0 && frame > d.shownFrame+1 {
		d.resync = true
	}
	d.shownFrame = frame
}
