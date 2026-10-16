// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/theme.go.
// MANA adaptation: exported palette and selectors; see UPSTREAM.md.
package theme

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mana/internal/mayoi/highlight"
)

// Palette is Mayoi's look: the colors of its Chrome, of the code and of
// the terminal, for a light or a Dark window, or for a theme of its own as
// The Matrix. Widgets take theirs from the ui.Theme that applyTheme
// derives from it.
type Palette struct {
	Dark bool
	// Mono draws the whole window in the code's font, and the icons of
	// files in the Palette's own colors rather than their languages'.
	Mono bool

	Editor    ui.Color // the Editor and the terminal
	Chrome    ui.Color // the sidebar, the tab strip and the Panel's header
	Panel     ui.Color // the bottom Panel
	Border    ui.Color
	Hover     ui.Color
	Active    ui.Color // a chosen row
	Text      ui.Color
	Muted     ui.Color
	Faint     ui.Color
	Accent    ui.Color
	AccentDim ui.Color
	// Fill is the Accent as a button's background, under FillText, and
	// FillHover and FillPressed the button under the pointer and pressed.
	Fill, FillHover, FillPressed, FillText ui.Color
	// DangerFill is Danger as a button's background, under DangerText,
	// for a button that loses something, as Discard; DangerHover and
	// DangerPressed are derived from it.
	DangerFill, DangerHover, DangerPressed, DangerText ui.Color
	// The faces of controls, as the theme's Surface, SurfaceHover and
	// SurfacePressed.
	Surface, SurfaceHover, SurfacePressed ui.Color
	Scrollbar                             ui.Color
	// Inverse fills tooltips and toasts, under InverseText: zero for the
	// theme's own.
	Inverse, InverseText ui.Color
	Line                 ui.Color // the caret's Line
	Selection            ui.Color
	// The Selection as the Editor paints it, opaque over its background:
	// while it has the keyboard, and fainter while it has not.
	Selected, SelectedDim ui.Color
	Gutter                ui.Color // Line numbers
	GutterNow             ui.Color // the caret's Line number
	Status                ui.Color
	StatusFg              ui.Color
	Modified              ui.Color
	Danger                ui.Color
	Match                 ui.Color // a Match of find
	MatchNow              ui.Color // the current Match
	MatchRing             ui.Color
	Guide                 ui.Color // indent guides
	GuideNow              ui.Color // the Guide of the caret's block
	Bracket               ui.Color // the brackets paired at the caret
	Word                  ui.Color // the other occurrences of the Word at the caret
	Cursor                ui.Color // the block Cursor of vim's normal mode
	Shadow                ui.Color
	Added                 ui.Color // lines Changed since Git's last commit
	Changed               ui.Color
	Removed               ui.Color

	Syntax [highlight.Kinds]ui.Color
	// Ansi is the terminal's 16 colors: black, red, green, yellow, blue,
	// magenta, cyan and white, then their bright kinds.
	Ansi [16]ui.Color
}

func darkPalette() *Palette {
	p := &Palette{
		Dark:      true,
		Editor:    ui.RGB(0x18, 0x18, 0x1d),
		Chrome:    ui.RGB(0x13, 0x13, 0x17),
		Panel:     ui.RGB(0x15, 0x15, 0x19),
		Border:    ui.RGB(0x26, 0x26, 0x2e),
		Hover:     ui.RGBA(255, 255, 255, 0.045),
		Active:    ui.RGBA(139, 124, 246, 0.16),
		Text:      ui.RGB(0xd6, 0xd6, 0xde),
		Muted:     ui.RGB(0x8c, 0x8c, 0x99),
		Faint:     ui.RGB(0x66, 0x66, 0x72),
		Accent:    ui.RGB(0x8b, 0x7c, 0xf6),
		AccentDim: ui.RGBA(139, 124, 246, 0.55),
		Line:      ui.RGBA(255, 255, 255, 0.035),
		Selection: ui.RGBA(139, 124, 246, 0.30),
		Gutter:    ui.RGB(0x62, 0x62, 0x6e),
		GutterNow: ui.RGB(0xb9, 0xb9, 0xc6),
		Status:    ui.RGB(0x13, 0x13, 0x17),
		StatusFg:  ui.RGB(0x8c, 0x8c, 0x99),
		Modified:  ui.RGB(0xe8, 0xb8, 0x6d),
		Danger:    ui.RGB(0xf0, 0x71, 0x8b),
		Match:     ui.RGBA(232, 184, 109, 0.20),
		MatchNow:  ui.RGBA(232, 184, 109, 0.38),
		MatchRing: ui.RGBA(232, 184, 109, 0.85),
		Guide:     ui.RGBA(255, 255, 255, 0.065),
		GuideNow:  ui.RGBA(255, 255, 255, 0.22),
		Bracket:   ui.RGBA(255, 255, 255, 0.30),
		Word:      ui.RGBA(255, 255, 255, 0.075),
		Shadow:    ui.RGBA(0, 0, 0, 0.35),
		Added:     ui.RGB(0x4f, 0xa8, 0x6d),
		Changed:   ui.RGB(0x5a, 0x8e, 0xe0),
		Removed:   ui.RGB(0xe0, 0x60, 0x7e),
		// The Dark Accent is light, for marks on a Dark ground: white on
		// it would be hard to read, so buttons take a deeper purple, with
		// white on it at 4.6:1.
		Fill:     ui.RGB(0x72, 0x60, 0xe3),
		FillText: ui.RGB(0xff, 0xff, 0xff),
		// The Danger of a Dark window is light, as the Accent is: white
		// on it would be hard to read.
		DangerFill:     ui.RGB(0xbb, 0x32, 0x53),
		DangerText:     ui.RGB(0xff, 0xff, 0xff),
		Surface:        ui.RGB(0x20, 0x20, 0x27),
		SurfaceHover:   ui.RGB(0x27, 0x27, 0x30),
		SurfacePressed: ui.RGB(0x2e, 0x2e, 0x38),
		Scrollbar:      ui.RGBA(255, 255, 255, 0.16),
		Inverse:        ui.RGB(0x2b, 0x2b, 0x34),
		InverseText:    ui.RGB(0xe6, 0xe6, 0xee),
		Ansi: [16]ui.Color{
			ui.RGB(0x2a, 0x2a, 0x33), ui.RGB(0xf0, 0x71, 0x8b), ui.RGB(0xa9, 0xd4, 0x8f), ui.RGB(0xe8, 0xc4, 0x82),
			ui.RGB(0x8f, 0xb4, 0xff), ui.RGB(0xb9, 0x9c, 0xf7), ui.RGB(0x7d, 0xcf, 0xe0), ui.RGB(0xd6, 0xd6, 0xde),
			ui.RGB(0x5a, 0x5a, 0x66), ui.RGB(0xff, 0x8f, 0xa5), ui.RGB(0xbf, 0xe6, 0xa5), ui.RGB(0xf5, 0xd6, 0x99),
			ui.RGB(0xa9, 0xc6, 0xff), ui.RGB(0xcd, 0xb5, 0xfa), ui.RGB(0x9e, 0xe0, 0xee), ui.RGB(0xff, 0xff, 0xff),
		},
	}
	p.FillHover, p.FillPressed = p.Fill.Mix(white, 0.1), p.Fill.Mix(black, 0.15)
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0xb9, 0x9c, 0xf7)
	s[highlight.Type] = ui.RGB(0x7d, 0xcf, 0xe0)
	s[highlight.Function] = ui.RGB(0x8f, 0xb4, 0xff)
	s[highlight.String] = ui.RGB(0xa9, 0xd4, 0x8f)
	s[highlight.Number] = ui.RGB(0xf2, 0xa6, 0x79)
	s[highlight.Comment] = ui.RGB(0x74, 0x74, 0x81)
	s[highlight.Operator] = ui.RGB(0xa0, 0xa5, 0xb8)
	s[highlight.Punctuation] = ui.RGB(0x8a, 0x8e, 0x9e)
	s[highlight.Constant] = ui.RGB(0xf2, 0xa6, 0x79)
	s[highlight.Builtin] = ui.RGB(0xe8, 0xc4, 0x82)
	s[highlight.Tag] = ui.RGB(0xf5, 0x90, 0xa8)
	s[highlight.Attribute] = ui.RGB(0xe8, 0xc4, 0x82)
	s[highlight.Variable] = ui.RGB(0xe2, 0xe2, 0xea)
	s[highlight.Heading] = ui.RGB(0x8f, 0xb4, 0xff)
	s[highlight.Deleted] = ui.RGB(0xf0, 0x71, 0x8b)
	s[highlight.Inserted] = ui.RGB(0xa9, 0xd4, 0x8f)
	return p
}

func lightPalette() *Palette {
	p := &Palette{
		Editor:         ui.RGB(0xfc, 0xfc, 0xfd),
		Chrome:         ui.RGB(0xf4, 0xf4, 0xf7),
		Panel:          ui.RGB(0xf8, 0xf8, 0xfa),
		Border:         ui.RGB(0xe4, 0xe4, 0xea),
		Hover:          ui.RGBA(0, 0, 0, 0.04),
		Active:         ui.RGBA(109, 91, 208, 0.12),
		Text:           ui.RGB(0x2a, 0x2a, 0x33),
		Muted:          ui.RGB(0x6c, 0x6c, 0x79),
		Faint:          ui.RGB(0x8e, 0x8e, 0x9a),
		Accent:         ui.RGB(0x6d, 0x5b, 0xd0),
		AccentDim:      ui.RGBA(109, 91, 208, 0.5),
		Line:           ui.RGBA(0, 0, 0, 0.03),
		Selection:      ui.RGBA(109, 91, 208, 0.20),
		Gutter:         ui.RGB(0x93, 0x93, 0x9f),
		GutterNow:      ui.RGB(0x4a, 0x4a, 0x55),
		Status:         ui.RGB(0xf4, 0xf4, 0xf7),
		StatusFg:       ui.RGB(0x6c, 0x6c, 0x79),
		Modified:       ui.RGB(0xc4, 0x86, 0x2a),
		Danger:         ui.RGB(0xd0, 0x36, 0x5a),
		Match:          ui.RGBA(230, 160, 40, 0.22),
		MatchNow:       ui.RGBA(230, 160, 40, 0.42),
		MatchRing:      ui.RGBA(196, 120, 20, 0.9),
		Guide:          ui.RGBA(0, 0, 0, 0.07),
		GuideNow:       ui.RGBA(0, 0, 0, 0.24),
		Bracket:        ui.RGBA(0, 0, 0, 0.28),
		Word:           ui.RGBA(0, 0, 0, 0.065),
		Shadow:         ui.RGBA(0, 0, 0, 0.12),
		Added:          ui.RGB(0x3f, 0xa3, 0x63),
		Changed:        ui.RGB(0x4a, 0x7f, 0xd4),
		Removed:        ui.RGB(0xd6, 0x45, 0x6a),
		Fill:           ui.RGB(0x6d, 0x5b, 0xd0),
		FillText:       ui.RGB(0xff, 0xff, 0xff),
		DangerFill:     ui.RGB(0xd0, 0x36, 0x5a),
		DangerText:     ui.RGB(0xff, 0xff, 0xff),
		Surface:        ui.RGB(0xff, 0xff, 0xff),
		SurfaceHover:   ui.RGB(0xf2, 0xf2, 0xf6),
		SurfacePressed: ui.RGB(0xea, 0xea, 0xf0),
		Scrollbar:      ui.RGBA(0, 0, 0, 0.18),
		Ansi: [16]ui.Color{
			ui.RGB(0x2a, 0x2a, 0x33), ui.RGB(0xc8, 0x26, 0x4f), ui.RGB(0x3d, 0x8a, 0x28), ui.RGB(0xa8, 0x6a, 0x0c),
			ui.RGB(0x2a, 0x5b, 0xd7), ui.RGB(0x7c, 0x3b, 0xd6), ui.RGB(0x0b, 0x7c, 0x99), ui.RGB(0xa3, 0xa3, 0xae),
			ui.RGB(0x6c, 0x6c, 0x79), ui.RGB(0xe0, 0x40, 0x5f), ui.RGB(0x4f, 0xa6, 0x3a), ui.RGB(0xc4, 0x86, 0x2a),
			ui.RGB(0x4a, 0x78, 0xe8), ui.RGB(0x95, 0x58, 0xe8), ui.RGB(0x1a, 0x9c, 0xbd), ui.RGB(0xd6, 0xd6, 0xde),
		},
	}
	p.FillHover, p.FillPressed = p.Fill.Mix(black, 0.1), p.Fill.Mix(black, 0.22)
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0x7c, 0x3b, 0xd6)
	s[highlight.Type] = ui.RGB(0x0b, 0x7c, 0x99)
	s[highlight.Function] = ui.RGB(0x2a, 0x5b, 0xd7)
	s[highlight.String] = ui.RGB(0x3d, 0x8a, 0x28)
	s[highlight.Number] = ui.RGB(0xc2, 0x57, 0x1a)
	s[highlight.Comment] = ui.RGB(0x86, 0x86, 0x92)
	s[highlight.Operator] = ui.RGB(0x55, 0x5a, 0x6b)
	s[highlight.Punctuation] = ui.RGB(0x6c, 0x6f, 0x80)
	s[highlight.Constant] = ui.RGB(0xc2, 0x57, 0x1a)
	s[highlight.Builtin] = ui.RGB(0xa8, 0x6a, 0x0c)
	s[highlight.Tag] = ui.RGB(0xc8, 0x26, 0x4f)
	s[highlight.Attribute] = ui.RGB(0xa8, 0x6a, 0x0c)
	s[highlight.Variable] = ui.RGB(0x2a, 0x2a, 0x33)
	s[highlight.Heading] = ui.RGB(0x2a, 0x5b, 0xd7)
	s[highlight.Deleted] = ui.RGB(0xc8, 0x26, 0x4f)
	s[highlight.Inserted] = ui.RGB(0x3d, 0x8a, 0x28)
	return p
}

// matrixPalette is The Matrix: phosphor green on black, the code in
// greens told apart by their brightness. What is Removed or failed stays
// red, and what is Changed or found amber, so diffs and errors still
// read.
func matrixPalette() *Palette {
	p := &Palette{
		Dark:      true,
		Mono:      true,
		Editor:    ui.RGB(0x05, 0x0a, 0x06),
		Chrome:    ui.RGB(0x02, 0x05, 0x03),
		Panel:     ui.RGB(0x04, 0x08, 0x06),
		Border:    ui.RGB(0x0f, 0x2a, 0x16),
		Hover:     ui.RGBA(0, 255, 65, 0.06),
		Active:    ui.RGBA(0, 255, 65, 0.14),
		Text:      ui.RGB(0x4a, 0xf0, 0x7a),
		Muted:     ui.RGB(0x2a, 0x9d, 0x4c),
		Faint:     ui.RGB(0x1a, 0x5c, 0x2e),
		Accent:    ui.RGB(0x00, 0xff, 0x41),
		AccentDim: ui.RGBA(0, 255, 65, 0.5),
		Line:      ui.RGBA(0, 255, 65, 0.04),
		Selection: ui.RGBA(0, 255, 65, 0.22),
		Gutter:    ui.RGB(0x1f, 0x6b, 0x36),
		GutterNow: ui.RGB(0x6d, 0xff, 0x94),
		Status:    ui.RGB(0x02, 0x05, 0x03),
		StatusFg:  ui.RGB(0x2a, 0x9d, 0x4c),
		Modified:  ui.RGB(0xd9, 0xb4, 0x4a),
		Danger:    ui.RGB(0xff, 0x4a, 0x5a),
		Match:     ui.RGBA(217, 180, 74, 0.22),
		MatchNow:  ui.RGBA(217, 180, 74, 0.40),
		MatchRing: ui.RGBA(217, 180, 74, 0.85),
		Guide:     ui.RGBA(0, 255, 65, 0.07),
		GuideNow:  ui.RGBA(0, 255, 65, 0.25),
		Bracket:   ui.RGBA(0, 255, 65, 0.35),
		Word:      ui.RGBA(0, 255, 65, 0.09),
		Shadow:    ui.RGBA(0, 0, 0, 0.6),
		Added:     ui.RGB(0x00, 0xd4, 0x3a),
		Changed:   ui.RGB(0x3f, 0xd0, 0xb0),
		Removed:   ui.RGB(0xe0, 0x50, 0x5e),
		// Black on the green, as a terminal's inverted Text.
		Fill:           ui.RGB(0x00, 0xd4, 0x3a),
		FillText:       ui.RGB(0x00, 0x00, 0x00),
		DangerFill:     ui.RGB(0xff, 0x4a, 0x5a),
		DangerText:     ui.RGB(0x00, 0x00, 0x00),
		Surface:        ui.RGB(0x08, 0x14, 0x0b),
		SurfaceHover:   ui.RGB(0x0c, 0x1d, 0x10),
		SurfacePressed: ui.RGB(0x10, 0x26, 0x15),
		Scrollbar:      ui.RGBA(0, 255, 65, 0.2),
		Inverse:        ui.RGB(0x0f, 0x2a, 0x16),
		InverseText:    ui.RGB(0x8d, 0xff, 0xad),
		Ansi: [16]ui.Color{
			ui.RGB(0x0a, 0x1a, 0x0e), ui.RGB(0xe0, 0x50, 0x5e), ui.RGB(0x00, 0xff, 0x41), ui.RGB(0xd9, 0xb4, 0x4a),
			ui.RGB(0x2f, 0xbf, 0x8f), ui.RGB(0x8f, 0xd9, 0x4a), ui.RGB(0x00, 0xff, 0x9c), ui.RGB(0x4a, 0xf0, 0x7a),
			ui.RGB(0x1f, 0x7a, 0x3a), ui.RGB(0xff, 0x6b, 0x78), ui.RGB(0x6d, 0xff, 0x94), ui.RGB(0xf0, 0xd0, 0x70),
			ui.RGB(0x5f, 0xe8, 0xc4), ui.RGB(0xb0, 0xf0, 0x70), ui.RGB(0x7d, 0xff, 0xcf), ui.RGB(0xc8, 0xff, 0xd6),
		},
	}
	p.FillHover, p.FillPressed = p.Fill.Mix(white, 0.15), p.Fill.Mix(black, 0.15)
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0xb6, 0xff, 0xc8)
	s[highlight.Type] = ui.RGB(0x00, 0xff, 0x9c)
	s[highlight.Function] = ui.RGB(0x66, 0xff, 0x8a)
	s[highlight.String] = ui.RGB(0x8f, 0xd9, 0x4a)
	s[highlight.Number] = ui.RGB(0xc8, 0xff, 0x5a)
	s[highlight.Comment] = ui.RGB(0x1f, 0x7a, 0x3a)
	s[highlight.Operator] = ui.RGB(0x3f, 0xbf, 0x63)
	s[highlight.Punctuation] = ui.RGB(0x2e, 0x8f, 0x4a)
	s[highlight.Constant] = ui.RGB(0xc8, 0xff, 0x5a)
	s[highlight.Builtin] = ui.RGB(0x7d, 0xff, 0xcf)
	s[highlight.Tag] = ui.RGB(0x00, 0xff, 0x9c)
	s[highlight.Attribute] = ui.RGB(0x8f, 0xd9, 0x4a)
	s[highlight.Variable] = ui.RGB(0x5a, 0xf5, 0x8a)
	s[highlight.Heading] = ui.RGB(0xb6, 0xff, 0xc8)
	s[highlight.Deleted] = p.Removed
	s[highlight.Inserted] = p.Added
	return p
}

// claudeDarkPalette is Claude in a Dark window: Anthropic's warm
// near-black and cloud, with Claude's orange for the Accent.
func claudeDarkPalette() *Palette {
	p := &Palette{
		Dark:      true,
		Editor:    ui.RGB(0x1f, 0x1e, 0x1d),
		Chrome:    ui.RGB(0x19, 0x19, 0x18),
		Panel:     ui.RGB(0x1c, 0x1b, 0x1a),
		Border:    ui.RGB(0x2e, 0x2c, 0x2a),
		Hover:     ui.RGBA(255, 245, 230, 0.045),
		Active:    ui.RGBA(217, 119, 87, 0.16),
		Text:      ui.RGB(0xe8, 0xe6, 0xdc),
		Muted:     ui.RGB(0xa3, 0x9e, 0x93),
		Faint:     ui.RGB(0x75, 0x71, 0x6a),
		Accent:    ui.RGB(0xd9, 0x77, 0x57),
		AccentDim: ui.RGBA(217, 119, 87, 0.55),
		Line:      ui.RGBA(255, 245, 230, 0.035),
		Selection: ui.RGBA(217, 119, 87, 0.28),
		Gutter:    ui.RGB(0x6b, 0x67, 0x5f),
		GutterNow: ui.RGB(0xc4, 0xbf, 0xb3),
		Status:    ui.RGB(0x19, 0x19, 0x18),
		StatusFg:  ui.RGB(0xa3, 0x9e, 0x93),
		Modified:  ui.RGB(0xe3, 0xb2, 0x5f),
		Danger:    ui.RGB(0xe8, 0x70, 0x5f),
		Match:     ui.RGBA(227, 178, 95, 0.20),
		MatchNow:  ui.RGBA(227, 178, 95, 0.38),
		MatchRing: ui.RGBA(227, 178, 95, 0.85),
		Guide:     ui.RGBA(255, 245, 230, 0.065),
		GuideNow:  ui.RGBA(255, 245, 230, 0.22),
		Bracket:   ui.RGBA(255, 245, 230, 0.30),
		Word:      ui.RGBA(255, 245, 230, 0.075),
		Shadow:    ui.RGBA(0, 0, 0, 0.35),
		Added:     ui.RGB(0x7b, 0xa0, 0x5b),
		Changed:   ui.RGB(0x6a, 0x9b, 0xcc),
		Removed:   ui.RGB(0xd9, 0x63, 0x4f),
		// White on Claude's orange reads at 3:1, so buttons take a
		// deeper one, with white on it at 4.6:1.
		Fill:           ui.RGB(0xb8, 0x57, 0x3a),
		FillText:       ui.RGB(0xff, 0xff, 0xff),
		DangerFill:     ui.RGB(0xb5, 0x40, 0x2f),
		DangerText:     ui.RGB(0xff, 0xff, 0xff),
		Surface:        ui.RGB(0x26, 0x25, 0x23),
		SurfaceHover:   ui.RGB(0x2d, 0x2b, 0x29),
		SurfacePressed: ui.RGB(0x34, 0x32, 0x2f),
		Scrollbar:      ui.RGBA(255, 245, 230, 0.16),
		Inverse:        ui.RGB(0x30, 0x2e, 0x2b),
		InverseText:    ui.RGB(0xf0, 0xee, 0xe6),
		Ansi: [16]ui.Color{
			ui.RGB(0x2e, 0x2c, 0x2a), ui.RGB(0xe8, 0x70, 0x5f), ui.RGB(0x9c, 0xbf, 0x7a), ui.RGB(0xe3, 0xb2, 0x5f),
			ui.RGB(0x6a, 0x9b, 0xcc), ui.RGB(0xc6, 0x8f, 0xb5), ui.RGB(0x7f, 0xbf, 0xb3), ui.RGB(0xe8, 0xe6, 0xdc),
			ui.RGB(0x6b, 0x67, 0x5f), ui.RGB(0xf0, 0x8a, 0x78), ui.RGB(0xb3, 0xd4, 0x96), ui.RGB(0xf0, 0xc8, 0x7e),
			ui.RGB(0x8f, 0xb6, 0xdd), ui.RGB(0xd9, 0xa8, 0xcb), ui.RGB(0x9f, 0xd6, 0xcb), ui.RGB(0xfa, 0xf9, 0xf5),
		},
	}
	p.FillHover, p.FillPressed = p.Fill.Mix(white, 0.1), p.Fill.Mix(black, 0.15)
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0xd9, 0x77, 0x57)
	s[highlight.Type] = ui.RGB(0x7f, 0xbf, 0xb3)
	s[highlight.Function] = ui.RGB(0x8f, 0xb6, 0xdd)
	s[highlight.String] = ui.RGB(0xb3, 0xc9, 0x8a)
	s[highlight.Number] = ui.RGB(0xd4, 0xa2, 0x7f)
	s[highlight.Comment] = ui.RGB(0x7d, 0x78, 0x6f)
	s[highlight.Operator] = ui.RGB(0xb0, 0xaa, 0x9e)
	s[highlight.Punctuation] = ui.RGB(0x93, 0x8d, 0x82)
	s[highlight.Constant] = ui.RGB(0xd4, 0xa2, 0x7f)
	s[highlight.Builtin] = ui.RGB(0xe3, 0xb2, 0x5f)
	s[highlight.Tag] = ui.RGB(0xe8, 0x70, 0x5f)
	s[highlight.Attribute] = ui.RGB(0xe3, 0xb2, 0x5f)
	s[highlight.Variable] = ui.RGB(0xeb, 0xe9, 0xe0)
	s[highlight.Heading] = ui.RGB(0xd9, 0x77, 0x57)
	s[highlight.Deleted] = ui.RGB(0xe8, 0x70, 0x5f)
	s[highlight.Inserted] = ui.RGB(0x9c, 0xbf, 0x7a)
	return p
}

// claudeLightPalette is Claude in a light window: Anthropic's ivory and
// near-black, with a deeper orange for the Accent, for marks on a light
// ground.
func claudeLightPalette() *Palette {
	p := &Palette{
		Editor:         ui.RGB(0xfa, 0xf9, 0xf5),
		Chrome:         ui.RGB(0xf0, 0xee, 0xe6),
		Panel:          ui.RGB(0xf5, 0xf4, 0xee),
		Border:         ui.RGB(0xe3, 0xdf, 0xd3),
		Hover:          ui.RGBA(20, 20, 19, 0.045),
		Active:         ui.RGBA(201, 100, 66, 0.13),
		Text:           ui.RGB(0x14, 0x14, 0x13),
		Muted:          ui.RGB(0x6b, 0x67, 0x5f),
		Faint:          ui.RGB(0x93, 0x8d, 0x82),
		Accent:         ui.RGB(0xc9, 0x64, 0x42),
		AccentDim:      ui.RGBA(201, 100, 66, 0.5),
		Line:           ui.RGBA(20, 20, 19, 0.03),
		Selection:      ui.RGBA(217, 119, 87, 0.22),
		Gutter:         ui.RGB(0xa3, 0x9e, 0x93),
		GutterNow:      ui.RGB(0x3d, 0x3a, 0x35),
		Status:         ui.RGB(0xf0, 0xee, 0xe6),
		StatusFg:       ui.RGB(0x6b, 0x67, 0x5f),
		Modified:       ui.RGB(0xb5, 0x79, 0x1f),
		Danger:         ui.RGB(0xbf, 0x4d, 0x3a),
		Match:          ui.RGBA(212, 162, 64, 0.24),
		MatchNow:       ui.RGBA(212, 162, 64, 0.44),
		MatchRing:      ui.RGBA(181, 121, 31, 0.9),
		Guide:          ui.RGBA(20, 20, 19, 0.07),
		GuideNow:       ui.RGBA(20, 20, 19, 0.24),
		Bracket:        ui.RGBA(20, 20, 19, 0.28),
		Word:           ui.RGBA(20, 20, 19, 0.065),
		Shadow:         ui.RGBA(40, 30, 20, 0.12),
		Added:          ui.RGB(0x5e, 0x8a, 0x3a),
		Changed:        ui.RGB(0x4a, 0x7f, 0xb5),
		Removed:        ui.RGB(0xc4, 0x51, 0x3c),
		Fill:           ui.RGB(0xb8, 0x57, 0x3a),
		FillText:       ui.RGB(0xff, 0xff, 0xff),
		DangerFill:     ui.RGB(0xbf, 0x4d, 0x3a),
		DangerText:     ui.RGB(0xff, 0xff, 0xff),
		Surface:        ui.RGB(0xff, 0xff, 0xff),
		SurfaceHover:   ui.RGB(0xf5, 0xf3, 0xec),
		SurfacePressed: ui.RGB(0xec, 0xe9, 0xdf),
		Scrollbar:      ui.RGBA(20, 20, 19, 0.18),
		Ansi: [16]ui.Color{
			ui.RGB(0x14, 0x14, 0x13), ui.RGB(0xbf, 0x4d, 0x3a), ui.RGB(0x5e, 0x8a, 0x3a), ui.RGB(0xa3, 0x68, 0x0f),
			ui.RGB(0x3b, 0x6e, 0xa8), ui.RGB(0x9a, 0x4f, 0x86), ui.RGB(0x2f, 0x83, 0x78), ui.RGB(0xb0, 0xaa, 0x9e),
			ui.RGB(0x6b, 0x67, 0x5f), ui.RGB(0xd9, 0x63, 0x4f), ui.RGB(0x76, 0xa3, 0x4f), ui.RGB(0xc4, 0x86, 0x2a),
			ui.RGB(0x5a, 0x8c, 0xc4), ui.RGB(0xb5, 0x6a, 0xa1), ui.RGB(0x45, 0xa0, 0x93), ui.RGB(0xe3, 0xdf, 0xd3),
		},
	}
	p.FillHover, p.FillPressed = p.Fill.Mix(black, 0.1), p.Fill.Mix(black, 0.22)
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0xb8, 0x57, 0x3a)
	s[highlight.Type] = ui.RGB(0x2f, 0x83, 0x78)
	s[highlight.Function] = ui.RGB(0x3b, 0x6e, 0xa8)
	s[highlight.String] = ui.RGB(0x5e, 0x8a, 0x3a)
	s[highlight.Number] = ui.RGB(0xa8, 0x5a, 0x1f)
	s[highlight.Comment] = ui.RGB(0x93, 0x8d, 0x82)
	s[highlight.Operator] = ui.RGB(0x5c, 0x58, 0x50)
	s[highlight.Punctuation] = ui.RGB(0x75, 0x71, 0x6a)
	s[highlight.Constant] = ui.RGB(0xa8, 0x5a, 0x1f)
	s[highlight.Builtin] = ui.RGB(0xa3, 0x68, 0x0f)
	s[highlight.Tag] = ui.RGB(0xbf, 0x4d, 0x3a)
	s[highlight.Attribute] = ui.RGB(0xa3, 0x68, 0x0f)
	s[highlight.Variable] = ui.RGB(0x14, 0x14, 0x13)
	s[highlight.Heading] = ui.RGB(0xb8, 0x57, 0x3a)
	s[highlight.Deleted] = ui.RGB(0xbf, 0x4d, 0x3a)
	s[highlight.Inserted] = ui.RGB(0x5e, 0x8a, 0x3a)
	return p
}

// qoderLightPalette is Qoder in a light window, its Forest Light: white,
// grey with a hint of green, and the forest green of its buttons for the
// Accent. Forest has no colors of code, so they are drawn from its
// terminal's.
func qoderLightPalette() *Palette {
	p := &Palette{
		Editor:    ui.RGB(0xff, 0xff, 0xff),
		Chrome:    ui.RGB(0xf2, 0xf4, 0xf2),
		Panel:     ui.RGB(0xf5, 0xf7, 0xf5),
		Border:    ui.RGB(0xe3, 0xe6, 0xe3),
		Hover:     ui.RGBA(0, 0, 0, 0.04),
		Active:    ui.RGBA(75, 111, 90, 0.12),
		Text:      ui.RGB(0x14, 0x14, 0x14),
		Muted:     ui.RGB(0x63, 0x62, 0x61),
		Faint:     ui.RGB(0x83, 0x82, 0x80),
		Accent:    ui.RGB(0x4b, 0x6f, 0x5a),
		AccentDim: ui.RGBA(75, 111, 90, 0.5),
		Line:      ui.RGBA(0, 0, 0, 0.03),
		Selection: ui.RGBA(75, 111, 90, 0.22),
		Gutter:    ui.RGB(0x94, 0x93, 0x91),
		GutterNow: ui.RGB(0x47, 0x46, 0x45),
		Status:    ui.RGB(0xf2, 0xf4, 0xf2),
		StatusFg:  ui.RGB(0x63, 0x62, 0x61),
		// Forest's warning and error are too light for marks on white, so
		// they take its terminal's deeper yellow and red.
		Modified:  ui.RGB(0xb7, 0x7a, 0x0a),
		Danger:    ui.RGB(0xc9, 0x36, 0x3e),
		Match:     ui.RGBA(239, 176, 65, 0.24),
		MatchNow:  ui.RGBA(239, 176, 65, 0.44),
		MatchRing: ui.RGBA(183, 122, 10, 0.9),
		Guide:     ui.RGBA(0, 0, 0, 0.07),
		GuideNow:  ui.RGBA(0, 0, 0, 0.24),
		Bracket:   ui.RGBA(0, 0, 0, 0.28),
		Word:      ui.RGBA(0, 0, 0, 0.065),
		Shadow:    ui.RGBA(0, 0, 0, 0.12),
		Added:     ui.RGB(0x57, 0x9b, 0x6e),
		Changed:   ui.RGB(0x3b, 0x81, 0xe9),
		Removed:   ui.RGB(0xea, 0x74, 0x85),
		// Forest's primary button, as it is under the pointer and pressed.
		Fill:           ui.RGB(0x4b, 0x6f, 0x5a),
		FillHover:      ui.RGB(0x43, 0x66, 0x51),
		FillPressed:    ui.RGB(0x3a, 0x57, 0x47),
		FillText:       ui.RGB(0xfd, 0xfd, 0xfd),
		DangerFill:     ui.RGB(0xc9, 0x36, 0x3e),
		DangerText:     ui.RGB(0xff, 0xff, 0xff),
		Surface:        ui.RGB(0xff, 0xff, 0xff),
		SurfaceHover:   ui.RGB(0xf6, 0xf6, 0xf6),
		SurfacePressed: ui.RGB(0xef, 0xef, 0xef),
		Scrollbar:      ui.RGBA(0, 0, 0, 0.18),
		// Forest's terminal, but for its whites, which would not show on
		// a light terminal.
		Ansi: [16]ui.Color{
			ui.RGB(0x24, 0x26, 0x2b), ui.RGB(0xc9, 0x36, 0x3e), ui.RGB(0x2e, 0x7d, 0x4f), ui.RGB(0x8a, 0x5a, 0x00),
			ui.RGB(0x09, 0x69, 0xa8), ui.RGB(0x8e, 0x4e, 0x8b), ui.RGB(0x0b, 0x7f, 0x78), ui.RGB(0xa7, 0xad, 0xa8),
			ui.RGB(0x72, 0x7a, 0x74), ui.RGB(0xe0, 0x4b, 0x53), ui.RGB(0x3f, 0x9a, 0x64), ui.RGB(0xb7, 0x7a, 0x0a),
			ui.RGB(0x2b, 0x83, 0xc1), ui.RGB(0xaa, 0x69, 0xa7), ui.RGB(0x24, 0x9d, 0x94), ui.RGB(0xd5, 0xdb, 0xd8),
		},
	}
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0x2f, 0x75, 0x50)
	s[highlight.Type] = ui.RGB(0x0b, 0x7f, 0x78)
	s[highlight.Function] = ui.RGB(0x09, 0x69, 0xa8)
	s[highlight.String] = ui.RGB(0x8a, 0x5a, 0x00)
	s[highlight.Number] = ui.RGB(0xb8, 0x5a, 0x1f)
	s[highlight.Comment] = ui.RGB(0x84, 0x8c, 0x86)
	s[highlight.Operator] = ui.RGB(0x55, 0x5b, 0x57)
	s[highlight.Punctuation] = ui.RGB(0x6c, 0x72, 0x6d)
	s[highlight.Constant] = ui.RGB(0xb8, 0x5a, 0x1f)
	s[highlight.Builtin] = ui.RGB(0x8e, 0x4e, 0x8b)
	s[highlight.Tag] = ui.RGB(0xb3, 0x43, 0x4a)
	s[highlight.Attribute] = ui.RGB(0x8e, 0x4e, 0x8b)
	s[highlight.Variable] = p.Text
	s[highlight.Heading] = ui.RGB(0x2f, 0x75, 0x50)
	s[highlight.Deleted] = ui.RGB(0xc9, 0x36, 0x3e)
	s[highlight.Inserted] = ui.RGB(0x2e, 0x7d, 0x4f)
	return p
}

// qoderDarkPalette is Qoder in a Dark window, its Forest Dark: greys
// with a little green, a deeper green for buttons, with Dark labels, and
// a light one for links and marks.
func qoderDarkPalette() *Palette {
	p := &Palette{
		Dark:      true,
		Editor:    ui.RGB(0x19, 0x1b, 0x1a),
		Chrome:    ui.RGB(0x24, 0x26, 0x24),
		Panel:     ui.RGB(0x1c, 0x1f, 0x1d),
		Border:    ui.RGB(0x36, 0x3c, 0x37),
		Hover:     ui.RGBA(220, 240, 225, 0.05),
		Active:    ui.RGBA(77, 156, 97, 0.2),
		Text:      ui.RGB(0xd9, 0xdc, 0xd9),
		Muted:     ui.RGB(0x94, 0x9d, 0x96),
		Faint:     ui.RGB(0x6b, 0x73, 0x6d),
		Accent:    ui.RGB(0x8e, 0xe5, 0xa1),
		AccentDim: ui.RGBA(142, 229, 161, 0.5),
		Line:      ui.RGBA(220, 240, 225, 0.035),
		Selection: ui.RGBA(77, 156, 97, 0.32),
		Gutter:    ui.RGB(0x64, 0x6d, 0x66),
		GutterNow: ui.RGB(0xb3, 0xba, 0xb4),
		Status:    ui.RGB(0x24, 0x26, 0x24),
		StatusFg:  ui.RGB(0x94, 0x9d, 0x96),
		Modified:  ui.RGB(0xfa, 0xad, 0x14),
		Danger:    ui.RGB(0xff, 0x6b, 0x70),
		Match:     ui.RGBA(250, 173, 20, 0.20),
		MatchNow:  ui.RGBA(250, 173, 20, 0.38),
		MatchRing: ui.RGBA(250, 173, 20, 0.85),
		Guide:     ui.RGBA(220, 240, 225, 0.065),
		GuideNow:  ui.RGBA(220, 240, 225, 0.22),
		Bracket:   ui.RGBA(220, 240, 225, 0.30),
		Word:      ui.RGBA(220, 240, 225, 0.075),
		Shadow:    ui.RGBA(0, 0, 0, 0.35),
		Added:     ui.RGB(0x73, 0xcd, 0x94),
		Changed:   ui.RGB(0x5a, 0x9f, 0xe0),
		Removed:   ui.RGB(0xe8, 0x6a, 0x70),
		// Forest Dark's primary button, as it is under the pointer and
		// pressed, with a near-black label, as Qoder's, at 5.9:1; and its
		// error, a button as bright, with the same.
		Fill:           ui.RGB(0x4d, 0x9c, 0x61),
		FillHover:      ui.RGB(0x62, 0xad, 0x78),
		FillPressed:    ui.RGB(0x42, 0x89, 0x55),
		FillText:       ui.RGB(0x08, 0x08, 0x07),
		DangerFill:     ui.RGB(0xff, 0x4d, 0x4f),
		DangerText:     ui.RGB(0x08, 0x08, 0x07),
		Surface:        ui.RGB(0x22, 0x25, 0x23),
		SurfaceHover:   ui.RGB(0x2d, 0x33, 0x2e),
		SurfacePressed: ui.RGB(0x36, 0x3d, 0x37),
		Scrollbar:      ui.RGBA(220, 240, 225, 0.16),
		Inverse:        ui.RGB(0x30, 0x36, 0x32),
		InverseText:    ui.RGB(0xee, 0xee, 0xeb),
		// Forest's terminal, but for its black, which would not show on
		// a Dark one.
		Ansi: [16]ui.Color{
			ui.RGB(0x2b, 0x30, 0x2c), ui.RGB(0xff, 0x6b, 0x70), ui.RGB(0x73, 0xcd, 0x94), ui.RGB(0xff, 0xd6, 0x66),
			ui.RGB(0x75, 0xbe, 0xff), ui.RGB(0xd5, 0x9b, 0xd1), ui.RGB(0x79, 0xe0, 0xd4), ui.RGB(0xf4, 0xf5, 0xf3),
			ui.RGB(0x8b, 0x91, 0x8d), ui.RGB(0xff, 0x8a, 0x8e), ui.RGB(0x9b, 0xe6, 0xb3), ui.RGB(0xff, 0xe5, 0x8f),
			ui.RGB(0xa3, 0xd3, 0xff), ui.RGB(0xe6, 0xb9, 0xe2), ui.RGB(0xa2, 0xed, 0xe5), ui.RGB(0xff, 0xff, 0xff),
		},
	}
	s := &p.Syntax
	s[highlight.Plain] = p.Text
	s[highlight.Keyword] = ui.RGB(0x73, 0xcd, 0x94)
	s[highlight.Type] = ui.RGB(0x82, 0xd2, 0xce)
	s[highlight.Function] = ui.RGB(0x87, 0xc3, 0xff)
	s[highlight.String] = ui.RGB(0xd8, 0xc0, 0x7a)
	s[highlight.Number] = ui.RGB(0xef, 0xb0, 0x80)
	s[highlight.Comment] = ui.RGB(0x75, 0x80, 0x77)
	s[highlight.Operator] = ui.RGB(0xa3, 0xab, 0xa5)
	s[highlight.Punctuation] = ui.RGB(0x8a, 0x94, 0x8c)
	s[highlight.Constant] = ui.RGB(0xef, 0xb0, 0x80)
	s[highlight.Builtin] = ui.RGB(0xaa, 0xa0, 0xfa)
	s[highlight.Tag] = ui.RGB(0xe3, 0x94, 0xdc)
	s[highlight.Attribute] = ui.RGB(0xaa, 0xa0, 0xfa)
	s[highlight.Variable] = ui.RGB(0xe4, 0xe7, 0xe4)
	s[highlight.Heading] = ui.RGB(0x8e, 0xe5, 0xa1)
	s[highlight.Deleted] = ui.RGB(0xff, 0x6b, 0x70)
	s[highlight.Inserted] = ui.RGB(0x73, 0xcd, 0x94)
	return p
}

var (
	black, white = ui.RGB(0x00, 0x00, 0x00), ui.RGB(0xff, 0xff, 0xff)

	lightPal  = lightPalette().derive()
	darkPal   = darkPalette().derive()
	matrixPal = matrixPalette().derive()

	claudeLightPal = claudeLightPalette().derive()
	claudeDarkPal  = claudeDarkPalette().derive()

	qoderLightPal = qoderLightPalette().derive()
	qoderDarkPal  = qoderDarkPalette().derive()
)

// The Themes of the settings beside Mayoi's own, "": The Matrix, which is
// always Dark, and Claude and Qoder, light or Dark as the Appearance is.
const (
	themeMatrix = "matrix"
	themeClaude = "claude"
	themeQoder  = "qoder"
)

// paletteFor returns the Palette of a theme of the settings, in a window
// that is Dark or not.
func For(theme string, Dark bool) *Palette {
	switch {
	case theme == themeMatrix:
		return matrixPal
	case theme == themeClaude && Dark:
		return claudeDarkPal
	case theme == themeClaude:
		return claudeLightPal
	case theme == themeQoder && Dark:
		return qoderDarkPal
	case theme == themeQoder:
		return qoderLightPal
	case Dark:
		return darkPal
	}
	return lightPal
}

// themeSource is the light or Dark appearance of the native window for a
// theme and an appearance of the settings: The Matrix is Dark, and the
// other themes are as the appearance is, the system's for "".
func Source(theme, appearance string) mygo.ThemeSource {
	if theme == themeMatrix {
		return mygo.ThemeDark
	}
	return mygo.ThemeSource(appearance)
}

// derive fills in the colors made from the others.
func (p *Palette) derive() *Palette {
	if p.Dark {
		p.DangerHover, p.DangerPressed = p.DangerFill.Mix(white, 0.1), p.DangerFill.Mix(black, 0.15)
	} else {
		p.DangerHover, p.DangerPressed = p.DangerFill.Mix(black, 0.1), p.DangerFill.Mix(black, 0.22)
	}
	p.Selected = p.Selection.Over(p.Editor)
	p.SelectedDim = p.Selection.Alpha(0.5).Over(p.Editor)
	p.Cursor = p.Accent.Alpha(0.5)
	return p
}
