// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// MANA integration for the pinned project-logo loader over real OpenSSH.
package projectlogo

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestLoadProjectLogoThroughRealSystemSSH(t *testing.T) {
	h := sshtest.Start(t)
	if _, err := vfs.WriteFile(inDir(h.Dir, "favicon.png"), pngBytes(t, 28, 20), 0600); err != nil {
		t.Fatal(err)
	}
	logo, ok := Load(h.Dir).(*ui.Bitmap)
	if !ok {
		t.Fatal("remote project logo not decoded")
	}
	if w, h := logo.Size(); w != 28 || h != 20 {
		t.Fatal("wrong remote logo dimensions", w, h)
	}
	if _, err := vfs.WriteFile(inDir(h.Dir, "favicon.png"), []byte("broken icon"), 0600); err != nil {
		t.Fatal(err)
	}
	_, raw, _ := remote.Split(h.Dir)
	if _, err := h.Conn.Run(nil, `mkdir -p "$1/public/brand"`, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := vfs.WriteFile(inDir(h.Dir, "index.html"), []byte(`<link rel="icon" href="/brand/mark.png">`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := vfs.WriteFile(inDir(h.Dir, "public/brand/mark.png"), pngBytes(t, 37, 29), 0600); err != nil {
		t.Fatal(err)
	}
	declared, ok := Load(h.Dir).(*ui.Bitmap)
	if !ok {
		t.Fatal("source-declared remote icon not decoded after broken candidate")
	}
	if w, h := declared.Size(); w != 37 || h != 29 {
		t.Fatal("wrong declared remote icon dimensions", w, h)
	}
	h.Conn.Disconnect()
	if Load(h.Dir) != nil {
		t.Fatal("disconnected host produced a logo")
	}
}
