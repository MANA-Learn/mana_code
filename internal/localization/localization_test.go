package localization

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCatalogsCompleteAndNativePlaceholders(t *testing.T) {
	var reference map[string]string
	for _, choice := range Choices() {
		data, err := files.ReadFile("catalogs/" + choice.Tag + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var entries map[string]string
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		if reference == nil {
			reference = entries
		}
		if len(entries) != len(reference) {
			t.Fatalf("%s: key count differs", choice.Tag)
		}
		for key := range reference {
			if strings.HasPrefix(key, "@") {
				continue
			}
			if strings.TrimSpace(entries[key]) == "" {
				t.Fatalf("%s missing %s", choice.Tag, key)
			}
			got := catalog.Format(choice.Tag, key, map[string]any{
				"app": "MANA Code", "token": "token", "what": "all", "n": 2,
				"action": "reverted", "current": 1, "total": 2, "lines": 10,
				"line": 1, "column": 2, "saturation": 0.5, "brightness": 0.5,
				"name": "README.md", "color": "red",
			})
			if got == key || strings.Contains(got, "{app}") {
				t.Fatalf("%s %s: %q", choice.Tag, key, got)
			}
		}
		if got := Label(choice.Tag, "unknown user content"); got != "unknown user content" {
			t.Fatal(got)
		}
	}
}

func TestLanguageMatchingAndCompatibility(t *testing.T) {
	for input, want := range map[string]string{"": "", "system": "system", "en-US": "en", "ja-JP": "ja", "zh-CN": "zh-Hans", "zh-TW": "zh-Hant", "es-MX": "es", "not a tag": ""} {
		if got := NormalizeChoice(input); got != want {
			t.Errorf("%q: %q, want %q", input, got, want)
		}
	}
	if got := Label("fr", "File"); got != "File" {
		t.Fatal("English fallback:", got)
	}
}

func TestLookupTablesMatchCatalog(t *testing.T) {
	for _, tag := range tags {
		for source, got := range labels[tag] {
			if want := catalog.Format(tag, "text."+source, nil); got != want {
				t.Errorf("%s label %q: %q, want %q", tag, source, got, want)
			}
		}
		for id, got := range commands[tag] {
			if want := catalog.Format(tag, "command."+id, nil); got != want {
				t.Errorf("%s command %q: %q, want %q", tag, id, got, want)
			}
		}
	}
}

func TestLookupTextICUAndFallback(t *testing.T) {
	entries := map[string]string{
		"plain":    "中文 # 日本語",
		"quote":    "It''s '{'ready'}'",
		"argument": "Hello, {name}",
		"plural":   "{n, plural, one {# file} other {# files}}",
		"broken":   "{n, plural,",
	}
	for key, want := range map[string]string{
		"plain": "中文 # 日本語", "quote": "It's {ready}",
		"argument": "Hello, {name}", "plural": "{n}",
		"broken": "broken", "missing": "missing",
	} {
		if got := lookupText("ja", key, entries); got != want {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
	if got := lookupText("es", "command.file.open", nil); got != catalog.Format("es", "command.file.open", nil) {
		t.Fatal("missing translation did not use catalog fallback", got)
	}
}
