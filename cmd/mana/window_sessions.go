package main

import "slices"

// Rebind persisted sessions only after their previous window has retired.
// A closing PTY therefore retains both its guard and its unique session owner.
func (a *application) recoverWindowSessions(root string) bool {
	if a.store == nil {
		return false
	}
	project, selected := a.project, a.selected
	changed := false
	for _, data := range a.store.Sessions {
		if data.Project != root {
			continue
		}
		owned := false
		a.eachWindow(func(owner *application) {
			for _, s := range owner.sessions {
				if s.data != nil && s.data.ID == data.ID {
					owned = true
				}
			}
		})
		if owned {
			continue
		}
		a.addSession(data)
		changed = true
	}
	a.project, a.selected = project, selected
	return changed
}

func (g *windowGroup) reconcileSessions() {
	if !g.sessionsDirty {
		return
	}
	for _, a := range g.apps {
		if !a.nativeClosed && a.busy {
			return
		}
	}
	g.sessionsDirty = false
	for _, a := range g.apps {
		if a.nativeClosed {
			continue
		}
		changed := false
		for _, root := range slices.Clone(a.projects) {
			if !a.workspaceClosed(root, root) && a.recoverWindowSessions(root) {
				changed = true
			}
		}
		if changed && a.win != nil {
			a.win.Update(func() {})
		}
	}
	if front := g.front(); front != nil {
		front.keepActiveProject()
	}
}
