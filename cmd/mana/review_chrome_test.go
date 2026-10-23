package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/agent"
	"mana/internal/workspace"
)

func TestSessionReviewLayoutMenuPreservesComparisonScope(t *testing.T) {
	a := &application{}
	s := &sessionView{data: &workspace.Session{ID: "menu"}, reviewMode: workspace.StagedView}
	tt := ui.NewTester(func(c *ui.Context) { a.applyPalette(c); a.sessionReviewLayout(c, s) }, 360, 180)
	for _, choice := range []struct {
		label       string
		auto, split bool
	}{{"Side by side", false, true}, {"Unified diff", false, false}, {"Auto diff layout", true, false}} {
		if err := tt.Click("Review layout"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(choice.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if s.reviewAuto != choice.auto || s.reviewSplit != choice.split || s.reviewMode != workspace.StagedView {
			t.Fatal("layout changed the comparison scope or ignored the choice", choice, s.reviewMode)
		}
	}
}

func TestCompactAgentBarConfigurationDoesNotLaunch(t *testing.T) {
	for _, width := range []int{360, 720} {
		for _, running := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/running=%v", width, running), func(t *testing.T) {
				a := &application{agents: agent.Defaults()}
				s := &sessionView{data: &workspace.Session{ID: "config", Name: "Task"}, agentID: "custom", running: running, generation: 9}
				tt := ui.NewTester(func(c *ui.Context) { a.applyPalette(c); a.agentBar(c, s) }, width, 300)
				for _, label := range []string{"Configure", "Expand"} {
					r, ok := tt.Find(label)
					if !ok || r.X < 0 || r.X+r.W > float32(width)+1 {
						t.Fatal("agent control outside viewport", label, r)
					}
				}
				if !running {
					if _, ok := tt.Find("Launch agent"); !ok {
						t.Fatal("direct launch action missing")
					}
					// An empty custom command opens configuration without invoking a CLI.
					if err := tt.Click("Launch agent"); err != nil {
						t.Fatal(err)
					}
				} else if err := tt.Click("Configure"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if !a.editingAgent || s.running != running || s.generation != 9 || s.term != nil || a.busy {
					t.Fatal("configuration changed the process or terminal lifecycle")
				}
				if err := tt.Click("Cancel config"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if a.editingAgent || s.running != running || s.generation != 9 {
					t.Fatal("cancel changed the agent lifecycle")
				}
			})
		}
	}
}
