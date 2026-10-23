// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRefusesOutputInsideDistribution(t *testing.T) {
	source := t.TempDir()
	if _, err := pack(source, filepath.Join(source, "release.zip")); err == nil || !strings.Contains(err.Error(), "outside source") {
		t.Fatal(err)
	}
}

func TestOversizeDistributionPublishesNothing(t *testing.T) {
	source := t.TempDir()
	f, err := os.Create(filepath.Join(source, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	err = f.Truncate(maxInstalledBytes + 1)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	output := filepath.Join(t.TempDir(), "oversize.zip")
	if _, err := pack(source, output); err == nil || !strings.Contains(err.Error(), "exceeds 30 MB") {
		t.Fatal("budget accepted", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("oversized input published an archive", err)
	}
}

// Opt-in against an actual ordinary production build, never a fake executable.
// This validates the artifact that will ship without touching user state or PATH.
func TestWindowsDistributionArtifact(t *testing.T) {
	source := os.Getenv("MANA_PACKAGE_TEST_SOURCE")
	if source == "" {
		t.Skip("set MANA_PACKAGE_TEST_SOURCE to a complete production windows-amd64 distribution")
	}
	t.Run("roundtrip-and-existing-output", func(t *testing.T) {
		output := filepath.Join(t.TempDir(), "MANA.zip")
		r, err := pack(source, output)
		if err != nil {
			t.Fatal(err)
		}
		archive, err := os.ReadFile(output)
		if err != nil || digest(archive) != r.ArchiveSHA256 {
			t.Fatal("archive digest", err)
		}
		z, err := zip.OpenReader(output)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		seen := make(map[string][]byte)
		var total int64
		for _, f := range z.File {
			name, ok := strings.CutPrefix(f.Name, "MANA Code/")
			if !ok || !filepath.IsLocal(name) || strings.Contains(name, "\\") {
				t.Fatalf("unsafe member %s", f.Name)
			}
			if _, ok := seen[name]; ok {
				t.Fatal("duplicate ZIP member", name)
			}
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(rc)
			closeErr := rc.Close()
			if err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
			seen[name] = data
			total += int64(len(data))
			if name != "SHA256SUMS" {
				original, err := os.ReadFile(filepath.Join(source, filepath.FromSlash(name)))
				if err != nil || digest(original) != digest(data) {
					t.Fatal("changed archive member", name, err)
				}
			}
		}
		if total != r.InstalledBytes || total > maxInstalledBytes || len(seen) != r.Files {
			t.Fatal("incorrect size/count", r, total)
		}
		lines := strings.Split(strings.TrimSpace(string(seen["SHA256SUMS"])), "\n")
		if len(lines) != len(seen)-1 {
			t.Fatal("checksum coverage")
		}
		for _, line := range lines {
			hash, name, ok := strings.Cut(line, "  ")
			if !ok || digest(seen[name]) != hash {
				t.Fatal("invalid checksum", line)
			}
		}
		if _, err := pack(source, output); err == nil {
			t.Fatal("overwrote an existing archive")
		}
		after, _ := os.ReadFile(output)
		if digest(after) != r.ArchiveSHA256 {
			t.Fatal("existing archive changed")
		}
		repeated, err := pack(source, filepath.Join(t.TempDir(), "repeat.zip"))
		if err != nil || repeated.ArchiveSHA256 != r.ArchiveSHA256 {
			t.Fatal("same input produced a different archive", repeated, err)
		}
	})
	for _, tc := range []struct {
		name, path, content, want string
		remove                    bool
	}{
		{"state-leak", ".mana/session.json", "private state", "unexpected package directory", false},
		{"unreviewed-file", "debug.log", "local log", "unexpected package file", false},
		{"unreviewed-license-file", "licenses/private.txt", "private material", "unexpected package file", false},
		{"missing-upstream-license", "licenses/Mayoi-LICENSE.txt", "", "missing distribution file", true},
		{"missing-linked-license", "licenses/github.com_yuin_goldmark-LICENSE.txt", "", "missing linked module license", true},
		{"wrong-native-library", "ghostty-vt.dll", "foreign DLL", "Ghostty library", false},
		{"stale-build-info", "BUILD-INFO.json", `{"version":"99.0.0","target":"windows-amd64","production":true}`, "executable checksum", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copy := filepath.Join(t.TempDir(), "distribution")
			if err := os.CopyFS(copy, os.DirFS(source)); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(copy, filepath.FromSlash(tc.path))
			var err error
			if tc.remove {
				err = os.Remove(path)
			} else {
				if err = os.MkdirAll(filepath.Dir(path), 0700); err == nil {
					err = os.WriteFile(path, []byte(tc.content), 0600)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(t.TempDir(), "bad.zip")
			if _, err = pack(copy, output); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatal("invalid input published an archive", err)
			}
		})
	}
}
