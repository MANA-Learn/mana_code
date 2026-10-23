// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestRemotePickerAndRevealApplicationMenuKeepLegacyURL(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private menu buffer\n")
	var revealed []string
	a.revealFile = func(path string) { revealed = append(revealed, path) }
	choose := func(label string) {
		t.Helper()
		if err := tt.Click("Application menu"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
	}
	choose(revealActiveLabel())
	pump(func() bool { return len(revealed) == 1 })
	if revealed[0] != d.Path() {
		t.Fatal("menu revealed another file", revealed)
	}
	for _, label := range []string{"Connect to Host…", "Open Remote Folder…"} {
		choose(label)
		pump(func() bool { return a.remotePick != nil })
		tt.Advance(200 * time.Millisecond)
		tt.Key(0, ui.KeyEscape)
		if a.remotePick != nil {
			t.Fatal("Escape left picker open", label)
		}
	}
	choose("Connect via SSH URL…")
	pump(func() bool { return a.sshDialog && !a.busy })
	if a.remotePick != nil || a.sshURL != "ssh://" {
		t.Fatal("legacy URL entry was replaced")
	}
	if err := tt.Click("Cancel SSH"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.sshDialog || d.Text() != "private menu buffer\n" || !d.Dirty() || d.ViewClosed() {
		t.Fatal("menu actions changed private buffer")
	}
}
