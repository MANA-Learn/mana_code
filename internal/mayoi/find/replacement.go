// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/search.go replacementsIn. MANA maps requested rune ranges and
// expands against the full snapshot, preserving boundary/anchor context.
package find

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"regexp"
	"unicode/utf8"
)

type Edit struct {
	Start, End int
	Text       string
}

func Replacements(snap ui.TextSnapshot, re *regexp.Regexp, matches [][2]int, template string) ([]Edit, error) {
	want := map[[2]int]bool{}
	for _, m := range matches {
		want[m] = true
	}
	if len(want) != len(matches) {
		return nil, errors.New("duplicate replacement range")
	}
	text := snap.String()
	at, runes := 0, 0
	var edits []Edit
	for _, m := range re.FindAllStringSubmatchIndex(text, MaxMatches) {
		if m[0] == m[1] {
			continue
		}
		runes += utf8.RuneCountInString(text[at:m[0]])
		start := runes
		runes += utf8.RuneCountInString(text[m[0]:m[1]])
		at = m[1]
		if want[[2]int{start, runes}] {
			edits = append(edits, Edit{start, runes, string(re.ExpandString(nil, template, text, m))})
		}
	}
	if len(edits) != len(want) {
		return nil, errors.New("match changed; replacement refused")
	}
	return edits, nil
}
