// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from pinned Mayoi search_test.go TestReplaceInFiles/ReplaceOneMatch.
package search

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func replacementFile(t *testing.T, text string, o Options) (string, File) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "code.txt")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Run(context.Background(), root, o, nil)
	if err != nil || len(result.Files) != 1 {
		t.Fatal("search fixture", result, err)
	}
	return root, result.Files[0]
}

func TestReplacementCRLFPermissionsRegexAndStaleDisk(t *testing.T) {
	o := Options{Query: `fmt\.(\w+)`, Regex: true, MatchCase: true}
	root, file := replacementFile(t, "日本\r\nfmt.Println() fmt.Print()\r\n", o)
	n, err := ReplaceFile(root, file, o, "log.${1}", 1)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	data, _ := os.ReadFile(file.Path)
	if string(data) != "日本\r\nfmt.Println() log.Print()\r\n" {
		t.Fatalf("replacement: %q", data)
	}
	if info, err := os.Stat(file.Path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("permissions changed", info, err)
	}
	if n, err := ReplaceFile(root, file, o, "wrong", -1); err == nil || n != 0 {
		t.Fatal("stale result wrote", n, err)
	}
	after, _ := os.ReadFile(file.Path)
	if string(after) != string(data) {
		t.Fatal("stale overwrite")
	}
}

func TestReplacementUnicodeRuneEditsLiteralDollarAndIncompleteSelection(t *testing.T) {
	o := Options{Query: "猫", MatchCase: true}
	_, file := replacementFile(t, "日本 猫 猫\n", o)
	edits, n, err := ReplacementEdits("日本 猫 猫\n", file, o, "$1犬", -1)
	if err != nil || n != 2 || len(edits) != 2 || edits[0].Start != 3 || edits[0].End != 4 || edits[1].Start != 5 || edits[1].Text != "$1犬" {
		t.Fatal("rune/literal edits", edits, n, err)
	}
	file.Matches = file.Matches[:1]
	if _, _, err := Replacement("日本 猫 猫\n", file, o, "犬", -1); err == nil {
		t.Fatal("incomplete file matches accepted")
	}
}

func TestReplacementExpansionBoundAndForeignRoot(t *testing.T) {
	text := strings.Repeat("a", 100000)
	o := Options{Query: "(a+)", Regex: true, MatchCase: true}
	root, file := replacementFile(t, text, o)
	if _, _, err := Replacement(text, file, o, strings.Repeat("$1", 512), -1); err == nil {
		t.Fatal("unbounded expansion accepted")
	}
	if _, err := ReplaceFile(t.TempDir(), file, o, "b", -1); err == nil {
		t.Fatal("foreign file replaced")
	}
	data, _ := os.ReadFile(file.Path)
	if sha256.Sum256(data) != sha256.Sum256([]byte(text)) {
		t.Fatal("rejected replacement changed disk")
	}
	if _, err := ReplaceFile(root, file, o, "b", -1); err != nil {
		t.Fatal(err)
	}
}

func TestReplacementPreviewKeepsFullTextBoundaryCapturesAndBounds(t *testing.T) {
	o := Options{Query: `(?P<name>\Bfo)o`, Regex: true, MatchCase: true, Preview: true}
	_, file := replacementFile(t, "Xfoo", o)
	re := regexp.MustCompile(o.Query)
	if got := PreviewReplacement(file.Matches[0], re, "[${name}]", true); got != "[fo]" {
		t.Fatal("snippet lost full-text boundary context", got)
	}
	if got := PreviewReplacement(file.Matches[0], re, "", true); got != "" {
		t.Fatal("deletion preview", got)
	}
	if got := PreviewReplacement(file.Matches[0], re, "$1犬", false); got != "$1犬" {
		t.Fatal("literal template expanded", got)
	}
	if got := PreviewReplacement(file.Matches[0], re, strings.Repeat("a", 100000), true); got != "…" {
		t.Fatal("large regex preview was expanded")
	}
	if got := PreviewReplacement(file.Matches[0], re, strings.Repeat("猫", 100000), false); len([]rune(got)) != 241 {
		t.Fatal("literal preview was not bounded")
	}
}
