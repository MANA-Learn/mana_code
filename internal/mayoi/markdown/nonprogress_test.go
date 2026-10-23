// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package markdown

import (
	"strings"
	"testing"
)

func TestCodeFenceNonAdvancingLexerPreservesContent(t *testing.T) {
	const source = "// comment\nlet value = 42;\n中文 😀\n"
	for _, language := range []string{"jsonata", "jungle", "go"} {
		t.Run(language, func(t *testing.T) {
			var text strings.Builder
			for _, run := range markdownCode(source, language) {
				text.WriteString(run.text)
			}
			if text.String() != strings.TrimSuffix(source, "\n") {
				t.Fatalf("fence text changed: %q", text.String())
			}
		})
	}
}
