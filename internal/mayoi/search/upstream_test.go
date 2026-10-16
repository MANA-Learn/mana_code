// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/search_test.go (fold query parity).
package search

import (
	"fmt"
	"testing"
)

func TestFoldQueryMatchesAsRegexp(t *testing.T) {
	texts := []string{
		"", "aaa", "AaAa", "Error errorf ERRORF", "the Kelvin kelvin", "miſs mis",
		"héllo HELLO héllo", "a\nB\na b", "erroR_err err",
	}
	queries := []string{"a", "aa", "errorf", "err", "kelvin", "s", "hello", "a b", "b"}
	for _, word := range []bool{false, true} {
		for _, q := range queries {
			re, _ := compileQuery(q, false, word, false)
			fq := foldQueryOf(q, false, word, false)
			for _, text := range texts {
				want := re.FindAllStringIndex(text, -1)
				got, ok := fq.matches(text, -1)
				if !ok {
					continue
				}
				if fmt.Sprint(got) != fmt.Sprint(want) && !(len(got) == 0 && len(want) == 0) {
					t.Errorf("%q in %q, word %v: %v; want %v", q, text, word, got, want)
				}
			}
		}
	}
	if q := foldQueryOf("é", false, false, false); q.needle != "" {
		t.Error("folds a query beyond ASCII")
	}
}
