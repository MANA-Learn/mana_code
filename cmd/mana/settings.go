package main

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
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
	a.applyMenuLanguage()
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
	label := func(s string) string { return localization.Label(a.menuLocale(), s) }
	ui.Column(c).Fill().Gap(14).Children(func() {
		ui.Row(c).Wrap().Gap(10).Children(func() {
			ui.Text(c, label("Settings")).FontSize(23).Bold().Grow(1)
			ui.Button(c, label("Keyboard shortcuts")).OnClick(a.openKeybindings)
			ui.Button(c, label("Apply settings")).OnClick(a.saveSettings)
			ui.Button(c, label("Close settings")).OnClick(func() { a.cancelCommandMacro(); a.settingsOpen = false })
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(12).Padding(8).Children(func() {
				ui.Button(c, label("Open Settings (JSON)")).OnClick(a.openSettingsJSON)
				ui.Text(c, label("Language")).Bold()
				choices := localization.Choices()
				names := []string{label("System default")}
				selected := names[0]
				for _, choice := range choices {
					names = append(names, choice.Name)
					if p.Language == choice.Tag || p.Language == "" && choice.Tag == "en" {
						selected = choice.Name
					}
				}
				if ui.Select(c, &selected, names).Label(label("Language")).Changed() {
					p.Language = "system"
					for _, choice := range choices {
						if selected == choice.Name {
							p.Language = choice.Tag
						}
					}
				}
				ui.Text(c, a.tr("APPEARANCE")).Bold()
				ui.Row(c).Gap(8).Children(func() {
					for _, item := range []struct{ name, id string }{{"Mayoi", ""}, {"Claude", "claude"}, {"Qoder", "qoder"}, {"Matrix", "matrix"}} {
						ui.Button(c, a.tr(item.name)).Selected(p.Theme == item.id).OnClick(func() { p.Theme = item.id })
					}
				})
				ui.Row(c).Gap(8).Children(func() {
					for _, item := range []struct{ name, id string }{{"System", ""}, {"Light", "light"}, {"Dark", "dark"}} {
						ui.Button(c, a.tr(item.name)).Selected(p.Appearance == item.id).Disabled(p.Theme == "matrix").OnClick(func() { p.Appearance = item.id })
					}
				})
				ui.Checkbox(c, &p.ReduceMotion, a.tr("Reduce motion (pause Matrix rain)"))
				ui.Checkbox(c, &p.ProjectTabs, a.tr("Compact project tabs (one window)"))
				ui.Checkbox(c, &p.ProjectIcons, a.tr("Project icons (local favicon or logo)"))
				ui.Checkbox(c, &p.ScmTree, a.tr("SCM files as tree"))
				ui.Text(c, a.tr("EDITOR")).Bold()
				ui.Text(c, a.tr("Editor font family")+":").FontSize(11).TextColor(muted)
				a.textInput(c, &p.FontFamily).Label(a.tr("Editor font family"))
				numberSetting(c, a.tr("Editor font size"), &p.FontSize, 9, 28, 1)
				numberSetting(c, a.tr("Line height"), &p.LineHeight, 1, 3, 0.1)
				weight := float32(p.FontWeight)
				numberSetting(c, a.tr("Font weight"), &weight, 100, 900, 100)
				p.FontWeight = int(weight)
				features := strings.Join(p.FontFeatures, ",")
				ui.Text(c, a.tr("Font features (e.g. calt=0,ss01)")+":").FontSize(11).TextColor(muted)
				if a.textInput(c, &features).Label(a.tr("Font features (e.g. calt=0,ss01)")).Changed() {
					p.FontFeatures = strings.Split(features, ",")
				}
				ui.Checkbox(c, &p.WordWrap, a.tr("Word wrap"))
				ui.Checkbox(c, &p.Blame, a.tr("Inline blame (last author of the caret line)"))
				ui.Checkbox(c, &p.SidebarRight, a.tr("Sidebar on right"))
				ui.Checkbox(c, &p.AutoSave, a.tr("Auto save (only conflict-free buffers)"))
				ui.Checkbox(c, &p.Vim, a.tr("Vim mode"))
				ui.Text(c, a.tr("TERMINAL")).Bold()
				ui.Text(c, a.tr("Terminal font family (empty follows editor)")+":").FontSize(11).TextColor(muted)
				a.textInput(c, &p.TerminalFontFamily).Label(a.tr("Terminal font family (empty follows editor)"))
				numberSetting(c, a.tr("Terminal font size (0 follows editor)"), &p.TerminalFontSize, 0, 28, 1)
				ui.Checkbox(c, &p.TerminalCopyOnSelect, a.tr("Copy terminal selection to clipboard"))
				ui.Text(c, a.tr("Review layout")).Bold()
				layouts := []struct{ value, label string }{{"", "Automatic"}, {"inline", "Inline"}, {"split", "Side by side"}}
				names = nil
				layout := a.tr("Automatic")
				for _, choice := range layouts {
					name := a.tr(choice.label)
					names = append(names, name)
					if p.DiffLayout == choice.value {
						layout = name
					}
				}
				if ui.Select(c, &layout, names).Label(a.tr("Default diff layout")).Changed() {
					for _, choice := range layouts {
						if layout == a.tr(choice.label) {
							p.DiffLayout = choice.value
							break
						}
					}
				}
				ui.Text(c, a.tr("Changes apply without restarting terminals or altering session checkpoints.")).TextColor(muted)
				ui.Text(c, fmt.Sprintf(a.tr("Settings file: %s"), a.settings.Path())).FontSize(11).TextColor(muted)
			})
		})
	})
}
func numberSetting(c *ui.Context, label string, value *float32, lo, hi, step float64) {
	ui.Text(c, label+":").FontSize(11).TextColor(muted)
	v := float64(*value)
	if ui.NumberInput(c, &v, lo, hi, step).Label(label).Changed() {
		*value = float32(v)
	}
}
