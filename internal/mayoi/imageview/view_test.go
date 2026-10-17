// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Geometry/input scenarios adapted from Mayoi viewer_test.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, with bounded read tests.
package imageview

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/theme"
	"mana/internal/sshtest"
)

func TestImageLoadThroughRealSystemSSH(t *testing.T) {
	h := sshtest.Start(t)
	var data bytes.Buffer
	if e := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 24, 18))); e != nil {
		t.Fatal(e)
	}
	host, root, _ := remote.Split(h.Dir)
	if _, e := h.Conn.WriteFile(root+"/remote image.png", data.Bytes()); e != nil {
		t.Fatal(e)
	}
	img, e := Load(h.Dir, remote.Path(host, root+"/remote image.png"))
	if e != nil || img.Width != 24 || img.Height != 18 {
		t.Fatal("SSH image load", img, e)
	}
}

func TestGeometryFitZoomPanAndNativeInput(t *testing.T) {
	v := &View{}
	v.Set(ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 800, 600))), 800, 600)
	tt := ui.NewTester(func(c *ui.Context) { v.Render(c, theme.For("", true), "Image test") }, 400, 300)
	tt.Frame() // The upstream viewer reads the previous layout's pane bounds.
	if got := v.fitScale(400, 300); got <= 0 || got >= 1 {
		t.Fatal("fit", got)
	}
	v.Zoom(1)
	if v.zoom != 0.5 {
		t.Fatal("first zoom step", v.zoom)
	}
	v.Zoom(0)
	// The native Tester scroll helper carries no modifiers (same constraint
	// as upstream viewer_test.go); pass the modified event to the handler.
	v.Input(ui.InputEvent{Kind: ui.InputScroll, Mods: ui.Ctrl, X: 150, Y: 100, DY: -4})
	if v.zoom <= 0 || v.zoom <= v.fitScale(v.paneW, v.paneH) {
		t.Fatal("pointer zoom failed", v.zoom)
	}
	v.zoom = 2
	v.panX, v.panY = 1e6, -1e6
	r := v.place(400, 300)
	if r.X > 0 || r.X+r.W < 400 || r.Y > 0 || r.Y+r.H < 300 {
		t.Fatal("pan escaped pane", r)
	}
	tt.Press(180, 130)
	tt.Move(160, 110)
	tt.Release(160, 110)
	if v.grab {
		t.Fatal("drag did not release")
	}
	v.Zoom(0)
	if v.zoom != 0 || v.panX != 0 || v.panY != 0 {
		t.Fatal("reset did not fit")
	}
}

func TestBoundedImageLoadAndContainment(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "透明.png")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 8, 6))); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	img, e := Load(root, path)
	if e != nil || img.Width != 8 || img.Height != 6 || img.Bytes == 0 {
		t.Fatal("valid PNG", img, e)
	}
	outside := filepath.Join(t.TempDir(), "outside.png")
	data, _ := os.ReadFile(path)
	if e = os.WriteFile(outside, data, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = Load(root, outside); e == nil {
		t.Fatal("outside workspace accepted")
	}
	// A valid IHDR with huge dimensions must be refused before pixel decode.
	binary.BigEndian.PutUint32(data[16:20], 8192)
	binary.BigEndian.PutUint32(data[20:24], 8192)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = Load(root, path); e == nil || !strings.Contains(e.Error(), "megapixels") {
		t.Fatal("pixel limit", e)
	}
	f, e = os.Create(filepath.Join(root, "large.png"))
	if e != nil {
		t.Fatal(e)
	}
	e = f.Truncate(MaxBytes + 1)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Load(root, filepath.Join(root, "large.png")); e == nil || !strings.Contains(e.Error(), "32 MiB") {
		t.Fatal("byte limit", e)
	}
	if IsImage("code.go") || !IsImage("PHOTO.JPEG") {
		t.Fatal("image suffix selection")
	}
}
