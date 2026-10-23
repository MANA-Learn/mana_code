// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package editor

import "testing"

func TestDocumentStatusVisualColumnsAndSharedFormatting(t *testing.T) {
	d := NewUntitled(t.TempDir(), "Untitled", nil)
	t.Cleanup(d.Close)
	original := "\t中😀\n    one\n        two\n"
	d.SetText(original)
	peer := d.Fork()
	t.Cleanup(peer.CloseView)
	d.SelectKeepFocus(3, 3)
	info := d.StatusDetails()
	if info.Position != "Ln 1, Col 7" || info.Lines != 4 || info.LineEndings != "LF" {
		t.Fatal("incorrect visual status", info)
	}
	d.SelectKeepFocus(1, 3)
	if info = d.StatusDetails(); info.Position != "Ln 1, Col 7 (2 selected)" {
		t.Fatal("incorrect Unicode selection", info)
	}
	version := d.Version()
	if !d.SetIndentation(false, 4, false) || d.Text() != original || d.Version() != version {
		t.Fatal("choosing style rewrote source")
	}
	if !d.SetIndentation(true, 4, true) || d.Text() != "\t中😀\n\tone\n\t\ttwo\n" {
		t.Fatal("original reindent did not convert", d.Text())
	}
	d.Undo()
	if d.Text() != original {
		t.Fatal("conversion was not a single undo step", d.Text())
	}
	if !d.SetLineEndings(true) || d.Text() != original || !d.UsesCRLF() {
		t.Fatal("line-ending choice rewrote normalized text")
	}
	if !peer.UsesCRLF() || peer.Text() != original || peer.StatusDetails().Indentation != d.StatusDetails().Indentation {
		t.Fatal("formatting state is not shared by document views")
	}
	d.SetReadOnly(true)
	if d.SetLineEndings(false) || d.SetIndentation(false, 2, true) || d.Text() != original || !d.UsesCRLF() {
		t.Fatal("formatting bypassed Git read-only guard")
	}
	d.SetReadOnly(false)
	if d.SetIndentation(false, 3, true) {
		t.Fatal("unsupported indentation style accepted")
	}
}
