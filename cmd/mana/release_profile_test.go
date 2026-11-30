// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"github.com/egoist/mygo"
	"os"
	"path/filepath"
	"testing"
)

func TestAlphaStorageKeepsExistingReleaseAndExplicitStateSeparate(t *testing.T) {
	config := t.TempDir()
	legacy := filepath.Join(config, "MANA Code", "prototype")
	if got := defaultStateDirectory(config, ""); got != legacy {
		t.Fatal("ordinary release changed", got)
	}
	alpha := defaultStateDirectory(config, "alpha")
	if alpha == legacy || alpha != filepath.Join(config, "MANA Code", "macos-alpha") {
		t.Fatal(alpha)
	}
	if paths := alphaStoragePaths(legacy, ""); paths != nil {
		t.Fatal("ordinary native UI paths overridden")
	}
	// Explicit --state must also isolate native locale/geometry/cache/log data;
	// it must never fall back to either default profile.
	explicit := filepath.Join(t.TempDir(), "state with spaces")
	paths := alphaStoragePaths(explicit, "alpha")
	for _, name := range []mygo.PathName{mygo.PathUserData, mygo.PathCache, mygo.PathLogs} {
		if filepath.Dir(paths[name]) != explicit {
			t.Fatal(name, paths[name])
		}
	}
	if len(paths) != 3 {
		t.Fatal(paths)
	}
}

func TestAlphaStorageCreatesNativeDirectoriesAndKeepsObstructingFile(t *testing.T) {
	root := t.TempDir()
	paths, err := prepareAlphaStorage(root, "alpha")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			t.Fatal("native preference directory unavailable", path, err)
		}
	}
	other := t.TempDir()
	obstacle := filepath.Join(other, "native-cache")
	if err := os.WriteFile(obstacle, []byte("keep recovery file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareAlphaStorage(other, "alpha"); err == nil {
		t.Fatal("obstructed native directory accepted")
	}
	if data, err := os.ReadFile(obstacle); err != nil || string(data) != "keep recovery file" {
		t.Fatal("obstruction was overwritten", err)
	}
	untouched := filepath.Join(t.TempDir(), "not-created")
	if paths, err := prepareAlphaStorage(untouched, ""); err != nil || paths != nil {
		t.Fatal(paths, err)
	}
	if _, err := os.Stat(untouched); !os.IsNotExist(err) {
		t.Fatal("ordinary release created alpha directories", err)
	}
}

func TestPublicBetaStorageKeepsLegacyAlphaAndExplicitProfilesSeparate(t *testing.T) {
	config := t.TempDir()
	beta := defaultStateDirectory(config, "beta")
	if beta != filepath.Join(config, "MANA Code", "public-beta") {
		t.Fatal(beta)
	}
	for _, channel := range []string{"", "alpha"} {
		old := defaultStateDirectory(config, channel)
		if old == beta {
			t.Fatal("beta reused existing profile", channel)
		}
		if err := os.MkdirAll(old, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(old, "sentinel"), []byte(channel+" keep"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, state := range []string{beta, filepath.Join(t.TempDir(), "explicit beta state")} {
		paths, err := prepareAlphaStorage(state, "beta")
		if err != nil || len(paths) != 3 {
			t.Fatal(paths, err)
		}
		for _, path := range paths {
			if filepath.Dir(path) != state {
				t.Fatal("escaped beta state", path)
			}
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				t.Fatal(path, err)
			}
		}
	}
	for _, channel := range []string{"", "alpha"} {
		data, err := os.ReadFile(filepath.Join(defaultStateDirectory(config, channel), "sentinel"))
		if err != nil || string(data) != channel+" keep" {
			t.Fatal("old profile modified", channel, err)
		}
	}
	blocked := t.TempDir()
	obstacle := filepath.Join(blocked, "native-ui")
	if err := os.WriteFile(obstacle, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareAlphaStorage(blocked, "beta"); err == nil {
		t.Fatal("beta overwrote obstructing file")
	}
	if data, err := os.ReadFile(obstacle); err != nil || string(data) != "keep" {
		t.Fatal("beta obstruction changed", err)
	}
}
