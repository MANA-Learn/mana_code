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
