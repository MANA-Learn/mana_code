package main

import (
	"testing"

	"mana/internal/agent"
	"mana/internal/workspace"
)

func TestAgentConfigurationPublishedAcrossOwnersWithoutLostBindings(t *testing.T) {
	g, _, owners, _, pump := railFixture(t, 2)
	a, b := owners[0], owners[1]
	a.publishAgents(agent.Defaults())
	first := &sessionView{data: &workspace.Session{ID: "first", Project: a.project, Dir: a.project}}
	second := &sessionView{data: &workspace.Session{ID: "second", Project: b.project, Dir: b.project}}
	a.bindAgent(first, "custom")
	pump(func() bool { return !a.busy })
	b.bindAgent(second, "claude")
	pump(func() bool { return !b.busy })
	b.editProfile, b.editCommand, b.editingAgent = "custom", "echo configured-custom", true
	b.saveAgent()
	pump(func() bool { return !b.busy })
	a.editProfile, a.editCommand, a.editingAgent = "claude", "echo configured-claude", true
	a.saveAgent()
	pump(func() bool { return !a.busy })
	check := func(c agent.Config) {
		t.Helper()
		p, ok := c.Profile("custom")
		q, ok2 := c.Profile("claude")
		if !ok || !ok2 || p.Command != "echo configured-custom" || q.Command != "echo configured-claude" || c.Sessions["first"] != "custom" || c.Sessions["second"] != "claude" || c.Projects[a.project] != "custom" || c.Projects[b.project] != "claude" {
			t.Fatal("owner saved a stale configuration over peer settings", c)
		}
	}
	for _, owner := range owners {
		check(owner.agents)
	}
	saved, err := agent.Load(g.store.Root)
	if err != nil {
		t.Fatal(err)
	}
	check(saved)
	a.editCommand = "invalid\x00command"
	a.saveAgent()
	pump(func() bool { return !a.busy })
	for _, owner := range owners {
		check(owner.agents)
	}
	saved, err = agent.Load(g.store.Root)
	if err != nil {
		t.Fatal(err)
	}
	check(saved)
	if first.running || second.running {
		t.Fatal("configuration-only test started an agent")
	}
}
