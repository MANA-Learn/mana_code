// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff view.go
// statusVisibility/statusFit/statusBar and git.go branchLabel/branchMenu.
package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/sourcecontrol"
)

type statusVisibility struct{ encoding, folder, lines, eol, indent, language, branchLabel, platform, bytes, terminal bool }

type statusSupplement struct {
	dimensions, bytes, zoom, cwd, cells string
	image                               *imageTab
}

// Read only already-loaded view and VT state. Rendering never starts image IO,
// a process, or a filesystem lookup. Mirrors viewerStatus and statusBar.
func (a *application) statusSupplement() statusSupplement {
	if v := a.activeImage(); v != nil && v.image != nil {
		w, h := v.view.Dimensions()
		return statusSupplement{dimensions: fmt.Sprintf("%d × %d", w, h), bytes: statusSizeText(int64(v.image.Bytes)), zoom: v.view.Percent(), image: v}
	}
	var s *sessionView
	if !a.settingsOpen && (a.keys == nil || !a.keys.open) && !a.scmReviewVisible() {
		if a.tabTerminal {
			s = a.currentTerminal()
		} else if a.showFiles {
			if f := a.fileSpace(); f != nil {
				if col := f.currentColumn(); col != nil && col.terminalActive {
					s = col.terminal
				}
			}
		}
	}
	if s != nil && s.term != nil {
		extra := statusSupplement{cwd: s.term.Dir()}
		if cols, rows := s.term.Size(); cols > 0 {
			extra.cells = fmt.Sprintf("%d × %d", cols, rows)
		}
		return extra
	}
	return statusSupplement{}
}

// Copied from the pinned viewer.go sizeText.
func statusSizeText(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d B", n)
	case n < 1000*1000:
		return fmt.Sprintf("%.1f KB", float64(n)/1000)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/1000/1000)
	}
}

func (a *application) statusBranch(f *fileWorkspace) (string, string) {
	if f == nil || f.gitMetadata == nil || f.gitMetadata.status == nil {
		return "", ""
	}
	s := f.gitMetadata.status
	branch := s.Branch
	if branch == "" {
		branch = git.ShortHash(s.Head)
	}
	if branch == "" {
		return "", ""
	}
	label := branch
	if s.Upstream != "" {
		if s.Behind > 0 {
			label += fmt.Sprintf(" ↓%d", s.Behind)
		}
		if s.Ahead > 0 {
			label += fmt.Sprintf(" ↑%d", s.Ahead)
		}
	}
	return branch, label
}

// In the upstream removal order, omit optional pieces only when necessary.
// Reserve the caret at its widest line number to avoid flicker while moving.
func statusFit(c *ui.Context, width, reserved float32, info *editor.DocumentStatus, vim, folder, branch, platform string, extra statusSupplement) statusVisibility {
	measure := func(s string) float32 { w, _ := c.MeasureText(0, ui.Span{Text: s, Size: 11}); return w + 14 }
	var v statusVisibility
	used := reserved + 12
	type part struct {
		on *bool
		w  float32
	}
	var parts []part
	add := func(on *bool, s string) {
		if s != "" {
			parts = append(parts, part{on, measure(s)})
		}
	}
	if info != nil {
		pos := fmt.Sprintf("Ln %d, Col 999", info.Lines)
		if info.Selected > 0 {
			pos += fmt.Sprintf(" (%d selected)", info.Selected)
		}
		used += max(measure(pos), measure(info.Position))
		if vim != "" {
			used += measure(vim)
		}
		add(&v.encoding, "UTF-8")
	}
	add(&v.folder, folder)
	add(&v.bytes, extra.bytes)
	add(&v.terminal, extra.cwd)
	for _, s := range []string{extra.dimensions, extra.zoom, extra.cells} {
		if s != "" {
			used += measure(s)
		}
	}
	if info != nil {
		add(&v.lines, statusLineCount(info.Lines))
		add(&v.eol, info.LineEndings)
		add(&v.indent, info.Indentation)
		add(&v.language, info.Language)
	}
	if branch != "" {
		used += measure("⑂")
		add(&v.branchLabel, branch)
	}
	add(&v.platform, platform)
	for _, p := range parts {
		*p.on = true
		used += p.w
	}
	for _, p := range parts {
		if used <= width {
			break
		}
		*p.on = false
		used -= p.w
	}
	return v
}

func statusLineCount(n int) string {
	if n == 1 {
		return "1 line"
	}
	return fmt.Sprintf("%d lines", n)
}

func (a *application) statusDocumentCurrent(f *fileWorkspace, d *editor.Document) bool {
	current, active := a.activeDocument()
	return f != nil && !f.closed && current == f && active == d && d != nil && !d.ViewClosed() && a.showFiles && !a.settingsOpen && (a.keys == nil || !a.keys.open) && !a.tabTerminal && !a.scmReviewVisible()
}

func (a *application) statusDocumentAction(f *fileWorkspace, d *editor.Document, fn func()) {
	a.post(func() {
		if !a.statusDocumentCurrent(f, d) || !d.FormatEditable() || a.busy {
			return
		}
		fn()
	})
}

func (a *application) workspaceStatusBar(c *ui.Context) {
	width, _ := c.Size()
	f := a.fileSpace()
	_, d := a.activeDocument()
	if !a.showFiles || a.settingsOpen || a.keys != nil && a.keys.open || a.tabTerminal || a.scmReviewVisible() {
		d = nil
	}
	var info *editor.DocumentStatus
	vim := ""
	if d != nil {
		details := d.StatusDetails()
		info = &details
		vim = d.VimLabel()
	}
	folder := ""
	if f != nil && !f.loose {
		folder = filepath.Base(f.root)
	}
	branch, branchLabel := a.statusBranch(f)
	platform := a.tr("LOCAL") + " · " + runtime.GOOS
	if f != nil && remote.Is(f.root) {
		platform = "SSH · " + remote.HostOf(f.root)
	}
	reserved := float32(0)
	if a.status != "" {
		reserved = min(120, width/4)
	}
	extra := a.statusSupplement()
	// Activity controls have their own wrapping row only while active. A long
	// transfer name or waiting macro cannot displace the caret/zoom/cell count.
	if a.keys != nil && (a.keys.chain != nil || len(a.keys.chord) > 0) || len(a.terminalTransfers) > 0 {
		ui.Row(c.Key("status-activity")).Label(a.tr("Status activity")).Wrap().MinHeight(24).Padding(0, 6).Gap(4).AlignItems(ui.Center).Children(func() {
			a.commandMacroView(c)
			if a.keys != nil && len(a.keys.chord) > 0 {
				ui.Text(c, a.tr("Waiting for next shortcut key…")).FontSize(11).SingleLine().MinWidth(0).MaxWidthPercent(100).Tooltip(a.tr("Waiting for next shortcut key…"))
			}
			a.terminalTransferView(c)
		})
	}
	bar := ui.Row(c.Key("workspace-status")).Label(a.tr("Status bar")).MinHeight(24).Padding(0, 6).Gap(2).Background(panel).AlignItems(ui.Center)
	if actual := bar.Bounds().W; actual > 0 {
		width = actual
	}
	if a.status != "" {
		reserved = min(120, width/4)
	}
	fitInfo := info
	if info != nil {
		copy := *info
		copy.Indentation = a.indentTranslation.resolve(a.menuLocale(), info.Indentation)
		fitInfo = &copy
	}
	visible := statusFit(c, width, reserved, fitInfo, vim, folder, branchLabel, platform, extra)
	bar.Children(func() {
		item := func(key, label, tip string, fn func()) {
			tip = a.tr(tip)
			if fn == nil {
				t := ui.Text(c.Key("status:"+key), label).FontSize(11).TextColor(muted).SingleLine().Padding(0, 6).Shrink(0)
				if tip != "" {
					t.Label(tip).Tooltip(tip)
				}
				return
			}
			ui.Button(c.Key("status:"+key), label).Label(tip).Tooltip(tip).Height(18).FontSize(11).Padding(0, 6).Shrink(0).OnClick(fn)
		}
		menu := func(key, label, tip string, disabled bool, build func(*ui.Menu)) {
			tip = a.tr(tip)
			b := ui.ButtonBase(c.Key("status:"+key)).Label(tip).Tooltip(tip).Height(18).Padding(0, 6).Shrink(0).Disabled(disabled)
			b.Children(func() { ui.Text(c, label).FontSize(11).TextColor(muted).SingleLine() })
			b.Menu(build)
		}
		if branch != "" {
			metadata := f.gitMetadata
			status := metadata.status
			label := "⑂"
			if visible.branchLabel {
				label += " " + branchLabel
			}
			menu("branch", label, fmt.Sprintf(a.tr("Branch %s"), branch), false, func(m *ui.Menu) {
				// An explicitly opened file can belong to a nested/foreign repo.
				// Never label that branch and then mutate the project repository.
				if metadata.repo == nil || !sourcecontrol.WithinScope(metadata.repo.Root, f.root) {
					if m.Item(a.tr("Open Repository Folder…")).Disabled(metadata.repo == nil).Chosen() {
						a.post(func() {
							if !f.closed && a.fileSpace() == f && f.gitMetadata == metadata && metadata.status == status {
								a.switchFolder(metadata.repo.Root, false)
							}
						})
					}
					return
				}
				for _, entry := range []struct{ id, label string }{{"git.switchBranch", "Switch Branch…"}, {"git.createBranch", "Create Branch…"}, {"git.fetch", "Fetch"}, {"git.pull", "Pull"}, {"git.push", "Push"}} {
					if m.Item(a.tr(entry.label)).Disabled(a.busy).Chosen() {
						id := entry.id
						a.post(func() {
							if f != nil && !f.closed && a.fileSpace() == f && f.gitMetadata == metadata && metadata.status == status {
								a.runCommand(id)
							}
						})
					}
				}
			})
		}
		if visible.folder {
			if remote.Is(f.root) {
				item("folder", folder, "", nil)
			} else {
				item("folder", folder, "Reveal project folder", func() {
					if f.closed || a.fileSpace() != f {
						return
					}
					if a.revealFile != nil {
						a.revealFile(f.root)
					} else {
						mygo.Shell.ShowItemInFolder(f.root)
					}
				})
			}
		}
		ui.Text(c, a.localizedStatus()).Label(a.tr("Application status")).Tooltip(a.localizedStatus()).FontSize(11).SingleLine().Grow(1).MinWidth(0)
		if extra.image != nil {
			item("dimensions", extra.dimensions, "Image dimensions", nil)
			if visible.bytes {
				item("bytes", extra.bytes, "Image file size", nil)
			}
			v := extra.image
			item("zoom", extra.zoom, "Fit image to view", func() {
				a.post(func() {
					if a.activeImage() == v {
						v.view.Zoom(0)
						v.view.Focus()
					}
				})
			})
		}
		if visible.terminal && extra.cwd != "" {
			ui.Text(c.Key("status:cwd"), extra.cwd).Label(a.tr("Terminal current directory")).Tooltip(extra.cwd).FontSize(11).TextColor(muted).SingleLine().Padding(0, 6).Shrink(0)
		}
		if extra.cells != "" {
			ui.Text(c.Key("status:cells"), extra.cells).Label(a.tr("Terminal cell dimensions")).FontSize(11).TextColor(muted).SingleLine().Padding(0, 6).Shrink(0)
		}
		if info != nil {
			if d.Missing {
				item("missing", "Deleted on disk", "", nil)
			}
			if vim != "" {
				item("vim", vim, "", nil)
			}
			item("pos", info.Position, "Go to Line", func() {
				a.post(func() {
					if a.statusDocumentCurrent(f, d) {
						a.runCommand("go.line")
					}
				})
			})
			if visible.lines {
				item("lines", statusLineCount(info.Lines), "", nil)
			}
			if visible.indent {
				menu("indent", fitInfo.Indentation, "Indentation", a.busy || !d.FormatEditable(), func(m *ui.Menu) {
					if m.Item(a.tr("Indent Using Tabs")).Checked(info.Indentation == "Tabs").Chosen() {
						a.statusDocumentAction(f, d, func() { d.SetIndentation(true, 4, false) })
					}
					for _, n := range []int{2, 4, 8} {
						label := fmt.Sprintf(a.tr("Indent Using %d Spaces"), n)
						if m.Item(label).Checked(info.Indentation == fmt.Sprintf("Spaces: %d", n)).Chosen() {
							a.statusDocumentAction(f, d, func() { d.SetIndentation(false, n, false) })
						}
					}
					m.Separator()
					if m.Item(a.tr("Convert Indentation to Tabs")).Chosen() {
						a.statusDocumentAction(f, d, func() { d.SetIndentation(true, 4, true) })
					}
					if m.Item(a.tr("Convert Indentation to Spaces")).Chosen() {
						size := 4
						for _, n := range []int{2, 4, 8} {
							if info.Indentation == fmt.Sprintf("Spaces: %d", n) {
								size = n
							}
						}
						a.statusDocumentAction(f, d, func() { d.SetIndentation(false, size, true) })
					}
				})
			}
			if visible.encoding {
				item("enc", "UTF-8", "", nil)
			}
			if visible.eol {
				menu("eol", info.LineEndings, "Line Endings", a.busy || !d.FormatEditable(), func(m *ui.Menu) {
					for _, crlf := range []bool{false, true} {
						label := "LF"
						if crlf {
							label = "CRLF"
						}
						if m.Item(label).Checked(d.UsesCRLF() == crlf).Chosen() {
							a.statusDocumentAction(f, d, func() { d.SetLineEndings(crlf) })
						}
					}
				})
			}
			if visible.language {
				item("lang", info.Language, "", nil)
			}
		}
		if visible.platform {
			item("platform", platform, "", nil)
		}
	})
}
