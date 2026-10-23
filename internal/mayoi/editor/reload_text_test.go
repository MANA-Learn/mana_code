// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestWholeTextReplacementPreservesBytesSnapshotsAndVersions(t *testing.T) {
	cases := []string{"", "a", "世界", "世畀", "😀😁", "a\r\n世界\n", "éè", string([]byte{0xff, 0x80, 'a'}), string([]byte{0xe4, 0xb8})}
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 100; i++ {
		b := make([]byte, r.Intn(30))
		_, _ = r.Read(b)
		cases = append(cases, string(b))
	}
	for _, old := range cases {
		for _, next := range cases {
			b := ui.NewTextBuffer(old)
			snapshot := b.Snapshot()
			replaceWholeText(b, next)
			if b.String() != next || snapshot.String() != old || b.Version() != snapshot.Version()+1 || b.Len() != utf8.RuneCountInString(next) {
				t.Fatalf("replacement %q -> %q gave %q, runes %d", old, next, b.String(), b.Len())
			}
		}
	}
}

func TestExternalReloadRetainsUndoBoundAndSharedCaret(t *testing.T) {
	text := func(n int) string {
		return fmt.Sprintf("// %06d 世界😀\n", n) + strings.Repeat("unchanged body\n", 400)
	}
	d := fixture(t, text(0))
	other := d.Fork()
	defer other.CloseView()
	d.SelectKeepFocus(9, 9)
	other.SelectKeepFocus(20, 20)
	for n := 1; n <= maxUndo+20; n++ {
		if err := d.ObserveDisk([]byte(text(n)), nil, false); err != nil || d.Dirty() || other.Text() != text(n) {
			t.Fatalf("reload %d: %v", n, err)
		}
	}
	if lo, hi := other.Selection(); lo != 20 || hi != 20 {
		t.Fatalf("whole reload moved shared caret: %d %d", lo, hi)
	}
	for n := maxUndo + 19; n >= 20; n-- {
		if !other.Undo() || d.Text() != text(n) {
			t.Fatalf("undo lost version %d", n)
		}
	}
	if d.Undo() {
		t.Fatal("undo exceeded existing history bound")
	}
	for n := 21; n <= maxUndo+20; n++ {
		if !d.Redo() || other.Text() != text(n) {
			t.Fatalf("redo lost version %d", n)
		}
	}
	if d.Dirty() || other.Redo() {
		t.Fatal("redo did not return to saved reload")
	}
}
