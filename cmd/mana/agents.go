package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"strings"
)

func (a *application) bindAgent(s *sessionView, id string) {
	if a.busy || s.running {
		return
	}
	next := a.agents.Clone()
	if e := next.Bind(s.data.ID, s.data.Project, id); e != nil {
		a.reportError(e.Error())
		return
	}
	a.job("Saving agent selection…", func() (func(), error) {
		e := next.Save(a.store.Root)
		return func() { a.agents = next; s.agentID = id; a.status = "Agent selection saved." }, e
	})
}
func (a *application) editAgent(s *sessionView) {
	p, ok := a.agents.Profile(s.agentID)
	if !ok {
		return
	}
	a.editProfile = p.ID
	a.editCommand = p.Command
	a.editingAgent = true
}
func (a *application) saveAgent() {
	if a.busy {
		return
	}
	next := a.agents.Clone()
	for i := range next.Profiles {
		if next.Profiles[i].ID == a.editProfile {
			next.Profiles[i].Command = strings.TrimSpace(a.editCommand)
		}
	}
	a.job("Saving launch command…", func() (func(), error) {
		e := next.Save(a.store.Root)
		return func() {
			a.agents = next
			a.editingAgent = false
			a.status = "Launch command saved. Sessions keep their own working directory."
		}, e
	})
}
func (a *application) launchAgent(s *sessionView) {
	p, ok := a.agents.Profile(s.agentID)
	if !ok || strings.TrimSpace(p.Command) == "" {
		a.status = "Configure this agent's launch command first."
		a.editAgent(s)
		return
	}
	if a.busy || s.running {
		return
	}
	next := a.agents.Clone()
	if e := next.Bind(s.data.ID, s.data.Project, p.ID); e != nil {
		a.reportError(e.Error())
		return
	}
	a.job("Saving agent launch…", func() (func(), error) {
		e := next.Save(a.store.Root)
		return func() { a.agents = next; a.launchCommand(s, p.Command) }, e
	})
}
func (a *application) agentBar(c *ui.Context, s *sessionView) {
	p, ok := a.agents.Profile(s.agentID)
	if !ok {
		return
	}
	if s.running && !a.editingAgent {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.Name+" · Running").FontSize(11).TextColor(muted).Grow(1).MinWidth(0).SingleLine()
			ui.Button(c, "Configure").Disabled(a.busy).OnClick(func() { a.editAgent(s) })
			label := "Expand"
			if a.tabTerminal {
				label = "Dock"
			}
			ui.Button(c, label).OnClick(func() { a.toggleSessionFullscreen(s) })
		})
		return
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "AGENT").Bold().TextColor(accent)
			names := make([]string, 0, len(a.agents.Profiles))
			for _, p := range a.agents.Profiles {
				names = append(names, p.Name)
			}
			selected := p.Name
			ui.Select(c.Key(s.data.ID+"-agent"), &selected, names).Width(140).Disabled(a.busy || s.running).OnChange(func() {
				for _, profile := range a.agents.Profiles {
					if profile.Name == selected {
						a.bindAgent(s, profile.ID)
						break
					}
				}
			})
			ui.Button(c, "Configure").Disabled(a.busy).OnClick(func() { a.editAgent(s) })
			ui.PrimaryButton(c, "Launch agent").Disabled(a.busy || s.running).OnClick(func() { a.launchAgent(s) })
			ui.Button(c, "Open shell").Disabled(a.busy || s.running).OnClick(func() { a.launchCommand(s, "") })
			if strings.HasPrefix(s.data.Name, "Agent ") && !remote.Is(s.data.Dir) {
				ui.Button(c, "Run demo agent").Disabled(a.busy || s.running).OnClick(func() {
					cmd, e := a.demoCommand(s)
					if e != nil {
						a.reportError(e.Error())
						return
					}
					a.launch(s, cmd)
				})
			}
			label := "Expand"
			if a.tabTerminal {
				label = "Dock"
			}
			ui.Button(c, label).OnClick(func() { a.toggleSessionFullscreen(s) })
		})
		cmd := p.Command
		if cmd == "" {
			cmd = "Configure a command to launch"
		}
		ui.Text(c, fmt.Sprintf("%s  ·  %s", p.Name, cmd)).TextColor(muted).FontSize(10).SingleLine()
		if a.editingAgent {
			editing, _ := a.agents.Profile(a.editProfile)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, editing.Name).FontSize(11)
				a.textInput(c.Key("agent-command"), &a.editCommand).Placeholder("CLI command, including optional arguments").Grow(1).Disabled(a.busy)
				ui.Button(c, "Save command").Disabled(a.busy).OnClick(a.saveAgent)
				ui.Button(c, "Cancel config").Disabled(a.busy).OnClick(func() { a.editingAgent = false })
			})
		}
	})
}
