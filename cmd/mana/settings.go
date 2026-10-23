package main

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/theme"
	"os"
	"path/filepath"
	"strings"
)

func (a *application) ensureSettings() {
	if a.settings != nil {
		return
	}
	s := settings.Default()
	s.FontFamily = editor.DefaultFont()
	s.Appearance = "dark"
	s.ProjectTabs = true
	// Preserve manual saves and selection behavior of existing MANA sessions.
	s.AutoSave, s.TerminalCopyOnSelect = false, false
	s.Vim = a.vimEnabled
	if a.store != nil {
		path := filepath.Join(a.store.Root, "settings.json")
		s = settings.New(path, s.Prefs)
		if data, e := os.ReadFile(path); e == nil {
			var p settings.Prefs
			if e = json.Unmarshal(data, &p); e != nil {
				a.status = "Settings: invalid JSON; defaults remain active"
			} else {
				s = settings.Load(path)
			}
		} else if os.IsNotExist(e) {
			loaded := settings.Load(path)
			loaded.SetPrefs(s.Prefs)
			s = loaded
		} else {
			a.reportError("Settings: " + e.Error())
		}
	}
	if e := s.ReadState(); e != nil {
		a.reportError("Project state: " + e.Error())
	}
	a.settings = s
	a.restoreProjectOrder()
	a.vimEnabled = s.Vim
}

func (a *application) startSettingsWatch() {
	a.ensureSettings()
	stop, e := a.settings.Watch(func(p settings.Prefs) { a.post(func() { a.settings.SetPrefs(p); a.applyPreferences() }) })
	if e != nil {
		a.reportError("Settings watch: " + e.Error())
	} else {
		a.stopSettings = stop
	}
}

func (a *application) applyPreferences() {
	a.ensureSettings()
	a.eachWindow(func(owner *application) {
		if !owner.nativeClosed {
			if owner.settings == nil {
				owner.settings = a.settings
			}
			owner.applyWindowPreferences()
			if owner != a && owner.win != nil {
				owner.win.Update(func() {})
			}
		}
	})
	if a.windows != nil {
		a.windows.syncProjectTabs()
	}
}
func (a *application) applyWindowPreferences() {
	p := a.settings.Prefs
	if !p.ProjectIcons {
		a.projectLogos = nil
		a.logoProjects = nil
	}
	a.vimEnabled = p.Vim
	if a.win != nil {
		mygo.Theme.SetSource(theme.Source(p.Theme, p.Appearance))
	}
	light, dark := theme.For(p.Theme, false).Terminal(), theme.For(p.Theme, true).Terminal()
	font := terminalFont(p)
	copyOnSelect := terminal.CopyOnSelectNone
	if p.TerminalCopyOnSelect {
		copyOnSelect = terminal.CopyOnSelectClipboard
	}
	layoutChanged := !a.layoutApplied || a.lastDiffLayout != p.DiffLayout
	a.eachTerminal(func(s *sessionView) {
		if layoutChanged && !s.standalone {
			setReviewLayout(s, p.DiffLayout)
			if s.usesReviewModel() {
				a.buildReview(s)
			}
		}
		if s.term != nil {
			s.term.SetTheme(light, dark)
			s.term.SetFont(font)
			s.term.SetCopyOnSelect(copyOnSelect)
		}
	})
	a.layoutApplied, a.lastDiffLayout = true, p.DiffLayout
	for _, f := range a.files {
		if f.scm != nil {
			f.scm.setTree(p.ScmTree)
		}
		f.invalidateBlame()
		if f.layout != nil && f.layout.loaded {
			a.scheduleFileLayout(f)
		}
		if layoutChanged && f.scm != nil && f.scm.review != nil {
			setReviewLayout(f.scm.review, p.DiffLayout)
		}
		for _, d := range f.docs {
			d.SetVim(p.Vim)
		}
	}
	if p.AutoSave {
		a.autoSaveAll()
	}
}

// Font fallback follows Mayoi cmd/mayoi/panel.go termFont at the pinned commit.
func terminalFont(p settings.Prefs) terminal.Font {
	f := terminal.Font{Family: p.TerminalFontFamily, Size: p.TerminalFontSize, Weight: p.FontWeight, Features: p.FontFeatures}
	if strings.TrimSpace(f.Family) == "" {
		f.Family = p.FontFamily
	}
	if f.Size == 0 {
		f.Size = max(p.FontSize-0.5, 9)
	}
	return f
}

func (a *application) openSettings() {
	a.ensureSettings()
	if a.keys != nil {
		a.keys.open = false
	}
	a.settingsDraft = a.settings.Prefs
	a.settingsOpen = true
}
func (a *application) saveSettings() {
	if e := a.settings.PersistPrefs(a.settingsDraft); e != nil {
		a.reportError("Settings not saved: " + e.Error())
		return
	}
	a.applyPreferences()
	a.settingsDraft = a.settings.Prefs
	a.status = "Settings saved"
}
func (a *application) applyPalette(c *ui.Context) {
	a.ensureSettings()
	a.pal = theme.Apply(c, a.settings.Theme, a.settings.Appearance, a.settings.FontFamily)
	p := a.pal
	bg, panel, ink, muted, accent, amber = p.Editor, p.Chrome, p.Text, p.Muted, p.Accent, p.Modified
}

func (a *application) settingsView(c *ui.Context) {
	p := &a.settingsDraft
	ui.Column(c).Fill().Gap(14).Children(func() {
		ui.Row(c).Gap(10).Children(func() {
			ui.Text(c, "Settings").FontSize(23).Bold().Grow(1)
			ui.Button(c, "Keyboard shortcuts").OnClick(a.openKeybindings)
			ui.Button(c, "Apply settings").OnClick(a.saveSettings)
			ui.Button(c, "Close settings").OnClick(func() { a.cancelCommandMacro(); a.settingsOpen = false })
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(12).Padding(8).Children(func() {
				ui.Button(c, "Open Settings (JSON)").OnClick(a.openSettingsJSON)
				ui.Text(c, "APPEARANCE").Bold()
				ui.Row(c).Gap(8).Children(func() {
					for _, item := range []struct{ name, id string }{{"Mayoi", ""}, {"Claude", "claude"}, {"Qoder", "qoder"}, {"Matrix", "matrix"}} {
						ui.Button(c, item.name).Selected(p.Theme == item.id).OnClick(func() { p.Theme = item.id })
					}
				})
				ui.Row(c).Gap(8).Children(func() {
					for _, item := range []struct{ name, id string }{{"System", ""}, {"Light", "light"}, {"Dark", "dark"}} {
						ui.Button(c, item.name).Selected(p.Appearance == item.id).Disabled(p.Theme == "matrix").OnClick(func() { p.Appearance = item.id })
					}
				})
				ui.Checkbox(c, &p.ReduceMotion, "Reduce motion (pause Matrix rain)")
				ui.Checkbox(c, &p.ProjectTabs, "Compact project tabs (one window)")
				ui.Checkbox(c, &p.ProjectIcons, "Project icons (local favicon or logo)")
				ui.Checkbox(c, &p.ScmTree, "SCM files as tree")
				ui.Text(c, "EDITOR").Bold()
				a.textInput(c, &p.FontFamily).Label("Editor font family")
				numberSetting(c, "Editor font size", &p.FontSize, 9, 28, 1)
				numberSetting(c, "Line height", &p.LineHeight, 1, 3, 0.1)
				weight := float32(p.FontWeight)
				numberSetting(c, "Font weight", &weight, 100, 900, 100)
				p.FontWeight = int(weight)
				features := strings.Join(p.FontFeatures, ",")
				if a.textInput(c, &features).Label("Font features (e.g. calt=0,ss01)").Changed() {
					p.FontFeatures = strings.Split(features, ",")
				}
				ui.Checkbox(c, &p.WordWrap, "Word wrap")
				ui.Checkbox(c, &p.Blame, "Inline blame (last author of the caret line)")
				ui.Checkbox(c, &p.SidebarRight, "Sidebar on right")
				ui.Checkbox(c, &p.AutoSave, "Auto save (only conflict-free buffers)")
				ui.Checkbox(c, &p.Vim, "Vim mode")
				ui.Text(c, "TERMINAL").Bold()
				a.textInput(c, &p.TerminalFontFamily).Label("Terminal font family (empty follows editor)")
				numberSetting(c, "Terminal font size (0 follows editor)", &p.TerminalFontSize, 0, 28, 1)
				ui.Checkbox(c, &p.TerminalCopyOnSelect, "Copy terminal selection to clipboard")
				ui.Text(c, "Review layout").Bold()
				layout := "Automatic"
				if p.DiffLayout == "split" {
					layout = "Side by side"
				} else if p.DiffLayout == "inline" {
					layout = "Inline"
				}
				if ui.Select(c, &layout, []string{"Automatic", "Inline", "Side by side"}).Label("Default diff layout").Changed() {
					p.DiffLayout = map[string]string{"Automatic": "", "Inline": "inline", "Side by side": "split"}[layout]
				}
				ui.Text(c, "Changes apply without restarting terminals or altering session checkpoints.").TextColor(muted)
				ui.Text(c, fmt.Sprintf("Settings file: %s", a.settings.Path())).FontSize(11).TextColor(muted)
			})
		})
	})
}
func numberSetting(c *ui.Context, label string, value *float32, lo, hi, step float64) {
	v := float64(*value)
	if ui.NumberInput(c, &v, lo, hi, step).Label(label).Changed() {
		*value = float32(v)
	}
}
