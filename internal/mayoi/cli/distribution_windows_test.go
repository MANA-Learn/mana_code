// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// Exercise the actual MANA.exe through cmd's PATH lookup. Only a dedicated
// registry key and this child process's environment change, never user PATH.
func TestWindowsInstalledCommandLaunchesActualDistribution(t *testing.T) {
	source := os.Getenv("MANA_PACKAGE_TEST_SOURCE")
	if source == "" {
		t.Skip("set MANA_PACKAGE_TEST_SOURCE to the actual Windows distribution")
	}
	exe, err := filepath.Abs(filepath.Join(source, "MANA.exe"))
	if err != nil {
		t.Fatal(err)
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	name := `Software\MANA-CLI-distribution-test-` + hex.EncodeToString(nonce[:])
	k, existing, err := registry.CreateKey(registry.CURRENT_USER, name, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	k.Close()
	if existing {
		t.Fatal("unexpected existing test key")
	}
	t.Cleanup(func() {
		if err := registry.DeleteKey(registry.CURRENT_USER, name); err != nil {
			t.Error(err)
		}
	})
	store := userPathStore{keyName: name}
	original := PathValue{Text: "%SystemRoot%\\System32;unrelated-user-entry", Expand: true}
	if err := store.Write(original); err != nil {
		t.Fatal(err)
	}
	receipt := filepath.Join(t.TempDir(), "cli.json")
	if _, err := InstallPath(store, receipt, exe); err != nil {
		t.Fatal(err)
	}
	installed, err := store.Read()
	if err != nil || !installed.Expand || !hasDir(installed.Text, filepath.Dir(exe)) {
		t.Fatal("installed path", installed, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), "/d", "/c", "mana --help")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "PATH="+installed.Text)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("installed command: %s: %v", out, err)
	}
	for _, flag := range []string{"-repo", "-goto", "-state"} {
		if !strings.Contains(string(out), flag) {
			t.Fatalf("actual command help missing %s: %s", flag, out)
		}
	}
	if _, err := UninstallPath(store, receipt); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Read(); err != nil || got != original {
		t.Fatal("uninstall changed original path", got, err)
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("ownership receipt retained", err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Fatal("uninstall removed editor", err)
	}
}
