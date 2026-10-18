// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/search.go (local matching and previews).
// compileQuery is from cmd/mayoi/find.go at the same revision.
// MANA adaptation: standalone package, local files only; see UPSTREAM.md.
package search

import (
	"bytes"
	"crypto/sha256"
	"io"
	"mana/internal/mayoi/find"
	"mana/internal/mayoi/vfs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"
)

const (
	maxSearchBytes = 4 << 20
	previewBytes   = 240
)

// searchMatch is a match of search in a file. Its offsets are of the
// file's text with its lines ended by "\n", as a document holds it.
type searchMatch struct {
	groups     []int  // Relative capture offsets, bounded for replacement previews.
	start, end int    // byte offsets in the text
	text       string // the text matched
	line, col  int    // where it starts: its line, and runes into it, from 0
	// pre, hit and post are its line before it, the part of it on its
	// line, and the line after it, as far as they show.
	pre, hit, post string
}

// searchFile is a file search found matches in.
type searchFile struct {
	fingerprint [32]byte // MANA: reject stale result positions after opening.
	path        string   // absolute
	rel         string   // relative to the root, with slashes
	matches     []searchMatch
}

// searchFileText finds re in a file, or in its text in texts: nil when
// it finds nothing, unless partial, or when it cannot read the file, as
// one too large or binary. fold, when it is of a query, finds its
// matches as re does, quicker. It may run on any goroutine.
func searchFileText(root, rel string, texts map[string]string, re *regexp.Regexp, fold foldQuery, limit int, partial bool, preview ...bool) *searchFile {
	path := filepath.Join(root, filepath.FromSlash(rel))
	f := &searchFile{path: path, rel: rel}
	text, ok := texts[rel]
	if !ok {
		text, ok = readSearchText(path)
	}
	if ok {
		locs, folded := fold.matches(text, limit)
		if !folded {
			if len(preview) > 0 && preview[0] && re.NumSubexp() > 0 && re.NumSubexp() <= 32 {
				locs = re.FindAllStringSubmatchIndex(text, limit)
			} else {
				locs = re.FindAllStringIndex(text, limit)
			}
		}
		f.matches = matchesAt(text, locs)
		if re.NumSubexp() > 32 {
			for i := range f.matches {
				f.matches[i].groups = nil
			}
		}
		if len(f.matches) > 0 {
			f.fingerprint = sha256.Sum256([]byte(text))
		}
	}
	if len(f.matches) == 0 && !partial {
		return nil
	}
	return f
}

// readSearchText reads a file's text, its lines ended by "\n", false for
// a file too large, binary, or not to be read. It opens the file once and
// asks the open file for its size, which costs half the system calls of
// a stat by path then a read: most of a search's time.
func readSearchText(path string) (string, bool) {
	if vfs.IsRemote(path) {
		data, e := vfs.ReadFileLimit(path, maxSearchBytes)
		if e != nil || isBinary(data) {
			return "", false
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n"), true
	}
	// Not to wait on a FIFO, which the index may list through a link.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSearchBytes {
		return "", false
	}
	data := make([]byte, info.Size())
	n, err := io.ReadFull(f, data)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", false
	}
	data = data[:n]
	if isBinary(data) {
		return "", false
	}
	if bytes.Contains(data, []byte("\r\n")) {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	return string(data), true
}

// foldQuery is a query ignoring case, which finds its matches without
// regular expressions where it can: Go's ignoring case find no text
// quickly, and most of the files hold no match.
type foldQuery struct {
	needle string // in lower case; "" for a query that does not fold
	words  bool   // whole words, which it leaves to the expression
}

// foldQueryOf returns the foldQuery of a query, of none but one ignoring
// case of ASCII text alone, which folds so simply.
func foldQueryOf(query string, matchCase, word, regex bool) foldQuery {
	if matchCase || regex || query == "" {
		return foldQuery{}
	}
	for i := range len(query) {
		if query[i] >= utf8.RuneSelf {
			return foldQuery{}
		}
	}
	return foldQuery{strings.ToLower(query), word}
}

// foldBufs are buffers for texts in lower case, one a goroutine at a time.
var foldBufs = sync.Pool{New: func() any { return new([]byte) }}

// matches finds up to limit matches of q in text, as its expression
// does: true when it found them, false when the expression must, as for
// whole words, or for a text with the runes beyond ASCII that fold to
// ASCII letters. A text without q's needle has no matches.
func (q foldQuery) matches(text string, limit int) ([][]int, bool) {
	fold := q.needle
	if fold == "" {
		return nil, false
	}
	// The Kelvin sign and the long s fold to k and s, as (?i) folds them.
	if strings.ContainsAny(fold, "ks") && strings.ContainsAny(text, "\u212a\u017f") {
		return nil, false
	}
	bp := foldBufs.Get().(*[]byte)
	defer foldBufs.Put(bp)
	lower := append((*bp)[:0], text...)
	for i, b := range lower {
		if 'A' <= b && b <= 'Z' {
			lower[i] = b + 'a' - 'A'
		}
	}
	*bp = lower
	needle := []byte(fold)
	if !bytes.Contains(lower, needle) {
		return nil, true
	}
	if q.words {
		return nil, false
	}
	var locs [][]int
	for at := 0; len(locs) < limit || limit < 0; {
		i := bytes.Index(lower[at:], needle)
		if i < 0 {
			break
		}
		locs = append(locs, []int{at + i, at + i + len(needle)})
		at += i + len(needle)
	}
	return locs, true
}

// matchesAt are the matches of text at locs, the byte offsets of their
// starts and ends, in order, with what shows of their lines.
func matchesAt(text string, locs [][]int) []searchMatch {
	var out []searchMatch
	line, lineStart, at := 0, 0, 0 // the line of byte at, and where it starts
	for _, m := range locs {
		if m[0] == m[1] {
			continue // empty matches, as of ^ or a*
		}
		if n := strings.Count(text[at:m[0]], "\n"); n > 0 {
			line += n
			lineStart = at + strings.LastIndexByte(text[at:m[0]], '\n') + 1
		}
		at = m[0]
		lineEnd := len(text)
		if i := strings.IndexByte(text[m[0]:], '\n'); i >= 0 {
			lineEnd = m[0] + i
		}
		hitEnd := min(m[1], lineEnd)
		from := runeStart(text, max(lineStart, m[0]-previewBytes))
		to := runeStart(text, min(lineEnd, hitEnd+previewBytes))
		var groups []int
		if len(m) > 2 {
			groups = make([]int, len(m))
			for i, offset := range m {
				groups[i] = offset
				if offset >= 0 {
					groups[i] -= m[0]
				}
			}
		}
		out = append(out, searchMatch{
			groups: groups,
			start:  m[0], end: m[1], text: text[m[0]:m[1]],
			line: line, col: utf8.RuneCountInString(text[lineStart:m[0]]),
			pre: text[from:m[0]], hit: text[m[0]:hitEnd], post: text[hitEnd:to],
		})
	}
	return out
}

// runeStart moves i back to the start of the rune it is in.
func runeStart(s string, i int) int {
	for i > 0 && i < len(s) && !utf8.RuneStart(s[i]) {
		i--
	}
	return i
}

func compileQuery(query string, matchCase, word, regex bool) (*regexp.Regexp, error) {
	return find.CompileQuery(query, matchCase, word, regex)
}
