// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Uses the pinned MyGo catalog, CLDR matching and native locale infrastructure.
package localization

import (
	"embed"
	"encoding/json"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/i18n"
)

type Choice struct{ Tag, Name string }

// Choices returns a fresh slice; labels are autonyms so users can recover from
// accidentally choosing a language they do not read.
func Choices() []Choice {
	return []Choice{{"en", "English"}, {"ja", "日本語"}, {"zh-Hans", "简体中文"}, {"zh-Hant", "繁體中文"}, {"es", "Español"}}
}

var tags = []string{"en", "ja", "zh-Hans", "zh-Hant", "es"}

//go:embed catalogs/*.json
var files embed.FS
var catalog = load()

// Bounded immutable lookup tables avoid formatting or allocating labels on
// every native frame. The five catalogs, not user content, determine the size.
var labels, commands = buildLookups()

func buildLookups() (map[string]map[string]string, map[string]map[string]string) {
	data, err := files.ReadFile("catalogs/en.json")
	if err != nil {
		panic(err)
	}
	var source map[string]string
	if err := json.Unmarshal(data, &source); err != nil {
		panic(err)
	}
	labels, commands := map[string]map[string]string{}, map[string]map[string]string{}
	for _, tag := range tags {
		data, err := files.ReadFile("catalogs/" + tag + ".json")
		if err != nil {
			panic(err)
		}
		var entries map[string]string
		if err := json.Unmarshal(data, &entries); err != nil {
			panic(err)
		}
		labels[tag], commands[tag] = map[string]string{}, map[string]string{}
		for key := range source {
			if text, ok := strings.CutPrefix(key, "text."); ok {
				labels[tag][text] = lookupText(tag, key, entries)
			}
			if id, ok := strings.CutPrefix(key, "command."); ok {
				commands[tag][id] = lookupText(tag, key, entries)
			}
		}
	}
	return labels, commands
}

// These immutable app labels need no catalog fallback or ICU parsing when
// their translation is literal text. Keep the SDK formatter for ICU syntax
// (including escaped apostrophes) and its normal fallback for missing entries.
// All five tables are still complete before the first window is created.
func lookupText(tag, key string, entries map[string]string) string {
	value, ok := entries[key]
	if !ok {
		return catalog.Format(tag, key, nil)
	}
	if !strings.ContainsAny(value, "{}'") {
		return value
	}
	message, err := i18n.ParseMessage(value)
	if err != nil {
		return catalog.Format(tag, key, nil)
	}
	return message.Format(tag, nil)
}

func load() *i18n.Catalog {
	f, err := fs.Sub(files, "catalogs")
	if err != nil {
		panic(err)
	}
	c, err := i18n.NewCatalog(f, "en")
	if err != nil {
		panic(err)
	}
	i18n.Register(c)
	return c
}

// Empty preserves the existing English default; system is an explicit opt-in.
func NormalizeChoice(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "system" {
		return value
	}
	if tag := i18n.Match([]string{value}, tags); tag != "" {
		return tag
	}
	return ""
}

func Text(locale, key, fallback string) string {
	value := catalog.Format(locale, key, nil)
	if value == key || value == "" {
		return fallback
	}
	return value
}

func Label(locale, source string) string {
	if locale == "" || locale == "en" {
		return source
	}
	if table, ok := labels[locale]; ok {
		if value, ok := table[source]; ok {
			return value
		}
		return source
	}
	return Text(locale, "text."+source, source)
}
func Command(locale, id, source string) string {
	if locale == "" || locale == "en" {
		return source
	}
	if table, ok := commands[locale]; ok {
		if value, ok := table[id]; ok {
			return value
		}
		return Label(locale, source)
	}
	return Text(locale, "command."+id, source)
}
