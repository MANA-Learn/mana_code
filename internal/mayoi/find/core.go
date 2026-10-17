// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/find.go.
// MANA adaptation: shared document/workspace matcher; standalone APIs.
package find

import (
	"github.com/egoist/mygo/ui"
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxMatches = 20000

func CompileQuery(query string, matchCase, word, regex bool) (*regexp.Regexp, error) {
	expr := query
	if !regex {
		expr = regexp.QuoteMeta(expr)
	}
	if word {
		expr = `\b` + expr + `\b`
	}
	if !matchCase {
		expr = "(?i)" + expr
	}
	return regexp.Compile("(?m)" + expr)
}

// ScanMatches returns the rune offsets of re's matches in a snapshot. It
// may run on any goroutine.
func ScanMatches(re *regexp.Regexp, snap ui.TextSnapshot) [][2]int {
	text := snap.String()
	var matches [][2]int
	runes, at := 0, 0 // the rune offset of byte at
	for _, m := range re.FindAllStringIndex(text, MaxMatches) {
		if m[0] == m[1] {
			continue // empty matches, as of ^ or a*
		}
		runes += utf8.RuneCountInString(text[at:m[0]])
		start := runes
		runes += utf8.RuneCountInString(text[m[0]:m[1]])
		at = m[1]
		matches = append(matches, [2]int{start, runes})
	}
	return matches
}

func ReplaceTemplate(with string, regex bool) string {
	if regex {
		return with
	}
	return strings.ReplaceAll(with, "$", "$$")
}
