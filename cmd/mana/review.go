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
	open := map[string]bool{}
	for k, v := range s.reviewOpen {
		open[k] = v
	}
	s.reviewLoading = true
	go func() {
		model := review.Build(inputs, full, open)
		a.post(func() {
			if gen != s.reviewBuild {
				return
			}
			if s.reviewModel == nil || s.reviewModel.Key != model.Key {
				s.wordCache = diffWordCache{}
			}
			s.reviewModel = model
			s.reviewLoading = false
			s.reviewKeys = reviewRowKeys(model, model.Split)
			s.reviewInlineKeys = reviewRowKeys(model, model.Unified)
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
			ui.Text(c, label).Grow(1).MinWidth(0).SingleLine().FontSize(11).TextColor(muted).Tooltip(label)
			if s.reviewLoading {
				ui.Text(c, "Updating…").FontSize(11).TextColor(amber)
			}
			ui.Button(c, "Previous change").OnClick(func() { stepReview(s, -1) })
			ui.Button(c, "Next change").OnClick(func() { stepReview(s, 1) })
		})
		if model == nil {
			ui.Text(c, "Loading side-by-side diff…").TextColor(muted)
			return
		}
		if len(model.Files) == 0 {
			a.revealReviewPath(s, nil)
			message := "No changes in this session."
			if s.reviewOnly {
				message = "No changes in this selection."
			}
			ui.Text(c, message).TextColor(muted)
			return
		}
		a.ensureReviewAnchors(s)
		frame := ui.ScrollHorizontal(c).Fill()
		_, size, lineHeight, _, _ := a.reviewStyle()
		split := reviewSplits(s, frame.Bounds().W, size)
		s.reviewRenderedSplit, s.reviewLayoutKnown = split, true
		rows := model.Split
		width := max(float32(820), frame.Bounds().W)
		if !split {
			rows = model.Unified
			width = max(float32(320), frame.Bounds().W)
		}
		a.revealReviewPath(s, rows)
		a.revealReviewComment(s, rows)
		headerWidth := max(float32(200), frame.Bounds().W)
		half := (width - 16) / 2
		frame.Children(func() {
			list := ui.List(c, &s.reviewList, len(rows), func(i int) {
				r := rows[i]
				file := model.Files[r.File]
				if r.Kind == "file" {
					ui.Column(c).Width(headerWidth).Children(func() {
						ui.Row(c).Width(headerWidth).MinHeight(30).Wrap().Background(panel).Padding(4, 8).Gap(8).Children(func() {
							name := file.Path
							if file.Layer != "" {
								name = file.Layer + " · " + name
							}
							ui.Text(c, name).Bold().Grow(1).MinWidth(0).SingleLine()
							a.fileActions(c, s, file)
							if file.NewExists && file.Note == "" {
								ui.Button(c, "Open file").OnClick(func() {
									if a.fileRoot() != s.data.Dir {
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
						ui.Button(c, fmt.Sprintf("Show %d unchanged lines", r.N)).OnClick(func() { s.reviewOpen[review.FoldKey(file.Input, r.Gap)] = true; a.buildReview(s) })
						a.foldedReviewNotes(c, s, file, r)
					})
					return
				}
				if r.Kind != "line" {
					ui.Text(c, r.Label).FontSize(11).TextColor(muted).Width(width)
					return
				}
				ui.Column(c).Width(width).Children(func() {
					if r.Changed && (i == 0 || rows[i-1].File != r.File || rows[i-1].Hunk != r.Hunk || !rows[i-1].Changed) {
						a.hunkActions(c, s, file, r.Hunk)
					}
					ui.Row(c).Width(width).Height(lineHeight).Gap(16).Children(func() {
						if split {
							a.diffCell(c, s, file, r, i, true, half, !s.reviewOnly && s.reviewMode != workspace.StagedView)
							a.diffCell(c, s, file, r, i, false, half, !s.reviewOnly && s.reviewMode != workspace.StagedView)
						} else {
							a.diffCell(c, s, file, r, i, r.New < 0, width, !s.reviewOnly && s.reviewMode != workspace.StagedView)
						}
					})
					a.inlineReviewNotes(c, s, file, r)
				})
			}).Width(width).FillHeight().Focusable()
			a.takeKeys(list, placeDiff)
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
func (a *application) diffCell(c *ui.Context, state *sessionView, file review.File, r review.Row, rowIndex int, old bool, width float32, navigate bool) {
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
	ui.Row(c).Width(width).Height(height).Gap(6).Background(background).Clip().Children(func() {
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
		pick := ui.ButtonBase(c.Key("review-select:" + side)).Width(14).Height(height).Label(fmt.Sprintf("Select review %s line %s:%d", side, file.Path, line+1)).Tooltip("Select row; Shift-click extends review range")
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
			num := ui.ButtonBase(c).Width(42).Height(height).Label(fmt.Sprintf("Open line %d", line+1))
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
		ui.RichText(c, spans...).Font(font).FontSize(size).FontWeight(weight).FontFeatures(features...).FixedLineHeight(height).SingleLine().Selectable().ContextMenu(func(m *ui.Menu) {
			if m.Item("Add Review Comment").Chosen() {
				lo, hi, ok := state.selectedReviewRange()
				if !ok || rowIndex < lo || rowIndex > hi || !a.commentSelectedReview(state) {
					a.commentReviewLine(state, file, r, old)
				}
			}
			if m.Item("Copy Code Excerpt").Disabled(!selected).Chosen() {
				a.copyReviewExcerpt()
			}
			m.Separator()
			m.EditItems()
		})
	})
}
