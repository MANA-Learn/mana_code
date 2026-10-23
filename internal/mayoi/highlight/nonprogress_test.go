// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package highlight

import (
	"strings"
	"testing"
)

// These real Chroma v2.27.0 lexers emit an unbounded sequence of empty tokens
// for this input. The editor and Markdown renderer must still return every line.
func TestLexNonAdvancingUpstreamRulesKeepTextAndWorkerAvailable(t *testing.T) {
	text := "// comment\nlet value = 42;\n中文 😀\n"
	for _, name := range []string{"broken.jsonata", "broken.jungle"} {
		t.Run(name, func(t *testing.T) {
			lexer := Lexer(name)
			if lexer == nil {
				t.Fatal("fixture did not select a real lexer")
			}
			lines := Lex(lexer, text)
			want := strings.Split(text, "\n")
			if len(lines) != len(want) {
				t.Fatalf("lost lines: %d", len(lines))
			}
			for i, line := range lines {
				if line.Text != want[i] {
					t.Fatalf("changed text at line %d", i)
				}
				for _, token := range line.Tokens {
					if token.End <= token.Start || token.Start < 0 || token.End > len([]rune(line.Text)) {
						t.Fatalf("invalid fallback token: %+v", token)
					}
				}
			}
			if next := Lex(Lexer("next.go"), "package next\n"); len(next) != 2 || len(next[0].Tokens) == 0 {
				t.Fatal("subsequent highlighting unavailable")
			}
		})
	}
}
