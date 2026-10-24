// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/markdown.go.
// MANA adaptation: standalone native parser and renderer, guarded local resources.
package markdown

import (
 "mana/internal/localization"
	"github.com/egoist/mygo/ui"
	east "github.com/yuin/goldmark/extension/ast"
	"mana/internal/mayoi/vfs"
	"net/url"
	"strings"
)

// markdownSpan resolves every inline style before either a span or link is built.
func (a *renderer) markdownSpan(r markdownInline, color ui.Color, blockCode bool) ui.Span {
	p, settings := a.pal, a.settings
	span := ui.Span{Text: r.text, Color: color, Italic: r.italic, Strikethrough: r.strike}
	if p.mono || r.code || blockCode {
		span.Font, span.Weight, span.Features = settings.FontFamily, settings.FontWeight, strings.Join(settings.FontFeatures, ",")
	}
	if r.bold {
		span.Weight = 700
	}
	if r.raw || r.image != "" && r.bitmap == nil {
		span.Color = p.muted
	}
	if r.code {
		if blockCode {
			if col := p.syntax[r.kind]; col.A > 0 {
				span.Color = col
			}
		} else {
			span.Background = p.surfaceHover
			span.Text = "\u2009" + span.Text + "\u2009"
		}
	}
	if r.link != "" && r.image == "" {
		span.Color = p.accent
	}
	if r.strike {
		span.DecorationColor = span.Color
	}
	return span
}

func (a *renderer) markdownSize(b markdownBlock) float32 {
	size := a.settings.FontSize
	if b.kind == markdownHeading {
		size *= []float32{1.6, 1.35, 1.15, 1, 1, 1}[b.level-1]
	}
	return size
}

func (a *renderer) markdownSpacing(b markdownBlock) (top, bottom float32) {
	gap := a.settings.FontSize * a.settings.LineHeight * 0.75
	bottom = gap
	if b.tight || b.kind == markdownTable || b.kind == markdownTableHeader {
		bottom = 0
	}
	if b.kind == markdownHeading {
		top, bottom = gap, gap*0.5
	}
	return
}

func (a *renderer) markdownText(c *ui.Context, runs []markdownInline, size float32, muted bool, root, path string, blockCode bool) {
	p := a.pal
	color := p.text
	if muted {
		color = p.muted
	}
	text := ui.RichText(c).FontSize(size).LineHeight(a.settings.LineHeight).TextColor(color).DecorationColor(color).WidthPercent(100)
	if blockCode || p.mono {
		text.Font(a.settings.FontFamily).FontWeight(a.settings.FontWeight).FontFeatures(a.settings.FontFeatures...)
	}
	text.Children(func() {
		for _, r := range runs {
			span := a.markdownSpan(r, color, blockCode)
			if r.link != "" {
				if e := a.markdownLink(c, r.link, root, path, false); e.Valid() {
					e.Children(func() { ui.RichText(c, span) })
					continue
				}
			}
			ui.RichText(c, span)
		}
	})
}

func (a *renderer) markdownLink(c *ui.Context, dest, root, path string, image bool) ui.Element {
 manaLocale := c.Locale()

	u, err := url.Parse(dest)
	remote := err == nil && (u.Scheme == "http" || u.Scheme == "https")
	local := ""
	if vfs.IsRemote(root) {
		candidate := markdownPath(root, path, dest)
		if vfs.RemoteWithin(root, candidate) {
			local = candidate
		}
	} else {
		local = safeDestination(root, path, dest)
	}
	if !remote && local == "" {
		return ui.Element{}
	}
	e := ui.Element{}
	if image {
		e = ui.Box(c).Cursor(ui.CursorPointer).Focusable()
	} else {
		e = ui.Link(c, "", "")
	}
	e = e.Label(localization.Label(manaLocale, "Open link ") + dest)
	if remote {
		return e.OnClick(func() { c.OpenURL(dest) })
	}
	return e.OnClick(func() { a.open(local) })
}

func (a *renderer) markdownImage(c *ui.Context, r markdownInline, width float32, root, path string) {
	draw := func() {
		w := min(r.w, max(1, width))
		ui.Image(c, r.bitmap).Width(w).Height(w * r.h / r.w).Fit(ui.Contain)
	}

	if e := a.markdownLink(c, r.link, root, path, true); e.Valid() {
		e.Children(draw)
	} else {
		draw()
	}
}

func (a *renderer) markdownView(c *ui.Context, m *Preview, name string) {
 manaLocale := c.Locale()


	p := a.pal
	size := a.settings.FontSize
	// Measure the actual body font, including the Matrix UI font.
	font := ui.Font{Family: c.Theme().Font, Size: size}
	if p.mono {
		font.Weight, font.Features = a.settings.FontWeight, strings.Join(a.settings.FontFeatures, ",")
	}
	if m.measured != font || m.measure == 0 {
		m.measured = font
		m.measure, _ = ui.ShapeText(strings.Repeat("0", 80), font, 0).Size()
	}
	width := m.measure
	ui.List(c.Key("markdown"), &m.list, len(m.blocks)).TrackScroll(&m.scroll).Fill().Background(p.editor).Label(localization.Label(manaLocale, "Preview ")+name).Padding(8, 16).Rows(func(row ui.ListRow) {
		c := row.Context
		b := m.blocks[row.Index]
		top, bottom := a.markdownSpacing(b)
		if (b.tight && (row.Index+1 == len(m.blocks) || !m.blocks[row.Index+1].tight)) || (b.kind == markdownTable && (row.Index+1 == len(m.blocks) || m.blocks[row.Index+1].kind != markdownTable)) {
			bottom = size * a.settings.LineHeight * 0.75
		}
		outside := float32(0)
		if b.quote > 0 && (row.Index+1 == len(m.blocks) || m.blocks[row.Index+1].quote < b.quote) {
			outside, bottom = max(bottom, size*a.settings.LineHeight*0.75), 0
		}
		ui.Row(c).WidthPercent(100).Justify(ui.Center).Margin(0, 0, outside, 0).Children(func() {
			ui.Row(c).WidthPercent(100).MaxWidth(width).AlignItems(ui.Start).Padding(0, 0, 0, b.offset*size).Gap(size * 0.5).Children(func() {
				for range b.quote {
					ui.Box(c).Width(3).AlignSelf(ui.Stretch).Background(p.guideNow)
				}
				if b.marker != "" {
					if b.marker == "•" {
						// A dot in the middle of the marker's room, a ring for a
						// list inside another, as GitHub draws them.
						d := size * 0.32
						ui.Box(c).Width(size * b.markerWidth).Height(size * a.settings.LineHeight).AlignItems(ui.Center).Children(func() {
							dot := ui.Box(c).Width(d).Height(d).Radius(d/2).Margin((size*a.settings.LineHeight-d)/2, 0)
							if b.indent > 1 {
								dot.Border(1.25, p.muted)
							} else {
								dot.Background(p.muted)
							}
						})
					} else if b.marker == "☐" || b.marker == "☑" {
						// A task's box, in the middle of the marker's room as a
						// dot is, filled with the accent once done.
						d := size * 0.9
						ui.Box(c).Width(size * b.markerWidth).Height(size * a.settings.LineHeight).AlignItems(ui.Center).Children(func() {
							box := ui.Box(c).Width(d).Height(d).Radius(3).Margin((size*a.settings.LineHeight-d)/2, 0).
								Justify(ui.Center).AlignItems(ui.Center)
							if b.marker == "☑" {
								box.Background(p.fill).Children(func() {
									ui.Text(c, "✓").FontSize(d * 0.8).TextColor(p.fillText)
								})
							} else {
								box.Border(1.25, p.muted)
							}
						})
					} else {
						ui.Text(c, b.marker).Width(size * b.markerWidth).TextColor(p.text).FontSize(size).LineHeight(a.settings.LineHeight)
					}
				}

				ui.Column(c).Grow(1).MinWidth(0).Padding(top, 0, bottom, 0).Children(func() {
					switch b.kind {
					case markdownRule:
						ui.Box(c).Height(1).WidthPercent(100).Background(p.border).Margin(size*a.settings.LineHeight*0.375, 0)
					case markdownImageBlock:
						imageWidth := max(1, min(width, m.scroll.Bounds(c).W-32)-(b.offset+b.markerWidth)*size-float32(b.quote)*size)
						a.markdownImage(c, b.runs[0], imageWidth, m.root, m.path)
					case markdownCodeBlock, markdownHTML:
						ui.Column(c).WidthPercent(100).Padding(size*0.5, size*0.75).Background(p.chrome).Radius(6).Children(func() {
							a.markdownText(c, b.runs, size, b.kind == markdownHTML, m.root, m.path, true)
						})
					case markdownTable, markdownTableHeader:
						ui.Row(c).WidthPercent(100).Children(func() {
							for i, cell := range b.cells {
								cellBox := ui.Column(c).WidthPercent(100/float32(len(b.cells))).Padding(size*0.35, size*0.5).Border(1, p.border).BorderWidth(0, 1, 1, 0)
								if i == 0 {
									cellBox.BorderWidth(0, 1, 1, 1)
								}
								if b.kind == markdownTableHeader {
									if i == 0 {
										cellBox.BorderWidth(1)
									} else {
										cellBox.BorderWidth(1, 1, 1, 0)
									}
								}
								if b.kind == markdownTableHeader {
									cellBox.Background(p.chrome)
								}
								cellBox.Children(func() {
									align := ui.Start
									if i < len(b.aligns) {
										switch b.aligns[i] {
										case east.AlignCenter:
											align = ui.Center
										case east.AlignRight:
											align = ui.End
										}
									}
									ui.Column(c).TextAlign(align).WidthPercent(100).Children(func() {
										for len(cell) > 0 {
											n := 0
											for n < len(cell) && cell[n].bitmap == nil {
												n++
											}
											if n > 0 {
												a.markdownText(c, cell[:n], size, false, m.root, m.path, false)
											}
											if n < len(cell) {
												a.markdownImage(c, cell[n], width/float32(len(b.cells))-size, m.root, m.path)
												n++
											}
											cell = cell[n:]
										}
									})
								})
							}
						})
					default:
						a.markdownText(c, b.runs, a.markdownSize(b), b.kind == markdownHeading && b.level == 6, m.root, m.path, false)
					}
				})
			})
		})
	})
}
