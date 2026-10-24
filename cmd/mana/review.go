// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Automatic layout's 80-column threshold is adapted from Mayoi diffview.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff; rendering/session logic is MANA.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/review"
	"mana/internal/workspace"
	"path/filepath"
	"runtime"
	"strings"
)

func reviewFont() string {
	switch runtime.GOOS {
	case "windows":
		return "Consolas"
	case "darwin":
		return "Menlo"
	default:
		return "DejaVu Sans Mono"
	}
}

func (s *sessionView) usesReviewModel() bool {
	return s.reviewAuto || s.reviewSplit || s.reviewMode != ""
}
func setReviewLayout(s *sessionView, layout string) {
	s.reviewAuto, s.reviewSplit = layout == "", layout == "split"
	if !s.reviewOnly && s.reviewMode == "" {
		s.reviewMode = workspace.SessionView
	}
}

// Mayoi diffview.go splits uses 80 code columns per side for automatic layout.
// Keep the same threshold, scaled to the selected font rather than the window.
func reviewSplits(s *sessionView, width, size float32) bool {
	if !s.reviewAuto {
		return s.reviewSplit
	}
	return (width-16)/2-48 >= 80*size*.6
}
func (a *application) reviewStyle() (font string, size, height float32, weight int, features []string) {
	font, size, height, weight = reviewFont(), 12, 22, 400
	if a.settings != nil {
		p := a.settings.Prefs
		font, size, weight, features = p.FontFamily, p.FontSize, p.FontWeight, p.FontFeatures
		if font == "" || font == "monospace" {
			font = editor.DefaultFont()
		}
		height = max(float32(18), size*p.LineHeight)
	}
	return
}

func reviewRowKeys(model *review.Model, rows []review.Row) []string {
	keys := make([]string, len(rows))
	seen := map[string]int{}
	for i, r := range rows {
		file := model.Files[r.File]
		base := fmt.Sprintf("%s:%s:%s:%d", file.Layer, file.Path, r.Kind, r.Old)
		if r.Kind == "line" && r.Old < 0 && r.New >= 0 {
			base += "\x00" + file.NewLines[r.New]
		}
		seen[base]++
		keys[i] = fmt.Sprintf("%s:%d", base, seen[base])
	}
	return keys
}
func (a *application) buildReview(s *sessionView) {
	if s.reviewOpen == nil {
		s.reviewOpen = map[string]bool{}
	}
	s.reviewBuild++
	gen := s.reviewBuild
	inputs := append([]review.Input(nil), s.reviewInputs...)
	full := s.reviewFull
	cache, cached := s.reviewCache, s.reviewCacheEnabled
	open := map[string]bool{}
	for k, v := range s.reviewOpen {
		open[k] = v
	}
	s.reviewLoading = true
	go func() {
		var model *review.Model
		var nextCache *review.Cache
		if cached {
			model, nextCache = review.BuildCached(inputs, full, open, cache)
		} else {
			model = review.Build(inputs, full, open)
		}
		keys, inlineKeys := reviewRowKeys(model, model.Split), reviewRowKeys(model, model.Unified)
		a.post(func() {
			if gen != s.reviewBuild {
				return
			}
			if s.reviewModel == nil || s.reviewModel.Key != model.Key {
				s.wordCache = diffWordCache{}
			}
			// Lazy file loads insert rows before the current file. Keep the
			// cursor attached to its row identity instead of its old offset.
			oldKeys, newKeys := s.reviewKeys, keys
			if s.reviewLayoutKnown && !s.reviewRenderedSplit {
				oldKeys, newKeys = s.reviewInlineKeys, inlineKeys
			}
			if s.reviewModel != nil && s.reviewCursor >= 0 && s.reviewCursor < len(oldKeys) {
				key := oldKeys[s.reviewCursor]
				for i, candidate := range newKeys {
					if candidate == key {
						s.reviewCursor = i
						break
					}
				}
			}
			s.reviewModel = model
			s.reviewCache = nextCache
			s.reviewLoading = false
			s.reviewKeys, s.reviewInlineKeys = keys, inlineKeys
			s.reviewList.Key = func(i int) any {
				keys := s.reviewKeys
				if !s.reviewRenderedSplit {
					keys = s.reviewInlineKeys
				}
				if i >= 0 && i < len(keys) {
					return keys[i]
				}
				return i
			}
		})
	}()
}
func (a *application) splitDiffView(c *ui.Context, s *sessionView) {
	if s.reviewModel == nil && !s.reviewLoading {
		a.buildReview(s)
	}
	model := s.reviewModel
	pane := ui.Column(c.Key(s.data.ID + ":split")).Grow(1).MinHeight(90).Gap(4).Background(a.pal.Editor)
	pane.Children(func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			label := "Session start  ←  →  Working tree · saved files"
			if s.reviewMode == workspace.UnstagedView {
				label = "Unstaged · Index  ←  →  Working tree"
			}
			if s.reviewMode == workspace.StagedView {
				label = "Staged · HEAD  ←  →  Index"
			}
			if s.reviewLabel != "" {
				label = s.reviewLabel
			}
			ui.Text(c, a.tr(label)).Grow(1).MinWidth(0).SingleLine().FontSize(11).TextColor(muted).Tooltip(label)
			if s.reviewLoading {
				ui.Text(c, a.tr("Updating…")).FontSize(11).TextColor(amber)
			}
			ui.Button(c, a.tr("Previous change")).OnClick(func() { stepReview(s, -1) })
			ui.Button(c, a.tr("Next change")).OnClick(func() { stepReview(s, 1) })
			wrap := a.reviewWraps(s)
			ui.Checkbox(c, &wrap, a.tr("Wrap diff lines")).OnClick(func() { a.toggleReviewWrap(s) })
		})
		if model == nil {
			ui.Text(c, a.tr("Loading side-by-side diff…")).TextColor(muted)
			return
		}
		if len(model.Files) == 0 {
			a.revealReviewPath(s, nil)
			message := "No changes in this session."
			if s.reviewOnly {
				message = "No changes in this selection."
			}
			ui.Text(c, a.tr(message)).TextColor(muted)
			return
		}
		a.ensureReviewAnchors(s)
		frame := ui.ScrollHorizontal(c).Fill().TrackScroll(&s.reviewHorizontal)
		if frame.Bounds().W <= 0 {
			// A cached diff can return without any IO callback to request
			// another frame. Lay it out once before using its viewport width.
			c.Services().Invalidate()
		}
		font, size, lineHeight, weight, features := a.reviewStyle()
		split := reviewSplits(s, frame.Bounds().W, size)
		wrap := a.reviewWraps(s)
		keepReviewGeometry(s, reviewGeometry{width: frame.Bounds().W, size: size, height: lineHeight, font: font, weight: weight, features: strings.Join(features, ","), split: split, wrap: wrap})
		s.reviewRenderedSplit, s.reviewLayoutKnown = split, true
		rows := model.Split
		width := max(float32(160), frame.Bounds().W)
		if !split {
			rows = model.Unified
		}
		contentWidth := width
		if wrap {
			s.reviewHorizontal.X = 0
		} else {
			// Like Mayoi diffpaint.go, extend the scrollable area to the
			// model's widest displayed line. Measure the active native font,
			// including bold word spans, without shaping every file per frame.
			charW, _ := c.MeasureText(0, ui.Span{Text: "W", Font: font, Size: size, Weight: max(weight, 700), Features: strings.Join(features, ",")})
			textWidth := float32(model.DisplayColumns)*max(charW, size*.6) + 16
			s.reviewTextWidth = textWidth
			room := width - 68
			if split {
				room = (width-16)/2 - 68
			}
			contentWidth += max(float32(0), textWidth-room)
		}
		a.revealReviewPath(s, rows)
		a.revealReviewComment(s, rows)
		headerWidth := max(float32(200), frame.Bounds().W)
		half := (width - 16) / 2
		frame.Children(func() {
			ui.Column(c).Width(contentWidth).FillHeight().Children(func() {
				list := ui.List(c, &s.reviewList, len(rows), func(i int) {
					r := rows[i]
					file := model.Files[r.File]
					if r.Kind == "file" {
						ui.Column(c).Width(headerWidth).Children(func() {
							ui.Row(c).Width(headerWidth).MinHeight(30).Wrap().Background(panel).Padding(4, 8).Gap(8).Children(func() {
								name := file.Path
								if file.Layer != "" {
									name = a.tr(file.Layer) + " · " + name
								}
								ui.Text(c, name).Bold().Grow(1).MinWidth(0).SingleLine()
								a.fileActions(c, s, file)
								if file.NewExists && file.Note == "" {
									f := a.fileSpace()
									entry, scm := scmReviewOpenEntry(f, s, file.Path, file.Layer)
									label := "Open file"
									if scm && entry.Submodule() {
										label = "Open folder"
									}
									ui.Button(c, a.tr(label)).OnClick(func() {
										if f := a.fileSpace(); f != nil && f.editorStagePreview != nil && f.editorStagePreview.view == s {
											p := f.editorStagePreview
											f.clearEditorStagePreview()
											a.openFileRoot(f, p.path, p.doc.Root)
											return
										}
										if a.fileRoot() != s.data.Dir {
											return
										}
										if scm {
											a.openSCMEntryPath(f, entry)
											return
										}
										a.showSearch = false
										f := a.fileSpace()
										a.openFile(f, filepath.Join(f.root, filepath.FromSlash(file.Path)))
									})
								}
							})
							a.reviewOrphanNotes(c, s, file)
						})
						return
					}
					if r.Kind == "gap" {
						ui.Column(c).Width(headerWidth).Children(func() {
							ui.Button(c, fmt.Sprintf(a.tr("Show %d unchanged lines"), r.N)).OnClick(func() { s.reviewOpen[review.FoldKey(file.Input, r.Gap)] = true; a.buildReview(s) })
							a.foldedReviewNotes(c, s, file, r)
						})
						return
					}
					if r.Kind != "line" {
						ui.Text(c, a.localizedReviewLabel(r.Kind, r.Label)).FontSize(11).TextColor(muted).Width(width)
						return
					}
					ui.Column(c).Width(width).Children(func() {
						if r.Changed && (i == 0 || rows[i-1].File != r.File || rows[i-1].Hunk != r.Hunk || !rows[i-1].Changed) {
							a.hunkActions(c, s, file, r.Hunk)
						}
						lineBox := ui.Row(c).Width(width).MinHeight(lineHeight).Gap(16).AlignItems(ui.Stretch)
						if !wrap {
							lineBox.Height(lineHeight)
						}
						lineBox.Children(func() {
							if split {
								a.diffCell(c, s, file, r, i, true, half, !s.reviewOnly && s.reviewMode != workspace.StagedView, wrap, frame)
								a.diffCell(c, s, file, r, i, false, half, !s.reviewOnly && s.reviewMode != workspace.StagedView, wrap, frame)
							} else {
								a.diffCell(c, s, file, r, i, r.New < 0, width, !s.reviewOnly && s.reviewMode != workspace.StagedView, wrap, frame)
							}
						})
						a.inlineReviewNotes(c, s, file, r)
					})
				}).Width(width).FillHeight().Focusable().Translate(s.reviewHorizontal.X, 0)
				a.takeKeys(list, placeDiff)
			})
		})
		if s.reviewList.Focused(c) {
			for _, m := range []ui.Modifiers{0, ui.Shift} {
				if !a.defaultKeyDisabled("review.selectNext", m, ui.KeyDown) && pane.Shortcut(m, ui.KeyDown) {
					moveReviewSelection(s, 1, m == ui.Shift)
				}
				if !a.defaultKeyDisabled("review.selectPrevious", m, ui.KeyUp) && pane.Shortcut(m, ui.KeyUp) {
					moveReviewSelection(s, -1, m == ui.Shift)
				}
			}
			if !a.defaultKeyDisabled("review.comment", 0, ui.KeyC) && pane.Shortcut(0, ui.KeyC) {
				a.addReviewComment()
			}
			if a.defaultShortcut(pane, "review.copyExcerpt", ui.Cmd, ui.KeyC) || a.defaultShortcut(pane, "review.copyExcerpt", ui.Ctrl, ui.KeyC) {
				a.copyReviewExcerpt()
			}
		}
	})
}
func stepReview(s *sessionView, dir int) {
	if s.reviewModel == nil {
		return
	}
	rows := s.reviewModel.Split
	split := s.reviewSplit
	if s.reviewLayoutKnown {
		split = s.reviewRenderedSplit
	}
	if !split {
		rows = s.reviewModel.Unified
	}
	start := s.reviewCursor
	if start < 0 || start >= len(rows) {
		start = 0
	}
	for n := 1; n <= len(rows); n++ {
		i := (start + dir*n + len(rows)*2) % len(rows)
		if rows[i].Changed && (i == 0 || !rows[i-1].Changed || rows[i-1].File != rows[i].File) {
			s.reviewCursor = i
			s.reviewList.ScrollTo(i, ui.Center)
			return
		}
	}
}
func (a *application) diffCell(c *ui.Context, state *sessionView, file review.File, r review.Row, rowIndex int, old bool, width float32, navigate, wrap bool, scroller ui.Element) {
	font, size, height, weight, features := a.reviewStyle()
	line, lines, peer := r.New, file.NewLines, r.Old
	if old {
		line, lines, peer = r.Old, file.OldLines, r.New
	}
	if peer < 0 {
		peer = r.Peer
	}
	background := ui.Transparent
	color := ink
	if r.Changed {
		if old {
			background = a.pal.Removed.Alpha(0.13)
			color = a.pal.Removed
		} else {
			background = a.pal.Added.Alpha(0.13)
			color = accent
		}
	}
	cell := ui.Row(c).Width(width).MinHeight(height).Gap(6).AlignItems(ui.Start).Background(background).Clip()
	if !wrap {
		cell.Height(height)
	}
	cell.Children(func() {
		if line < 0 || line >= len(lines) {
			ui.Text(c, " ").Width(40)
			return
		}
		lo, hi, selected := state.selectedReviewRange()
		on := selected && rowIndex >= lo && rowIndex <= hi
		side := "new"
		if old {
			side = "old"
		}
		cell.Label(fmt.Sprintf(a.tr("Diff %s cell %s:%d"), side, file.Path, line+1))
		selectionLabel := fmt.Sprintf("Select review %s line %s:%d", side, file.Path, line+1)
		if file.Layer != "" {
			selectionLabel += " [" + file.Layer + "]"
		}
		pick := ui.ButtonBase(c.Key("review-select:" + side)).Width(14).Height(height).Label(selectionLabel).Tooltip(a.tr("Select row; Shift-click extends review range"))
		if on {
			pick.Background(a.pal.Active)
		}
		pick.Children(func() {
			mark := "·"
			if on {
				mark = "✓"
			}
			ui.Text(c, mark).FontSize(10).TextColor(accent)
		})
		if pick.Clicked() {
			selectReviewLine(state, rowIndex, pick.ClickModifiers())
			state.reviewList.Focus(c)
		}
		if old || !navigate {
			ui.Text(c, fmt.Sprint(line+1)).Width(42).FontSize(10).TextColor(muted)
		} else {
			root := a.fileRoot()
			num := ui.ButtonBase(c).Width(42).Height(height).Label(fmt.Sprintf(a.tr("Open line %d"), line+1))
			num.Children(func() { ui.Text(c, fmt.Sprint(line+1)).FontSize(10).TextColor(muted) })
			num.OnClick(func() {
				if a.fileRoot() != root {
					return
				}
				f := a.fileSpace()
				a.showSearch = false
				a.openAt(f, filepath.Join(f.root, filepath.FromSlash(file.Path)), func(d *editor.Document) { d.GoTo(line+1, 1) })
			})
		}
		text := lines[line]
		normalized := false
		var spans []ui.Span
		if r.Changed && peer >= 0 {
			other := file.OldLines
			if old {
				other = file.NewLines
			}
			if peer < len(other) {
				oldAt, newAt := peer, line
				if old {
					oldAt, newAt = line, peer
				}
				words := state.wordCache.pair(file, oldAt, newAt)
				normalized = true
				changed := words.newSpans
				if old {
					changed = words.oldSpans
					text = words.oldText
				} else {
					text = words.newText
				}
				at := 0
				for _, span := range changed {
					spans = append(spans, ui.Span{Text: text[at:span.Start], Color: color}, ui.Span{Text: text[span.Start:span.End], Color: a.pal.Text, Weight: 700})
					at = span.End
				}
				spans = append(spans, ui.Span{Text: text[at:], Color: color})
			}
		}
		if len(spans) == 0 {
			if !normalized {
				text = shownDiffLine(text)
			}
			spans = []ui.Span{{Text: text, Color: color}}
		}
		textArea := ui.Column(c).Width(max(float32(1), width-68)).Clip()
		if !wrap {
			textArea.ScrollWith(scroller)
		}
		textArea.Children(func() {
			textView := ui.RichText(c, spans...).Font(font).FontSize(size).FontWeight(weight).FontFeatures(features...).FixedLineHeight(height).Selectable()
			if wrap {
				textView.Width(max(float32(1), width-68))
			} else {
				textView.SingleLine().Width(max(width-68, state.reviewTextWidth))
			}
			textView.ContextMenu(func(m *ui.Menu) {
				if m.Item(a.tr("Add Review Comment")).Chosen() {
					lo, hi, ok := state.selectedReviewRange()
					if !ok || rowIndex < lo || rowIndex > hi || !a.commentSelectedReview(state) {
						a.commentReviewLine(state, file, r, old)
					}
				}
				if m.Item(a.tr("Copy Code Excerpt")).Disabled(!selected).Chosen() {
					a.copyReviewExcerpt()
				}
				m.Separator()
				m.EditItems()
			})
		})
	})
}
