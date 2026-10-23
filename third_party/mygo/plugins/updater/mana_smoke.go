//go:build mana_update_smoke

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package updater

// SmokeView observes the actual native session. It exists only in diagnostic
// builds; production binaries cannot bypass the update window through this API.
func SmokeView() (actions []string, visible bool, detail string) {
	u := used()
	u.mu.Lock()
	s := u.session
	u.mu.Unlock()
	if s == nil {
		return nil, false, ""
	}
	v, _ := s.Current()
	s.mu.Lock()
	visible = s.win != nil && s.shown && !s.ended
	s.mu.Unlock()
	for _, b := range v.Buttons {
		if !b.Disabled {
			actions = append(actions, string(b.Action))
		}
	}
	return actions, visible, v.Detail
}

// SmokeRespond invokes the same generation-checked handler as a native button.
func SmokeRespond(actionName string) {
	u := used()
	u.mu.Lock()
	s := u.session
	u.mu.Unlock()
	if s != nil {
		v, _ := s.Current()
		s.Respond(v.Prompt, action(actionName), false)
	}
}
