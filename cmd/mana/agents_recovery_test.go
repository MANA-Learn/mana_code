// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/agent"
	"mana/internal/workspace"
)

func TestAgentProfileRecoveryKeepsOwnersAndRequiresValidReload(t *testing.T) {
	g, _, owners, _, pump := railFixture(t, 2)
	a, peer := owners[0], owners[1]
	path := filepath.Join(g.store.Root, "agents.json")
	bad := `{"Profiles":[]}`
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	fallback, err := agent.Load(g.store.Root)
	if err == nil {
		t.Fatal("invalid config accepted")
	}
	a.publishAgents(fallback)
	s := &sessionView{data: &workspace.Session{ID: "recovery", Project: a.project, Dir: a.project}, agentID: "claude", generation: 7}
	a.sessions = append(a.sessions, s)
	a.bindAgent(s, "codex")
	pump(func() bool { return !a.busy })
	a.launchAgent(s)
	pump(func() bool { return !a.busy })
	a.editProfile, a.editCommand, a.editingAgent = "custom", "echo must-not-save", true
	a.saveAgent()
	pump(func() bool { return !a.busy })
	a.reloadAgents()
	pump(func() bool { return !a.busy })
	if data, err := os.ReadFile(path); err != nil || string(data) != bad {
		t.Fatal("recovery replaced original file", err)
	}
	if s.agentID != "claude" || s.running || s.term != nil || s.generation != 7 || !a.editingAgent || peer.agents.ReadError() == nil {
		t.Fatal("failed recovery changed session or peer state")
	}
	fixed := agent.Defaults()
	fixed.Profiles[2].Command = "echo repaired"
	if err := fixed.Bind(s.data.ID, s.data.Project, "custom"); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(fixed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	peer.reloadAgents()
	pump(func() bool { return !peer.busy })
	for _, owner := range owners {
		profile, ok := owner.agents.Profile("custom")
		if owner.agents.ReadError() != nil || !ok || profile.Command != "echo repaired" || owner.editingAgent {
			t.Fatal("valid reload not shared")
		}
	}
	if s.running || s.term != nil || s.generation != 7 {
		t.Fatal("reload launched or replaced terminal")
	}
}
