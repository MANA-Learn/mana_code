package main

import (
	"mana/internal/mayoi/cli"
	"strings"
	"testing"
)

func TestCLICommandsUseWorkerAndPreserveBuffers(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private installer buffer\n")
	installed, removed := false, false
	a.cliInstall = func() (string, error) { installed = true; return "fixture-user-bin", nil }
	a.cliUninstall = func() ([]string, error) { removed = true; return []string{"fixture-user-bin"}, nil }
	if !a.runCommand("file.installCLI") {
		t.Fatal("install command unavailable")
	}
	pump(func() bool { return !a.busy && installed })
	if !strings.Contains(a.status, "mana command installed") {
		t.Fatal(a.status)
	}
	if !a.runCommand("file.uninstallCLI") {
		t.Fatal("uninstall command unavailable")
	}
	pump(func() bool { return !a.busy && removed })
	if !strings.Contains(a.status, "Removed the managed") {
		t.Fatal(a.status)
	}
	a.cliInstall = func() (string, error) { return "", cli.ErrCanceled }
	a.runCommand("file.installCLI")
	pump(func() bool { return !a.busy })
	if a.status != "CLI installation canceled" || !d.Dirty() || d.Text() != "private installer buffer\n" || f.closed {
		t.Fatal("cancellation lost buffer")
	}
	tt.Frame()
}
