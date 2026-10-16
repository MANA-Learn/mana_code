package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/workspace"
)

func TestAttentionRemainsUntilHandled(t *testing.T) {
	a := &application{status: "Ready"}
	x := a.addSession(&workspace.Session{ID: "a", Name: "Agent A", Project: "repo-one", Dir: "one"})
	y := a.addSession(&workspace.Session{ID: "b", Name: "Agent B", Project: "repo-two", Dir: "two"})
	a.selected = x
	a.project = x.data.Project
	a.alert(y, "Bell · needs attention")
	tt := ui.NewTester(a.view, 1280, 860)
	if !tt.HasText("● repo-two  (1)") {
		t.Fatalf("project not highlighted: %q", tt.Texts())
	}
	// Prevent a Git read against the intentionally synthetic fixture.
	a.busy = true
	if e := tt.Click("Next attention"); e != nil {
		t.Fatal(e)
	}
	if a.selected != y || y.attention != 1 {
		t.Fatal("switching cleared attention or selected wrong session")
	}
	if e := tt.Click("Mark handled (1)"); e != nil {
		t.Fatal(e)
	}
	if y.attention != 0 {
		t.Fatal("explicit handling did not clear attention")
	}
}
func TestPrototypeLayout(t *testing.T) {
	a := &application{status: "Ready · isolated worktrees", name: "New task"}
	s := a.addSession(&workspace.Session{ID: "one", Name: "Agent A · greeting", Project: "demo-repository", Dir: "C:/MANA/worktrees/one"})
	a.addSession(&workspace.Session{ID: "two", Name: "Agent B · alternative", Project: "demo-repository", Dir: "C:/MANA/worktrees/two"})
	a.selected = s
	s.diff = " hello.go | 2 +-\n\ndiff --git a/hello.go b/hello.go\n--- a/hello.go\n+++ b/hello.go\n@@ -1,5 +1,5 @@\n package demo\n \n func Greeting() string {\n-    return \"Hello\"\n+    return \"Hello from agent A\"\n }\n\n+++ New file: agent-A.txt\n+A new file owned by this demo session."
	a.alert(a.sessions[1], "Demo agent B needs review")
	tt := ui.NewTester(a.view, 1280, 860)
	tt.SetDark(true)
	tt.Frame()
	if !tt.HasText("SESSION CHANGES") {
		t.Fatal("missing changes view")
	}
	if path := os.Getenv("MANA_SCREENSHOT"); path != "" {
		if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			t.Fatal(e)
		}
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, tt.Image()); e != nil {
			t.Fatal(e)
		}
	}
	for _, size := range [][2]int{{1024, 700}, {1440, 900}} {
		tt.SetSize(size[0], size[1])
		if !tt.HasText("Preview group revert") {
			t.Fatal("missing rollback control")
		}
	}
}
func TestShellUsesExplicitProgram(t *testing.T) {
	for _, cmd := range []string{"", "claude", "echo hello"} {
		s := shell(cmd)
		if len(s) == 0 || s[0] == "" {
			t.Fatal("missing shell")
		}
		if cmd != "" && !strings.Contains(strings.Join(s, " "), cmd) {
			t.Fatal("missing command")
		}
	}
}
