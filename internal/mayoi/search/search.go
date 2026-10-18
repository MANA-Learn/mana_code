// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// isBinary is adapted from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/document.go. Remaining code is MANA's workspace search adapter.
package search

import (
	"bytes"
	"context"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/workspace"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

const MaxMatches = 20000

type Options struct {
	Query, Include, Exclude     string
	MatchCase, WholeWord, Regex bool
	Preview                     bool // Capture metadata is needed only for replacement previews.
}
type Match struct {
	groups                []int
	Start, End, Line, Col int
	Pre, Hit, Post        string
	Text                  string
}
type File struct {
	Path, Rel   string
	Matches     []Match
	Fingerprint [32]byte
}
type Result struct {
	Files          []File
	Count, Skipped int
	Limited        bool
}

// Run searches an indexed workspace and immutable copies of its dirty buffers.
// The extracted upstream matcher normalizes CRLF and reports rune columns.
func Run(ctx context.Context, root string, o Options, texts map[string]string) (Result, error) {
	var out Result
	re, err := compileQuery(o.Query, o.MatchCase, o.WholeWord, o.Regex)
	if err != nil {
		return out, err
	}
	if o.Query == "" {
		return out, nil
	}
	files := workspace.Index(root)
	known := map[string]bool{}
	for _, p := range files {
		known[p] = true
	}
	for p := range texts {
		if !known[p] {
			files = append(files, p)
		}
	}
	slices.Sort(files)
	includes, excludes := workspace.ParseGlobs(o.Include), workspace.ParseGlobs(o.Exclude)
	fold := foldQueryOf(o.Query, o.MatchCase, o.WholeWord, o.Regex)
	var next atomic.Int64
	var stopped atomic.Bool
	var wg sync.WaitGroup
	var mu sync.Mutex
	for range max(1, min(8, runtime.GOMAXPROCS(0), len(files))) {
		wg.Go(func() {
			for ctx.Err() == nil && !stopped.Load() {
				i := int(next.Add(1) - 1)
				if i >= len(files) {
					return
				}
				rel := files[i]
				if text, ok := texts[rel]; ok && len(text) > maxSearchBytes {
					continue
				}
				if !filepath.IsLocal(filepath.FromSlash(rel)) || (len(includes) > 0 && !includes.Match(rel)) || excludes.Match(rel) {
					continue
				}
				if _, buffer := texts[rel]; !buffer {
					if _, e := editor.ValidatePath(root, filepath.Join(root, filepath.FromSlash(rel))); e != nil {
						mu.Lock()
						out.Skipped++
						mu.Unlock()
						continue
					}
				}
				f := searchFileText(root, rel, texts, re, fold, MaxMatches+1, false, o.Preview)
				if f == nil {
					continue
				}
				mu.Lock()
				if out.Count >= MaxMatches {
					out.Limited = true
					stopped.Store(true)
					mu.Unlock()
					continue
				}
				dest := File{Path: f.path, Rel: f.rel, Fingerprint: f.fingerprint}
				for _, m := range f.matches {
					if out.Count >= MaxMatches {
						out.Limited = true
						stopped.Store(true)
						break
					}
					dest.Matches = append(dest.Matches, Match{groups: m.groups, Start: m.start, End: m.end, Line: m.line, Col: m.col, Pre: m.pre, Hit: m.hit, Post: m.post, Text: m.text})
					out.Count++
				}
				out.Files = append(out.Files, dest)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.SortFunc(out.Files, func(a, b File) int { return strings.Compare(a.Rel, b.Rel) })
	return out, ctx.Err()
}

// Derived from Mayoi cmd/mayoi/document.go's UTF-8/binary detection.
func isBinary(data []byte) bool {
	head := data[:min(len(data), 8000)]
	if bytes.IndexByte(head, 0) >= 0 {
		return true
	}
	if len(head) < len(data) && len(head) > 0 {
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
