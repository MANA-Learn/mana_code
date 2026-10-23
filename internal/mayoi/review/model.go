// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted helpers splitLines and hunkHeader from sorrycc/Mayoi
// 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/diffview.go and diffrows.go.
// MANA adapter: structured inputs, simplified headers, newline metadata.
package review

import (
	"crypto/sha256"
	"fmt"
	"mana/internal/mayoi/linediff"
	"strings"
)

type Input struct {
	Path, Old, New, Note string
	OldExists, NewExists bool
	Layer                string
}
type diffSide struct{ lines []string }
type diffFile struct {
	old, new diffSide
	open     map[int]bool
}

// Row is shared by both layouts so line alignment and folding follow Mayoi.
type Row struct {
	File     int
	Old, New int
	Kind     string
	Label    string
	Gap, N   int
	Changed  bool
	Hunk     int
	Peer     int // paired line on the other side in unified layout, -1 for none
}
type File struct {
	Input
	OldLines, NewLines     []string
	Hunks                  []linediff.Hunk
	TrailingNewlineChanged bool
}
type Model struct {
	Files          []File
	Split, Unified []Row
	Key            string
	DisplayColumns int // computed with the model, never by scanning every frame
}

// UnifiedLines reuses the imported row builder and an already computed hunk
// set for excerpts; it does not rerun the diff or apply display folding.
func UnifiedLines(f File) []Row {
	u, _ := lineRows(f.OldLines, f.NewLines, f.Hunks)
	out := make([]Row, 0, len(u))
	for _, r := range u {
		out = append(out, Row{Old: r.old, New: r.new, Kind: "line", Changed: r.changed(), Hunk: r.hunk, Peer: r.peer})
	}
	return out
}

func Build(inputs []Input, full bool, open map[string]bool) *Model {
	m := &Model{}
	hash := sha256.New()
	lastLayer := ""
	for _, in := range inputs {
		fmt.Fprintf(hash, "%q %q %q %q %q %v %v", in.Path, in.Layer, in.Old, in.New, in.Note, in.OldExists, in.NewExists)
		f := File{Input: in, OldLines: splitLines(in.Old, in.OldExists), NewLines: splitLines(in.New, in.NewExists)}
		for _, lines := range [][]string{f.OldLines, f.NewLines} {
			for _, line := range lines {
				m.DisplayColumns = max(m.DisplayColumns, displayColumns(line))
			}
		}
		f.Hunks = linediff.Hunks(f.OldLines, f.NewLines)
		f.TrailingNewlineChanged = in.OldExists && in.NewExists && strings.HasSuffix(in.Old, "\n") != strings.HasSuffix(in.New, "\n")
		i := len(m.Files)
		m.Files = append(m.Files, f)
		if in.Layer != "" && in.Layer != lastLayer {
			section := Row{File: i, Old: -1, New: -1, Kind: "section", Label: in.Layer + " changes", Peer: -1}
			m.Split = append(m.Split, section)
			m.Unified = append(m.Unified, section)
		}
		lastLayer = in.Layer
		header := Row{File: i, Old: -1, New: -1, Kind: "file", Label: in.Path}
		m.Split = append(m.Split, header)
		m.Unified = append(m.Unified, header)
		if in.Note != "" {
			note := Row{File: i, Old: -1, New: -1, Kind: "note", Label: in.Note}
			m.Split = append(m.Split, note)
			m.Unified = append(m.Unified, note)
			continue
		}
		u, p := lineRows(f.OldLines, f.NewLines, f.Hunks)
		df := &diffFile{old: diffSide{f.OldLines}, new: diffSide{f.NewLines}, open: map[int]bool{}}
		prefix := foldPrefix(in)
		for key, v := range open {
			var at int
			if _, e := fmt.Sscanf(strings.TrimPrefix(key, prefix), "%d", &at); e == nil && v && strings.HasPrefix(key, prefix) {
				df.open[at] = true
			}
		}
		convert := func(rows []diffRow) []Row {
			var out []Row
			for _, r := range foldRows(nil, df, i, rows, full) {
				kind := "line"
				if r.kind == rowGap {
					kind = "gap"
				}
				if r.kind == rowHunk {
					kind = "hunk"
				}
				out = append(out, Row{i, r.old, r.new, kind, r.label, r.gap, r.n, r.changed(), r.hunk, r.peer})
			}
			return out
		}
		m.Unified = append(m.Unified, convert(u)...)
		m.Split = append(m.Split, convert(p)...)
		if f.TrailingNewlineChanged || len(f.Hunks) == 0 {
			label := "File metadata changed"
			if f.TrailingNewlineChanged {
				label = "Trailing newline changed"
			}
			if !in.OldExists {
				label = "New empty file"
			}
			if !in.NewExists {
				label = "File deleted"
			}
			n := Row{File: i, Old: -1, New: -1, Kind: "note", Label: label}
			m.Split = append(m.Split, n)
			m.Unified = append(m.Unified, n)
		}
	}
	m.Key = fmt.Sprintf("%x", hash.Sum(nil))
	return m
}

func foldPrefix(in Input) string {
	if in.Layer != "" {
		return in.Layer + "\x00" + in.Path + "\x00"
	}
	return in.Path + "\x00"
}

func FoldKey(in Input, gap int) string { return fmt.Sprint(foldPrefix(in), gap) }

// Extracted from Mayoi cmd/mayoi/diffview.go, splitLines.
func splitLines(text string, ok bool) []string {
	if !ok || text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
func hunkHeader(_ *diffFile, oldAt, n, newAt, m int) string {
	num := func(at, n int) string {
		if n > 0 {
			at++
		}
		if n == 1 {
			return fmt.Sprint(at)
		}
		return fmt.Sprintf("%d,%d", at, n)
	}
	return fmt.Sprintf("@@ -%s +%s @@", num(oldAt, n), num(newAt, m))
}
