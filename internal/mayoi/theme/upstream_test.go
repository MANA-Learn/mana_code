// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/theme_test.go, contrast and TestButtonContrast.
package theme

import (
	"github.com/egoist/mygo/ui"
	"math"
	"testing"
)

// contrast is the WCAG contrast ratio of two opaque colors.
func contrast(x, y ui.Color) float64 {
	lum := func(c ui.Color) float64 {
		ch := func(v uint8) float64 {
			f := float64(v) / 255
			if f <= 0.03928 {
				return f / 12.92
			}
			return math.Pow((f+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
	}
	a, b := lum(x)+0.05, lum(y)+0.05
	return max(a, b) / min(a, b)
}

// A button's label reads on its face, the Accent's and Danger's, at the
// 4.5:1 of WCAG's AA in every theme, and under the pointer, a moment, at
// least at the 3:1 AA asks of large or bold Text.
func TestButtonContrast(t *testing.T) {
	pals := map[string]*Palette{"light": lightPal, "Dark": darkPal, "matrix": matrixPal, "claude light": claudeLightPal, "claude Dark": claudeDarkPal,
		"qoder light": qoderLightPal, "qoder Dark": qoderDarkPal}
	for name, p := range pals {
		for _, pair := range []struct {
			what     string
			fg, back ui.Color
			least    float64
		}{
			{"Fill", p.FillText, p.Fill, 4.5},
			{"Danger", p.DangerText, p.DangerFill, 4.5},
			{"Text", p.Text, p.Editor, 4.5},
			{"Fill hovered", p.FillText, p.FillHover, 3},
			{"Danger hovered", p.DangerText, p.DangerHover, 3},
		} {
			if r := contrast(pair.fg, pair.back); r < pair.least {
				t.Errorf("%s: %s reads at %.2f:1", name, pair.what, r)
			}
		}
	}
}
