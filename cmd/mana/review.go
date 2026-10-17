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
			s.reviewKeys = make([]string, len(model.Split))
			seen := map[string]int{}
			for i, r := range model.Split {
				base := fmt.Sprintf("%s:%s:%d", model.Files[r.File].Path, r.Kind, r.Old)
				if r.Kind == "line" && r.Old < 0 && r.New >= 0 {
					base += "\x00" + model.Files[r.File].NewLines[r.New]
				}
				seen[base]++
				s.reviewKeys[i] = fmt.Sprintf("%s:%d", base, seen[base])
			}
			s.reviewList.Key = func(i int) any {
				if i < len(s.reviewKeys) {
					return s.reviewKeys[i]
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
	ui.Column(c.Key(s.data.ID + ":split")).Grow(1).MinHeight(90).Gap(4).Background(a.pal.Editor).Children(func() {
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
			message := "No changes in this session."
			if s.reviewOnly {
				message = "No changes in this selection."
			}
			ui.Text(c, message).TextColor(muted)
			return
		}
		rows := model.Split
		if !s.reviewSplit {
			rows = model.Unified
		}
		frame := ui.ScrollHorizontal(c).Fill()
		width := max(float32(820), frame.Bounds().W)
		headerWidth := max(float32(200), frame.Bounds().W)
		half := (width - 16) / 2
		frame.Children(func() {
			ui.List(c, &s.reviewList, len(rows), func(i int) {
				r := rows[i]
				file := model.Files[r.File]
				if r.Kind == "file" {
					ui.Row(c).Width(headerWidth).Height(30).Background(panel).Padding(4, 8).Gap(8).Children(func() {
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
					return
				}
				if r.Kind == "gap" {
					ui.Button(c, fmt.Sprintf("Show %d unchanged lines", r.N)).OnClick(func() { s.reviewOpen[review.FoldKey(file.Input, r.Gap)] = true; a.buildReview(s) })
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
					ui.Row(c).Width(width).Height(22).Gap(16).Children(func() {
						if s.reviewSplit {
							a.diffCell(c, s, file, r, true, half, !s.reviewOnly && s.reviewMode != workspace.StagedView)
							a.diffCell(c, s, file, r, false, half, !s.reviewOnly && s.reviewMode != workspace.StagedView)
						} else {
							a.diffCell(c, s, file, r, r.New < 0, width, !s.reviewOnly && s.reviewMode != workspace.StagedView)
						}
					})
				})
			}).Width(width).FillHeight()
		})
	})
}
func stepReview(s *sessionView, dir int) {
	if s.reviewModel == nil {
		return
	}
	rows := s.reviewModel.Split
	if !s.reviewSplit {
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
func (a *application) diffCell(c *ui.Context, state *sessionView, file review.File, r review.Row, old bool, width float32, navigate bool) {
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
	ui.Row(c).Width(width).Height(22).Gap(6).Background(background).Clip().Children(func() {
		if line < 0 || line >= len(lines) {
			ui.Text(c, " ").Width(40)
			return
		}
		if old || !navigate {
			ui.Text(c, fmt.Sprint(line+1)).Width(42).FontSize(10).TextColor(muted)
		} else {
			root := a.fileRoot()
			num := ui.ButtonBase(c).Width(42).Height(22).Label(fmt.Sprintf("Open line %d", line+1))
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
		ui.RichText(c, spans...).Font(reviewFont()).FontSize(12).SingleLine().Selectable()
	})
}
