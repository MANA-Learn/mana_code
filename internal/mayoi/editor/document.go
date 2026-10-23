// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi, 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/document.go
// MANA adaptation: extracted local document model; disk fingerprint added for conflict detection.
package editor

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/highlight"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/theme"
	"mana/internal/mayoi/vfs"
	"path/filepath"
	"time"
	"unicode/utf8"
)

const maxOpenBytes = 64 << 20
const tabWidth = 4

var errBinary = errors.New("binary or invalid UTF-8 file")

type document struct {
	id             int
	path           string
	title          string
	buf            *ui.TextBuffer
	saved          uint64
	savedSnap      ui.TextSnapshot
	crlf, diskCRLF bool
	hl             *highlight.Highlighter
	indent         indentStyle
	hist           history
	widest         int
	widestVersion  uint64
	views          []*editor
	typist         *editor
	diskHash       [32]byte
	readOnly       bool
	notify         func()
}
type editor struct {
	*document
	font             fontMetrics
	measuredWidth    horizontalWidthCache
	style            settings.Prefs
	pal              *theme.Palette
	lines            ui.TextLines
	findMatches      [][2]int
	findCurrent      int
	findVersion      uint64
	vim              vimState
	vimEnabled       bool
	vimEngine        vimEngine
	sel              [2]int
	pending          *[2]int
	closers          []int
	resync           bool
	cmds             []func(*editor)
	vscroll, hscroll ui.ScrollState
	focusNext        bool
	caretSeen        bool
	parked           int
	frameAt          time.Time
	frame, pinFrame  uint64
	pinY             float32
	areaID           uint64
	shownFrame       uint64
	sticky           []int
	scopes           scopeCache
	win              *lineWindow
	winVersion       uint64
	stuck            stickyCache
	revealFrame      uint64
}

func newEditor(doc *document) *editor {
	d := &editor{document: doc, pending: &[2]int{0, 0}, focusNext: true, parked: -1}
	doc.views = append(doc.views, d)
	if doc.typist == nil {
		doc.typist = d
	}
	return d
}
func (d *document) main() *editor { return d.typist }
func (d *document) name() string {
	if d.path == "" {
		return d.title
	}
	return filepath.Base(d.path)
}
func (d *document) dirty() bool                      { return d.buf.Version() != d.saved || d.crlf != d.diskCRLF }
func (d *document) locked() bool                     { return d.readOnly }
func (d *editor) selectRange(start, end int, _ bool) { d.pending = &[2]int{start, end} }

// readDocument reads a file into a document.
func readDocument(id int, path string, notify func()) (*document, error) {
	info, err := vfs.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxOpenBytes {
		return nil, errors.New("file is too large to open")
	}
	data, err := vfs.ReadFileLimit(path, maxOpenBytes)
	if err != nil {
		return nil, err
	}
	if isBinary(data) {
		return nil, errBinary
	}
	diskHash := sha256.Sum256(data)
	crlf := bytes.Contains(data, []byte("\r\n"))
	if crlf {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	d := newDocument(id, path, string(data), highlight.New(highlight.Lexer(path), notify))
	d.notify = notify
	d.crlf, d.diskCRLF = crlf, crlf
	d.diskHash = diskHash
	return d, nil
}

// newDocument makes a document of text, clean, with the indentation its
// lines use.
func newDocument(id int, path, text string, hl *highlight.Highlighter) *document {
	d := &document{id: id, path: path, buf: ui.NewTextBuffer(text), hl: hl}
	d.markSaved()
	d.indent = detectIndent(d.buf.Snapshot(), path)
	d.measureWidest()
	return d
}

// isBinary reports whether data looks like something other than text: a
// NUL byte, or invalid UTF-8, in its first 8 KB.
func isBinary(data []byte) bool {
	head := data[:min(len(data), 8000)]
	if bytes.IndexByte(head, 0) >= 0 {
		return true
	}
	if len(head) < len(data) && len(head) > 0 {
		// A rune cut at the end of the head is not invalid.
		i := len(head) - 1
		for i > 0 && !utf8.RuneStart(head[i]) && len(head)-i < utf8.UTFMax {
			i--
		}
		if !utf8.FullRune(head[i:]) {
			head = head[:i]
		}
	}
	return !utf8.Valid(head)
}

// save writes the document to its path, beside it first and renamed, so
// that a failure keeps the old file.
func (d *document) save() error {
	snap, data := d.encode()
	if _, err := vfs.WriteFile(d.path, data, 0o644); err != nil {
		return err
	}
	d.wrote(snap, d.crlf)
	return nil
}

// encode returns the text to save and the bytes of it, with the line
// endings of the document.
func (d *document) encode() (ui.TextSnapshot, []byte) {
	snap := d.buf.Snapshot()
	var b bytes.Buffer
	b.Grow(snap.ByteLen())
	snap.WriteTo(&b)
	data := b.Bytes()
	if d.crlf {
		data = bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
	}
	return snap, data
}

// wrote marks the text snap, with line endings crlf, the file's.
func (d *document) wrote(snap ui.TextSnapshot, crlf bool) {
	d.savedSnap, d.saved = snap, snap.Version()
	d.diskCRLF = crlf
}

// measureWidest measures the longest line of the whole document.
func (d *document) measureWidest() {
	snap := d.buf.Snapshot()
	w := &widthCounter{}
	snap.WriteTo(w)
	d.widest = max(w.widest, w.col)
	d.widestVersion = snap.Version()
}

// widthCounter finds the longest line, in columns, of what is written to
// it.
type widthCounter struct{ col, widest int }

func (w *widthCounter) Write(p []byte) (int, error) {
	for i := 0; i < len(p); {
		c := p[i]
		switch {
		case c == '\n':
			w.widest = max(w.widest, w.col)
			w.col = 0
			i++
		case c == '\t':
			w.col += tabWidth - w.col%tabWidth
			i++
		case c < utf8.RuneSelf:
			w.col++
			i++
		default:
			_, n := utf8.DecodeRune(p[i:])
			w.col++
			i += n
		}
	}
	return len(p), nil
}

// columns returns how many columns s takes, with tabs to the next stop.
func columns(s string) int {
	col := 0
	for _, r := range s {
		if r == '\t' {
			col += tabWidth - col%tabWidth
		} else {
			col++
		}
	}
	return col
}
