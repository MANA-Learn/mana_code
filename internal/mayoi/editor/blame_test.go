// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi editor.go blame decoration adapted to the extracted view API.
package editor

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
	"testing"
)

func TestBlameDecorationFollowsFocusedViewAndAvoidsWrapAndReview(t *testing.T) {
	d := fixture(t, "\t世界 line\nsecond\n")
	d.Configure(settings.Default().Prefs, nil)
	other := d.Fork()
	t.Cleanup(other.CloseView)
	seen := map[*Document]bool{}
	provider := func(doc *Document, line int, version uint64, focused bool) string {
		seen[doc] = focused
		if focused {
			return "Author, just now · summary"
		}
		return ""
	}
	d.SetBlameProvider(provider)
	other.SetBlameProvider(provider)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			ui.Column(c.Key("left")).Basis(0).Grow(1).Children(func() { d.View(c) })
			ui.Column(c.Key("right")).Basis(0).Grow(1).Children(func() { other.View(c) })
		})
	}, 900, 400)
	tt.Frame()
	d.Focus()
	tt.Frame()
	tt.Frame()
	if !seen[d] || seen[other] {
		t.Fatal("blame did not follow focused view", seen)
	}
	d.ToggleWrap()
	tt.Frame()
	if seen[d] {
		t.Fatal("wrapped view showed blame")
	}
	d.ToggleWrap()
	d.SetReviewHints([]ReviewHint{{ID: "note", From: 0, To: 0}}, nil, nil)
	tt.Frame()
	if seen[d] {
		t.Fatal("review line did not suppress blame")
	}
	d.SetReviewHints(nil, nil, nil)
	other.Focus()
	tt.Frame()
	tt.Frame()
	if seen[d] || !seen[other] {
		t.Fatal("fork blame retained wrong focus", seen)
	}
	other.CloseView()
	seen[other] = false
	tt.Frame()
	if seen[other] {
		t.Fatal("closed view queried blame")
	}
}
