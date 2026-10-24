// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"mana/internal/localization"
	"strings"
)

// One cached value per owning view; never an unbounded cache of user paths.
// Used on the UI thread, without changing the underlying status/protocol text.
type localizedViewText struct{ source, locale, value string }

func (v *localizedViewText) resolve(locale, source string) string {
	if locale == "" || locale == "en" {
		return source
	}
	if v.source == source && v.locale == locale {
		return v.value
	}
	text := localization.Label(locale, source)
	if text == source {
		for _, pattern := range []struct{ prefix, suffix, format string }{
			{"Process exited (", ")", "Process exited (%s)"},
			{"Start failed: ", "", "Start failed: %s"},
			{"Spaces: ", "", "Spaces: %s"},
			{"Saved ", "", "Saved %s"},
			{"Opened ", "", "Opened %s"},
			{"Terminal started · ", "", "Terminal started · %s"},
		} {
			if tail, ok := strings.CutPrefix(source, pattern.prefix); ok && strings.HasSuffix(tail, pattern.suffix) {
				value := strings.TrimSuffix(tail, pattern.suffix)
				text = fmt.Sprintf(localization.Label(locale, pattern.format), value)
				break
			}
		}
	}
	v.source, v.locale, v.value = source, locale, text
	return text
}

func (a *application) localizedStatus() string {
	return a.statusTranslation.resolve(a.menuLocale(), a.status)
}

func (a *application) localizedSessionMessage(s *sessionView) string {
	return s.messageTranslation.resolve(a.menuLocale(), s.message)
}

func (a *application) localizedReviewLabel(kind, label string) string {
	if kind == "section" {
		if layer, ok := strings.CutSuffix(label, " changes"); ok {
			return a.tr(layer) + a.tr(" changes")
		}
	}
	return a.tr(label)
}
