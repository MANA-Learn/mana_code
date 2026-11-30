//go:build linux && (amd64 || arm64)

package text

import "testing"

// Desktop defaults can inherit LCD antialiasing through fontconfig. A plain
// glyph's discovery pass must remain a mask, so it takes the caller's color.
func TestManaPangoPlainGlyphRemainsMaskWithDesktopDefaults(t *testing.T) {
	for _, aa := range []string{"", "none", "gray", "subpixel"} {
		t.Run(aa, func(t *testing.T) {
			s := newSystem()
			s.SetFontRendering(aa, "medium", "rgb")
			e, ok := s.engine().(*pangoEngine)
			if !ok {
				t.Fatal("native Pango unavailable")
			}
			lines := e.shape([]rune("Mana"), Style{Family: "sans-serif", Size: 14}, nil, 0, false, false)
			checked := 0
			for _, line := range lines {
				for _, run := range line.runs {
					for _, g := range run.glyphs {
						b := e.glyph(run.font, g.ID, 1, 0, 0, false)
						if len(b.pix) == 0 {
							t.Fatal("plain glyph missing")
						}
						if b.color || b.subpixel || len(b.pix) != b.w*b.h {
							t.Fatalf("plain glyph bypasses foreground color: colored=%v subpixel=%v bytes=%d size=%dx%d", b.color, b.subpixel, len(b.pix), b.w, b.h)
						}
						checked++
					}
				}
			}
			if checked != 4 {
				t.Fatalf("shaped %d glyphs", checked)
			}
		})
	}
}

func TestManaPangoColorEmojiRemainsColored(t *testing.T) {
	s := newSystem()
	found := false
	for _, f := range s.FontFamilies() {
		if f.Name == "Noto Color Emoji" {
			found = true
			break
		}
	}
	if !found {
		t.Skip("Noto Color Emoji not installed")
	}
	for _, aa := range []string{"", "gray", "subpixel"} {
		s := newSystem()
		s.SetFontRendering(aa, "medium", "rgb")
		e := s.engine().(*pangoEngine)
		lines := e.shape([]rune("😀"), Style{Family: "Noto Color Emoji", Size: 20}, nil, 0, false, false)
		checked := 0
		for _, line := range lines {
			for _, run := range line.runs {
				for _, g := range run.glyphs {
					b := e.glyph(run.font, g.ID, 1, 0, 0, false)
					if !b.color || b.subpixel || len(b.pix) != 4*b.w*b.h {
						t.Fatalf("emoji lost color: %+v", b)
					}
					checked++
				}
			}
		}
		if checked != 1 {
			t.Fatalf("shaped %d emoji glyphs", checked)
		}
	}
}

func TestManaPangoExplicitSubpixelRemainsAvailable(t *testing.T) {
	s := newSystem()
	s.SetFontRendering("subpixel", "medium", "rgb")
	e := s.engine().(*pangoEngine)
	lines := e.shape([]rune("M"), Style{Family: "sans-serif", Size: 14}, nil, 0, false, false)
	checked := 0
	for _, line := range lines {
		for _, run := range line.runs {
			for _, g := range run.glyphs {
				b := e.glyph(run.font, g.ID, 1, 0, 0, true)
				if b.color || !b.subpixel || len(b.pix) != 4*b.w*b.h {
					t.Fatal("explicit LCD glyph no longer has independent channel coverage")
				}
				checked++
			}
		}
	}
	if checked != 1 {
		t.Fatalf("shaped %d glyphs", checked)
	}
}
