// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts fixed Mayoi projects.go projectLogo/needsLogoScan/scanProjectLogo.
// MANA scans at most two projects concurrently, retains the original root
// and drops results for closed projects or disabled settings.
package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/projectlogo"
)

type projectLogoState struct {
	src           ui.ImageSource
	running, done bool
	scanned       time.Time
}

func (a *application) syncProjectLogos() {
	if a.settings == nil || !a.settings.ProjectIcons {
		a.projectLogos = nil
		a.logoProjects = nil
		return
	}
	if slices.Equal(a.logoProjects, a.projects) {
		return
	}
	a.logoProjects = slices.Clone(a.projects)
	if a.projectLogos == nil {
		a.projectLogos = map[string]*projectLogoState{}
	}
	for root := range a.projectLogos {
		if !slices.Contains(a.projects, root) {
			delete(a.projectLogos, root)
		}
	}
	for _, root := range a.projects {
		if a.projectLogos[root] == nil {
			a.projectLogos[root] = &projectLogoState{}
		}
	}
}

func (a *application) projectLogo(root string) ui.ImageSource {
	if a.settings == nil || !a.settings.ProjectIcons {
		return nil
	}
	state := a.projectLogos[root]
	if state == nil {
		return nil
	}
	if state.running || state.done && (state.src != nil || time.Since(state.scanned) < time.Minute) || a.logoScans >= 2 || !sshOnline(root) {
		return state.src
	}
	state.running, state.done, state.scanned = true, true, time.Now()
	a.logoScans++
	go func() {
		src := projectlogo.Load(root)
		a.post(func() {
			a.logoScans--
			if a.settings == nil || !a.settings.ProjectIcons || a.projectLogos[root] != state || !slices.Contains(a.projects, root) {
				return
			}
			state.running, state.src = false, src
		})
	}()
	return state.src
}
