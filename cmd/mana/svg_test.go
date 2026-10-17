// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// SVG preview scenario adapted from Mayoi cmd/mayoi/viewer_test.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; async/dirty safeguards added.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const svgFixture = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32" viewBox="0 0 64 32"><rect width="64" height="32" fill="#36c"/></svg>`

func TestSVGPreviewFollowsUnsavedBufferKeepsLastValidAndCloses(t *testing.T) {
	a, f, old, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "logo.svg")
	if e := os.WriteFile(path, []byte(svgFixture), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != old })
	d := f.active
	if e := tt.Click("SVG preview"); e != nil {
		t.Fatal(e)
	}
	s := f.svg[d]
	pump(func() bool { return s.svg != nil && !s.running })
	if s.w != 64 || s.h != 32 || d.Dirty() {
		t.Fatal("initial SVG preview", s.w, s.h, s.err)
	}
	if box, ok := tt.Find("SVG preview logo.svg"); !ok || box.W < 50 || box.H < 50 {
		t.Fatal("SVG pane has no usable layout", box, ok)
	}
	d.SetText(strings.Replace(svgFixture, `width="64"`, `width="96"`, 1))
	tt.Frame()
	pump(func() bool { return s.w == 96 && !s.running })
	valid := s.svg
	d.SetText("not an SVG")
	tt.Frame()
	pump(func() bool { return s.err != "" && !s.running })
	if s.svg != valid || !d.Dirty() {
		t.Fatal("parse failure lost image or dirty source")
	}
	d.SetText(svgFixture)
	tt.Frame()
	pump(func() bool { return s.err == "" && s.w == 64 && !s.running })
	a.runCommand("view.zoomIn")
	if s.view.Percent() != "150%" {
		t.Fatal("zoom command did not target SVG", s.view.Percent())
	}
	a.runCommand("view.zoomReset")
	if root := os.Getenv("MANA_TEST_SCREENSHOTS"); root != "" {
		if e := os.MkdirAll(root, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(root, "prototype-0.26-svg-preview.png"))
		if e != nil {
			t.Fatal(e)
		}
		tt.Frame()
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	// Queue an old immutable snapshot, then supersede it before callbacks run.
	d.SetText(strings.Replace(svgFixture, `width="64"`, `width="128"`, 1))
	s = &svgState{enabled: true}
	f.svg[d] = s
	a.followSVG(f, d, s)
	d.SetText(strings.Replace(svgFixture, `width="64"`, `width="192"`, 1))
	a.followSVG(f, d, s)
	pump(func() bool { return s.w == 192 && !s.running })
	if s.version != d.Version() {
		t.Fatal("stale SVG version published")
	}
	d.SetText(svgFixture)
	tt.Frame()
	a.discardFile(f, d)
	pump(func() bool { return !s.running })
	if f.svg[d] != nil || f.active != old || old.Text() != "disk\n" {
		t.Fatal("closed preview leaked into old buffer")
	}
}

func TestSVGPreviewLimitsAndFractionalDimensions(t *testing.T) {
	if _, _, _, e := parseSVG(strings.Repeat(" ", (2<<20)+1)); e == nil {
		t.Fatal("oversized SVG accepted")
	}
	if _, _, _, e := parseSVG(strings.Replace(svgFixture, `width="64"`, `width="1000001"`, 1)); e == nil {
		t.Fatal("huge SVG viewport accepted")
	}
	_, w, h, e := parseSVG(strings.Replace(svgFixture, `width="64"`, `width="64.5"`, 1))
	if e != nil || w != 64.5 || h != 32 {
		t.Fatal("fractional SVG dimensions truncated", w, h, e)
	}
}

func TestSVGPreviewMacroWaitsForAsyncParseBeforeZoom(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	if e := os.WriteFile(filepath.Join(f.root, "macro.svg"), []byte(svgFixture), 0600); e != nil {
		t.Fatal(e)
	}
	startMacro(t, a, `[{"command":"vscode.open","args":"macro.svg"},"view.togglePreview","view.zoomIn"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil })
	s := f.svg[f.active]
	if s == nil || s.svg == nil || s.view.Percent() != "150%" {
		t.Fatal("macro zoom ran before SVG parse", a.status)
	}
}
