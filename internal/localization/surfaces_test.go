// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package localization

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func sourceRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if data, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil && strings.HasPrefix(string(data), "module mana\n") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("MANA source root not found")
		}
		dir = parent
	}
}

func TestUIAuthoredLiteralCoverage(t *testing.T) {
	root := sourceRoot(t)
	data, _ := files.ReadFile("catalogs/en.json")
	var source map[string]json.RawMessage
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	for _, top := range []string{"cmd/mana", "internal/mayoi/editor", "internal/mayoi/markdown"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "smoke") || strings.Contains(path, "diagnostic") {
				return nil
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				arg := -1
				if sel.Sel.Name == "tr" {
					arg = 0
				}
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "localization" && sel.Sel.Name == "Label" {
					arg = 1
				}
				if arg >= 0 && len(call.Args) > arg {
					if lit, ok := call.Args[arg].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						value, _ := strconv.Unquote(lit.Value)
						if source["text."+value] == nil {
							t.Errorf("%s: missing UI catalog entry %q", fs.Position(lit.Pos()), value)
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// Dynamic menu labels have stable model values; their display inventory is
	// explicit so a translated label can never become an action or preference ID.
	for _, value := range []string{"System", "Light", "Dark", "Automatic", "Inline", "Side by side", "Lock Column", "Unlock Column", "Show Preview", "Show Source", "Stage Changes", "Unstage Changes", "Move to Trash…", "Delete permanently…", "Close Project", "Close Project Group", "Stage file", "Unstage file", "Revert file", "Stage hunk", "Unstage hunk", "Revert hunk", "Stage all", "Unstage all"} {
		if source["text."+value] == nil {
			t.Errorf("missing dynamic choice %q", value)
		}
	}
	sdkData, err := os.ReadFile(filepath.Join(root, "third_party/mygo/internal/l10n/messages/en.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sdk map[string]json.RawMessage
	if err := json.Unmarshal(sdkData, &sdk); err != nil {
		t.Fatal(err)
	}
	for key := range sdk {
		if source["mygo."+key] == nil {
			t.Errorf("missing SDK editor/control/menu key %s", key)
		}
	}
}

func TestPrintfArgumentsAndLiteralSyntaxSurviveTranslations(t *testing.T) {
	var english map[string]string
	data, _ := files.ReadFile("catalogs/en.json")
	if err := json.Unmarshal(data, &english); err != nil {
		t.Fatal(err)
	}
	format := regexp.MustCompile(`%(?:\[[0-9]+\])?[+#0 -]*[0-9]*(?:\.[0-9]+)?[a-zA-Z%]`)
	for _, choice := range Choices() {
		for key := range english {
			source, ok := strings.CutPrefix(key, "text.")
			if !ok {
				continue
			}
			got := Label(choice.Tag, source)
			expectedArgs := format.FindAllString(source, -1)
			gotArgs := format.FindAllString(got, -1)
			sort.Strings(expectedArgs)
			sort.Strings(gotArgs)
			if !reflect.DeepEqual(expectedArgs, gotArgs) {
				t.Errorf("%s %q: argument formats %v != %v", choice.Tag, source, expectedArgs, gotArgs)
			}
		}
	}
	example := `Example: { "key": "ctrl+k s", "command": "file.save", "when": "editorTextFocus" }`
	for _, choice := range Choices() {
		got := Label(choice.Tag, example)
		if !strings.Contains(got, `{ "key": "ctrl+k s", "command": "file.save", "when": "editorTextFocus" }`) {
			t.Fatal("JSONC example syntax changed", choice.Tag, got)
		}
	}
}

func TestPanelLookupsAllocateNothingForEverySupportedLanguage(t *testing.T) {
	for _, choice := range Choices() {
		if allocations := testing.AllocsPerRun(100, func() {
			_ = Label(choice.Tag, "New isolated session")
			_ = Label(choice.Tag, "Default diff layout")
			_ = Command(choice.Tag, "file.save", "Save")
		}); allocations != 0 {
			t.Fatal("idle label allocations", choice.Tag, allocations)
		}
	}
}
