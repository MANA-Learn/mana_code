// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi view.go breadcrumbs / editing.go jumpToScope at pinned 119343...;
// MANA extensions cover version, buffer and view ownership.
package editor

import (
	"strings"
	"testing"
)

func TestScopeBreadcrumbsUseInnermostTwoAndKeepSiblingCaret(t *testing.T) {
	hs, d := editHarness(t, "crumb.go", longGo(3))
	at, _ := d.buf.Snapshot().LineRange(10)
	hs.place(d, at, at)
	crumbs := hs.doc.ScopeBreadcrumbs()
	if len(crumbs) != 2 || crumbs[0].Label != "if x" || crumbs[1].Label != "for" {
		t.Fatalf("innermost scopes: %+v", crumbs)
	}
	fork := hs.doc.Fork()
	defer fork.CloseView()
	fork.SelectKeepFocus(0, 0)
	if !hs.doc.JumpToScope(crumbs[0]) {
		t.Fatal("scope refused")
	}
	hs.settle()
	if lineOf(d) != 3 {
		t.Fatalf("scope jump went to %d", lineOf(d))
	}
	if a, b := fork.Selection(); a != 0 || b != 0 {
		t.Fatal("sibling caret moved", a, b)
	}
	if d.dirty() {
		t.Fatal("scope navigation edited text")
	}
}

func TestScopeBreadcrumbRejectsStaleAndForeignBufferBeforeAndAfterQueue(t *testing.T) {
	hs, d := editHarness(t, "crumb.go", longGo(3))
	at, _ := d.buf.Snapshot().LineRange(10)
	hs.place(d, at, at)
	crumb := hs.doc.ScopeBreadcrumbs()[0]
	other, _ := editHarness(t, "other.go", longGo(3))
	if other.doc.JumpToScope(crumb) {
		t.Fatal("foreign buffer accepted scope token")
	}
	if !hs.doc.JumpToScope(crumb) {
		t.Fatal("valid scope refused")
	}
	hs.doc.SetText("// later edit\n" + hs.doc.Text())
	before := d.sel
	hs.settle()
	if d.sel != before {
		t.Fatal("queued stale scope moved selection", d.sel, before)
	}
	if hs.doc.JumpToScope(crumb) {
		t.Fatal("stale scope accepted")
	}
	hs.doc.CloseView()
	if hs.doc.JumpToScope(crumb) {
		t.Fatal("closed view accepted scope")
	}
}

func TestScopeBreadcrumbsExcludeNonCodeAndKeepUnicodeLabels(t *testing.T) {
	for _, name := range []string{"plain.txt", "readme.md"} {
		hs, d := editHarness(t, name, longGo(2))
		at, _ := d.buf.Snapshot().LineRange(10)
		hs.place(d, at, at)
		if len(hs.doc.ScopeBreadcrumbs()) != 0 {
			t.Fatal("non-code scopes", name)
		}
	}
	hs, d := editHarness(t, "unicode.go", "func 世界() {\n\tif 已准备 {\n\t\t执行()\n\t}\n}\n")
	at, _ := d.buf.Snapshot().LineRange(2)
	hs.place(d, at, at)
	crumbs := hs.doc.ScopeBreadcrumbs()
	if len(crumbs) != 2 || !strings.Contains(crumbs[0].Label, "世界") || !strings.Contains(crumbs[1].Label, "已准备") {
		t.Fatalf("unicode scope labels: %+v", crumbs)
	}
}

func TestScopeBreadcrumbJumpKeepsDefinitionBelowItsOuterStickyRows(t *testing.T) {
	hs, d := editHarness(t, "long-crumb.go", longGo(40))
	at, _ := d.buf.Snapshot().LineRange(19*30 + 14)
	hs.place(d, at, at)
	d.vscroll.Y = 8 + float32(lineOf(d)-6)*d.font.lineH
	settleViewport(hs)
	crumbs := hs.doc.ScopeBreadcrumbs()
	crumb := crumbs[len(crumbs)-1]
	want := float32(crumb.line-len(scopes(d.buf.Snapshot(), crumb.line))) * d.font.lineH
	if !hs.doc.JumpToScope(crumb) {
		t.Fatal("scope refused")
	}
	settleViewport(hs)
	if d.vscroll.Y != want {
		t.Fatalf("scope definition displaced by focus resync: %v, want %v", d.vscroll.Y, want)
	}
}
