// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package highlight

import "github.com/alecthomas/chroma/v2"

const maxEmptyTokens = 64

// Coalesce preserves Chroma's token merging while stopping non-advancing raw
// iterators before the coalescer can repeatedly consume empty tokens itself.
func Coalesce(lexer chroma.Lexer) chroma.Lexer {
	if lexer == nil {
		return nil
	}
	return chroma.Coalesce(progressLexer{Lexer: lexer})
}

type progressLexer struct{ chroma.Lexer }

func (l progressLexer) Tokenise(options *chroma.TokeniseOptions, text string) (chroma.Iterator, error) {
	it, err := l.Lexer.Tokenise(options, text)
	if err != nil {
		return nil, err
	}
	empty, stopped := 0, false
	return func() chroma.Token {
		if stopped {
			return chroma.EOF
		}
		token := it()
		if token == chroma.EOF {
			stopped = true
			return token
		}
		if token.Value == "" {
			empty++
		} else {
			empty = 0
		}
		if empty >= maxEmptyTokens {
			stopped = true
			return chroma.EOF
		}
		return token
	}, nil
}
