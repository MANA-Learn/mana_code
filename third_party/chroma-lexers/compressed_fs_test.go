// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Compile-all coverage adapts Chroma v2.27.0 lexers/lexers_test.go.
package lexers

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	upstream "github.com/alecthomas/chroma/v2/lexers"
)

func TestCompressedResourcesPreserveEveryUpstreamByte(t *testing.T) {
	data, err := os.ReadFile("UPSTREAM-FILES.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest []struct {
		Path   string
		Bytes  int64
		SHA256 string
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range manifest {
		if !strings.HasSuffix(entry.Path, ".xml") {
			continue
		}
		count++
		name := strings.TrimPrefix(entry.Path, "lexers/")
		f, err := embedded.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		info, err := f.Stat()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(f)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
		if info.Size() != entry.Bytes || info.Name() != filepath.Base(name) || int64(len(content)) != entry.Bytes || !strings.EqualFold(fmt.Sprintf("%X", sha256.Sum256(content)), entry.SHA256) {
			t.Fatalf("resource mismatch: %s", name)
		}
	}
	if count != 279 {
		t.Fatalf("expected all 279 original XML resources, got %d", count)
	}
}

func compareLexer(t *testing.T, name, text string) {
	t.Helper()
	actual, expected := Get(name), upstream.Get(name)
	if actual == nil || expected == nil {
		t.Fatalf("missing lexer: %s", name)
	}
	if !reflect.DeepEqual(actual.Config(), expected.Config()) {
		t.Fatalf("changed config: %s", name)
	}
	tokenize := func(lexer chroma.Lexer) ([]chroma.Token, string) {
		t.Helper()
		it, err := lexer.Tokenise(nil, text)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var tokens []chroma.Token
		empty := 0
		for token := it(); token != chroma.EOF; token = it() {
			if token.Value == "" {
				empty++
			} else {
				empty = 0
			}
			if empty >= 64 {
				return tokens, "64 consecutive empty tokens"
			}
			if len(tokens) > 2*len(text)+1024 {
				return tokens, "token count exceeds input budget"
			}
			tokens = append(tokens, token)
		}
		return tokens, ""
	}
	actualTokens, actualStop := tokenize(actual)
	expectedTokens, expectedStop := tokenize(expected)
	if actualStop != expectedStop || !slices.Equal(actualTokens, expectedTokens) {
		t.Fatalf("token stream differs: %s", name)
	}
	if actualStop != "" {
		t.Logf("Both original and candidate stopped by diagnostic bound: %s", actualStop)
	}
}

func TestCompressedRegistryAndAllLexerRulesMatchUpstream(t *testing.T) {
	if !slices.Equal(Names(true), upstream.Names(true)) {
		t.Fatal("changed names or aliases")
	}
	for _, lexer := range GlobalLexerRegistry.Lexers {
		name := lexer.Config().Name
		t.Run(name, func(t *testing.T) {
			compareLexer(t, name, "")
			compareLexer(t, name, "// comment\nlet value = 42;\n中文 😀\n")
		})
	}
}

func TestCompressedLexerUpstreamCorpus(t *testing.T) {
	root := os.Getenv("MANA_CHROMA_CORPUS")
	if root == "" {
		t.Skip("set MANA_CHROMA_CORPUS to the original v2.27.0 lexers/testdata")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		t.Fatal("missing upstream corpus", err)
	}
	count := 0
	for _, entry := range entries {
		paths := []string{filepath.Join(root, entry.Name())}
		if entry.IsDir() {
			paths, err = filepath.Glob(filepath.Join(root, entry.Name(), "*.actual"))
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, file := range paths {
			if !strings.HasSuffix(file, ".actual") {
				continue
			}
			count++
			name := strings.Split(strings.TrimSuffix(filepath.Base(file), ".actual"), ".")[0]
			if entry.IsDir() && entry.Name() != "analysis" {
				name = entry.Name()
			}
			rel, _ := filepath.Rel(root, file)
			t.Run(rel, func(t *testing.T) {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				compareLexer(t, name, string(data))
				if entry.Name() == "analysis" {
					a, b := Get(name).(chroma.Analyser), upstream.Get(name).(chroma.Analyser)
					if a.AnalyseText(string(data)) != b.AnalyseText(string(data)) {
						t.Fatal("changed analysis score")
					}
				}
			})
		}
	}
	t.Logf("Compared %d original corpus fixtures", count)
}
