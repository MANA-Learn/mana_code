// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/diffpaint.go's per-line-pair word cache.
// MANA bounds visible-line normalization and cache size, and shares both sides.
package main

import (
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/review"
	"strings"
)

type diffWordKey struct {
	path, layer string
	old, new    int
}
type diffWordPair struct {
	oldText, newText   string
	oldSpans, newSpans []linediff.Span
}
type diffWordCache struct {
	values map[diffWordKey]diffWordPair
	order  []diffWordKey
	next   int
}

const maxDiffWordPairs = 1024

func shownDiffLine(text string) string {
	cut := len(text) > 2000
	if cut {
		text = strings.ToValidUTF8(text[:2000], "")
	}
	text = strings.ReplaceAll(text, "\t", "    ")
	if len(text) > 2000 {
		text = strings.ToValidUTF8(text[:2000], "")
		cut = true
	}
	if cut {
		text += "…"
	}
	return text
}

func (c *diffWordCache) pair(file review.File, old, new int) diffWordPair {
	key := diffWordKey{file.Path, file.Layer, old, new}
	if value, ok := c.values[key]; ok {
		return value
	}
	if old < 0 || new < 0 || old >= len(file.OldLines) || new >= len(file.NewLines) {
		return diffWordPair{}
	}
	value := diffWordPair{oldText: shownDiffLine(file.OldLines[old]), newText: shownDiffLine(file.NewLines[new])}
	value.oldSpans, value.newSpans = linediff.Words(value.oldText, value.newText)
	if c.values == nil {
		c.values = make(map[diffWordKey]diffWordPair)
	}
	if len(c.order) < maxDiffWordPairs {
		c.order = append(c.order, key)
	} else {
		delete(c.values, c.order[c.next])
		c.order[c.next] = key
		c.next = (c.next + 1) % maxDiffWordPairs
	}
	c.values[key] = value
	return value
}
