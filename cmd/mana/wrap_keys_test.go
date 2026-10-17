package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestDefaultTabWrapTakesOptionTextBeforeNativeEditor(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	before := d.Text()
	tt.TypeKey(ui.Alt, ui.KeyZ, "∑")
	pump(func() bool { return d.WordWrap() })
	if d.Text() != before || a.chording() {
		t.Fatal("Option-Z leaked typed text or held state", d.Text())
	}
}
