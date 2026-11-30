// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// MANA composition/cache over the imported Mayoi-derived Build and row model.
// Per-file refresh follows cmd/mayoi/diffview.go at the UPSTREAM.md pin.
package review

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
)

type cacheKey struct{ layer, path string }
type cachedFile struct {
	input Input
	full  bool
	open  string
	model *Model
}

// Cache is immutable after BuildCached returns. Concurrent workers may share
// a previous cache; a superseded result never mutates the rendered model.
type Cache struct{ files map[cacheKey]cachedFile }

func BuildCached(inputs []Input, full bool, open map[string]bool, previous *Cache) (*Model, *Cache) {
	var opened []string
	for k, yes := range open {
		if yes {
			opened = append(opened, k)
		}
	}
	slices.Sort(opened)
	folds := strings.Join(opened, "\x00")
	next := &Cache{files: make(map[cacheKey]cachedFile, len(inputs))}
	model := &Model{}
	parts := make([]*Model, len(inputs))
	splitRows, unifiedRows := 0, 0
	hash := sha256.New()
	lastLayer := ""
	for i, in := range inputs {
		key := cacheKey{in.Layer, in.Path}
		var entry cachedFile
		if previous != nil {
			entry = previous.files[key]
		}
		if entry.model == nil || entry.input != in || entry.full != full || entry.open != folds {
			entry = cachedFile{input: in, full: full, open: folds, model: Build([]Input{in}, full, open)}
		}
		next.files[key] = entry
		part := entry.model
		parts[i] = part
		model.DisplayColumns = max(model.DisplayColumns, part.DisplayColumns)
		fmt.Fprint(hash, part.Key)
		for _, row := range part.Split {
			if row.Kind != "section" {
				splitRows++
			}
		}
		for _, row := range part.Unified {
			if row.Kind != "section" {
				unifiedRows++
			}
		}
		if in.Layer != "" && in.Layer != lastLayer {
			splitRows++
			unifiedRows++
		}
		lastLayer = in.Layer
	}
	// Compose into exact-size backing arrays. Growing these large struct
	// slices for every viewport refresh copies all earlier files and rows.
	// Keep the parts in input order, including repeated layer/path keys, and
	// leave every previous cache/model untouched for concurrent readers.
	if len(inputs) > 0 {
		model.Files = make([]File, 0, len(inputs))
		model.Split = make([]Row, 0, splitRows)
		model.Unified = make([]Row, 0, unifiedRows)
	}
	lastLayer = ""
	for n, in := range inputs {
		part := parts[n]
		i := len(model.Files)
		model.Files = append(model.Files, part.Files[0])
		section := in.Layer != "" && in.Layer != lastLayer
		appendRows := func(dst, rows []Row) []Row {
			if section {
				dst = append(dst, Row{File: i, Old: -1, New: -1, Kind: "section", Label: in.Layer + " changes", Peer: -1})
			}
			for _, row := range rows {
				if row.Kind == "section" {
					continue
				}
				row.File = i
				dst = append(dst, row)
			}
			return dst
		}
		model.Split = appendRows(model.Split, part.Split)
		model.Unified = appendRows(model.Unified, part.Unified)
		lastLayer = in.Layer
	}
	model.Key = fmt.Sprintf("%x", hash.Sum(nil))
	return model, next
}
