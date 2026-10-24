// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Layout menu adapts cmd/mayoi/diffview.go diffButtons at
// 119343b4458453c0a52f9bce8238fc5903cd9eff for MANA session comparisons.
package main

import "github.com/egoist/mygo/ui"

func (a *application) sessionReviewLayout(c *ui.Context, s *sessionView) {
	a.iconButton(c, iconColumns, a.tr("Review layout")).Menu(func(m *ui.Menu) {
		for _, choice := range []struct{ key, label string }{
			{"", "Auto diff layout"}, {"split", "Side by side"}, {"inline", "Unified diff"},
		} {
			checked := s.reviewAuto && choice.key == "" || !s.reviewAuto && (s.reviewSplit && choice.key == "split" || !s.reviewSplit && choice.key == "inline")
			if m.Item(a.tr(choice.label)).Checked(checked).Chosen() {
				setReviewLayout(s, choice.key)
			}
		}
	})
}
