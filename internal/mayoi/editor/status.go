// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff view.go
// statusBar's document metadata and indentation/line-ending actions.
package editor

import (
	"fmt"
	"mana/internal/mayoi/highlight"
)

type DocumentStatus struct {
	Position, Indentation, LineEndings, Language string
	Lines                                        int
	Selected                                     int
}

// StatusDetails uses the same visual columns and Vim cursor as Mayoi's bar.
// It reads the persistent snapshot without materializing the document.
func (d *Document) StatusDetails() DocumentStatus {
	snap := d.buf.Snapshot()
	caret := min(max(d.sel[1], 0), snap.Len())
	if d.vimEnabled && d.vim.mode.visual() {
		caret = vimCursor(d.editor, snap)
	}
	line := snap.LineAt(caret)
	start, _ := snap.LineRange(line)
	n := max(d.sel[0], d.sel[1]) - min(d.sel[0], d.sel[1])
	position := fmt.Sprintf("Ln %d, Col %d", line+1, columns(snap.Slice(start, caret))+1)
	if n > 0 {
		position += fmt.Sprintf(" (%d selected)", n)
	}
	ending := "LF"
	if d.crlf {
		ending = "CRLF"
	}
	return DocumentStatus{position, d.indent.String(), ending, highlight.DisplayName(d.hl.Lexer()), snap.LineCount(), n}
}

func (d *Document) FormatEditable() bool { return !d.ViewClosed() && !d.locked() }

// SetLineEndings changes the saved encoding choice, shared by all views.
// As in Mayoi it does not modify the normalized text snapshot or its undo stack.
func (d *Document) SetLineEndings(crlf bool) bool {
	if !d.FormatEditable() {
		return false
	}
	d.crlf = crlf
	return true
}

// SetIndentation reuses the original editing.go reindent operation, including
// its single undo step. Choosing a style alone never rewrites text.
func (d *Document) SetIndentation(tabs bool, size int, convert bool) bool {
	if !d.FormatEditable() || (size != 2 && size != 4 && size != 8) {
		return false
	}
	style := indentStyle{tabs: tabs, size: size}
	if convert {
		reindent(d.editor, style)
	} else {
		d.indent = style
	}
	d.Focus()
	return true
}
