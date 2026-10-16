// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/theme.go applyTheme and panel.go termTheme.
package theme

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

func Apply(c *ui.Context, name, appearance, font string) *Palette {
	t := *c.Theme()
	dark := t.Dark
	if appearance != "" {
		dark = appearance == "dark"
	}
	p := For(name, dark)
	t.Dark = p.Dark
	t.Background = p.Editor
	t.Accent, t.AccentText = p.Fill, p.FillText
	t.AccentHover, t.AccentPressed = p.FillHover, p.FillPressed
	t.Danger, t.Warning, t.Success = p.Danger, p.Modified, p.Added
	t.Selection, t.Border = p.Selection, p.Border
	t.Text, t.TextMuted = p.Text, p.Muted
	t.Focus = p.AccentDim
	t.Radius, t.Spacing, t.FontSize, t.ScrollbarWidth = 6, 3.5, 13, 8
	t.Surface, t.SurfaceHover, t.SurfacePressed = p.Surface, p.SurfaceHover, p.SurfacePressed
	t.Scrollbar, t.Inverse, t.InverseText = p.Scrollbar, p.Inverse, p.InverseText
	if p.Mono {
		t.Font = font
	}
	c.SetTheme(&t)
	return p
}

func (p *Palette) Terminal() *terminal.Theme {
	return &terminal.Theme{Foreground: p.Text, Background: p.Panel, Cursor: p.Accent, Selection: p.Selection, Palette: p.Ansi}
}
