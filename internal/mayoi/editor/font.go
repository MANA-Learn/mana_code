// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/editor.go font metrics.
package editor

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
	"strconv"
	"strings"
)

// fontMetrics is the editor's font and the metrics of its monospaced cells.
type fontMetrics struct {
	family string
	size   float32
	weight int
	// features are the font's OpenType features, comma separated.
	features string
	// lineHeight is the height of a line as the settings have it, a
	// multiple of size, and lineH the height of a line.
	lineHeight float32
	lineH      float32
	charW      float32
	// tabW is how far apart the platform's text layout puts its tab stops,
	// which is not a number of cells: a tab ends at the next stop.
	tabW float32
}

func newFontMetrics(p settings.Prefs) fontMetrics {
	f := fontMetrics{
		family: p.FontFamily, size: p.FontSize, weight: p.FontWeight, features: strings.Join(p.FontFeatures, ","),
		lineHeight: p.LineHeight, lineH: float32(int(p.FontSize*p.LineHeight + 0.5)),
	}
	w, _ := ui.ShapeText(strings.Repeat("0", 64), f.font(), 0).Size()
	f.charW = w / 64
	if f.tabW, _ = ui.ShapeText("\t", f.font(), 0).Size(); f.tabW <= 0 {
		f.tabW = tabWidth * f.charW
	}
	return f
}

// is reports whether the font is the one the preferences choose.
func (f fontMetrics) is(p settings.Prefs) bool {
	return f.charW != 0 && f.family == p.FontFamily && f.size == p.FontSize && f.weight == p.FontWeight &&
		f.features == strings.Join(p.FontFeatures, ",") && f.lineHeight == p.LineHeight
}

func (f fontMetrics) font() ui.Font {
	return ui.Font{Family: f.family, Size: f.size, Weight: f.weight, Features: f.features}
}

// span is a run of code in the font.
func (f fontMetrics) span(text string, col ui.Color) ui.Span {
	return ui.Span{Text: text, Font: f.family, Size: f.size, Weight: f.weight, Features: f.features, Color: col}
}

// featureList is the font's features as Element.FontFeatures takes them.
func (f fontMetrics) featureList() []string {
	if f.features == "" {
		return nil
	}
	return strings.Split(f.features, ",")
}

// width measures a run from the start of a line as the text area lays it
// out: ASCII by its cells and the tab stops, anything else by shaping it.
func (f fontMetrics) width(s string) float32 {
	var x float32
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\t':
			x = f.afterTab(x)
		case c < 0x80:
			x += f.charW
		default:
			w, _ := ui.ShapeText(s, f.font(), 0).Size()
			return w
		}
	}
	return x
}

// afterTab returns where a tab at x ends: the next tab stop.
func (f fontMetrics) afterTab(x float32) float32 {
	return (float32(int(x/f.tabW+0.001)) + 1) * f.tabW
}

// indentWidth is the width of one level of indent of a style.
func (f fontMetrics) indentWidth(s indentStyle) float32 {
	if s.tabs {
		return f.tabW
	}
	return float32(s.size) * f.charW
}

// gutterWidth is the width of the line numbers of a document of n lines.
func (f fontMetrics) gutterWidth(n int) float32 {
	digits := max(len(strconv.Itoa(n)), 4)
	return float32(digits)*f.charW + 28
}
