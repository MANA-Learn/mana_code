// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from cmd/mayoi/search.go replacementsIn/replaceText/replaceInFile
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA validates search fingerprints,
// bounds expansion and uses the existing editor save conflict checks.
package search

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/find"
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxReplacementBytes = 16 << 20

type replacement struct {
	start, end int
	with       string
}

func replacementsIn(text string, re *regexp.Regexp, tmpl string, only *searchMatch) ([]replacement, error) {
	if int64(re.NumSubexp()+1)*2*(MaxMatches+1) > 8<<20 {
		return nil, errors.New("capture plan may exceed 64 MiB; use fewer regex capture groups")
	}
	var out []replacement
	budget := MaxReplacementBytes - len(text)
	for _, m := range re.FindAllStringSubmatchIndex(text, MaxMatches+1) {
		if m[0] == m[1] {
			continue
		}
		if only != nil && (m[0] != only.start || m[1] != only.end || text[m[0]:m[1]] != only.text) {
			continue
		}
		// Bound before ExpandString allocates, including repeated capture references.
		bound := int64(len(tmpl)) * int64(m[1]-m[0]+1)
		if bound > int64(budget+m[1]-m[0]) {
			return nil, errors.New("replacement expansion may exceed 16 MiB; use a smaller replacement")
		}
		with := string(re.ExpandString(nil, tmpl, text, m))
		budget += m[1] - m[0] - len(with)
		out = append(out, replacement{m[0], m[1], with})
	}
	return out, nil
}

func replaceText(text string, rs []replacement) string {
	var b strings.Builder
	at := 0
	for _, r := range rs {
		b.WriteString(text[at:r.start])
		b.WriteString(r.with)
		at = r.end
	}
	b.WriteString(text[at:])
	return b.String()
}

func replacementPlan(text string, file File, o Options, with string, only int) ([]replacement, error) {
	if len(text) > maxSearchBytes || !utf8.ValidString(text) || sha256.Sum256([]byte(text)) != file.Fingerprint {
		return nil, errors.New("file changed since search; refresh before replacing")
	}
	if len(with) > 4096 {
		return nil, errors.New("replacement template exceeds 4096 bytes")
	}
	if o.Query == "" || only < -1 || only >= len(file.Matches) {
		return nil, errors.New("invalid replacement selection")
	}
	re, err := compileQuery(o.Query, o.MatchCase, o.WholeWord, o.Regex)
	if err != nil {
		return nil, err
	}
	var match *searchMatch
	if only >= 0 {
		m := file.Matches[only]
		match = &searchMatch{start: m.Start, end: m.End, text: m.Text}
	}
	rs, err := replacementsIn(text, re, find.ReplaceTemplate(with, o.Regex), match)
	if err != nil {
		return nil, err
	}
	want := len(file.Matches)
	if only >= 0 {
		want = 1
	}
	if len(rs) != want || want == 0 || want > MaxMatches {
		return nil, errors.New("match changed or results incomplete; refresh before replacing")
	}
	for i, r := range rs {
		at := i
		if only >= 0 {
			at = only
		}
		m := file.Matches[at]
		if r.start != m.Start || r.end != m.End || text[r.start:r.end] != m.Text {
			return nil, errors.New("match changed; refresh before replacing")
		}
	}
	return rs, nil
}

// Replacement applies a frozen search result to normalized document text.
// only is -1 for all matches, otherwise the index of one original match.
func Replacement(text string, file File, o Options, with string, only int) (string, int, error) {
	rs, err := replacementPlan(text, file, o, with, only)
	if err != nil {
		return "", 0, err
	}
	return replaceText(text, rs), len(rs), nil
}

// ReplacementEdits follows Mayoi replaceInDoc: rune edits form one undo step;
// over 500 matches use one bounded whole-buffer edit.
func ReplacementEdits(text string, file File, o Options, with string, only int) ([]find.Edit, int, error) {
	rs, err := replacementPlan(text, file, o, with, only)
	if err != nil {
		return nil, 0, err
	}
	if len(rs) > 500 {
		return []find.Edit{{Start: 0, End: utf8.RuneCountInString(text), Text: replaceText(text, rs)}}, len(rs), nil
	}
	edits := make([]find.Edit, 0, len(rs))
	runes, at := 0, 0
	for _, r := range rs {
		runes += utf8.RuneCountInString(text[at:r.start])
		start := runes
		runes += utf8.RuneCountInString(text[r.start:r.end])
		at = r.end
		edits = append(edits, find.Edit{Start: start, End: runes, Text: r.with})
	}
	return edits, len(rs), nil
}

// PreviewReplacement uses captures found in the full source text, including
// boundary/anchor context. Large previews are abbreviated before expansion.
func PreviewReplacement(m Match, re *regexp.Regexp, with string, regex bool) string {
	if with == "" {
		return ""
	}
	if !regex {
		return shortReplacementPreview(with)
	}
	if re == nil {
		return "…"
	}
	groups := m.groups
	if re.NumSubexp() == 0 {
		groups = []int{0, len(m.Text)}
	}
	if len(groups) != 2*(re.NumSubexp()+1) {
		return "…"
	}
	if int64(len(with))*int64(len(m.Text)+1) > 16384 {
		return "…"
	}
	return shortReplacementPreview(string(re.ExpandString(nil, with, m.Text, groups)))
}

func shortReplacementPreview(text string) string {
	runes := 0
	for at := range text {
		if runes == 240 {
			return text[:at] + "…"
		}
		runes++
	}
	return text
}

// ReplaceFile retains CRLF and permissions through the existing VFS save path.
// It may run in a worker. Open buffers must be handled on the UI thread instead.
func ReplaceFile(root string, file File, o Options, with string, only int) (int, error) {
	data, err := editor.ReadDisk(root, file.Path)
	if err != nil {
		return 0, err
	}
	if isBinary(data) {
		return 0, errors.New("binary file cannot be replaced")
	}
	crlf := bytes.Contains(data, []byte("\r\n"))
	text := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	next, n, err := Replacement(text, file, o, with, only)
	if err != nil {
		return 0, err
	}
	if crlf {
		next = strings.ReplaceAll(next, "\n", "\r\n")
	}
	if len(next) > MaxReplacementBytes {
		return 0, errors.New("encoded replacement exceeds 16 MiB")
	}
	err = editor.WriteSave(editor.SaveRequest{Root: root, Path: file.Path, Expected: sha256.Sum256(data), Data: []byte(next), CRLF: crlf})
	if err != nil {
		return 0, err
	}
	return n, nil
}
