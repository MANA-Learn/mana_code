//go:build windows

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package mygo

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/update"
)

// Exercise the actual MANA release command, then feed its archive to the
// unchanged runtime installer. Keys and installation directories are ephemeral.
func TestMANAReleaseToolArchiveInstallsRuntimeAndLicenses(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	public := base64.StdEncoding.EncodeToString(pub)
	root := t.TempDir()
	source := filepath.Join(root, "source")
	out := filepath.Join(root, "release")
	files := map[string]string{"MANA.exe": "new executable", "ghostty-vt.dll": "new VT", "LICENSE.txt": "MIT", "licenses/Mayoi-LICENSE.txt": "Mayoi MIT", "licenses/ghostty-LICENSE.txt": "Ghostty MIT"}
	for name, text := range files {
		path := filepath.Join(source, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	meta, _ := json.Marshal(map[string]any{"version": "0.42.1", "target": "windows-amd64", "production": true, "updateFeed": "https://example.invalid/update-windows-amd64.json", "updatePublicKey": public})
	if err := os.WriteFile(filepath.Join(source, "BUILD-INFO.json"), meta, 0644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./cmd/mana-update-release", "-source", source, "-output", out, "-target", "windows-amd64", "-version", "0.42.1", "-public-key", public, "-archive-url", "https://example.invalid/mana.tar.gz")
	cmd.Env = append(os.Environ(), "MANA_UPDATE_PRIVATE_KEY="+base64.StdEncoding.EncodeToString(priv))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("release tool: %v: %s", err, output)
	}
	data, err := os.ReadFile(filepath.Join(out, "update-windows-amd64.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest update.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	archive, err := os.ReadFile(filepath.Join(out, "mana.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mana.tar.gz" {
			_, _ = w.Write(archive)
			return
		}
		_ = json.NewEncoder(w).Encode(manifest)
	}))
	defer srv.Close()
	manifest.URL = srv.URL + "/mana.tar.gz"
	up, err := checkUpdate(ctx, srv.URL+"/update.json", public, "0.42.0")
	if err != nil || up == nil {
		t.Fatal("runtime check", err)
	}
	target := filepath.Join(root, "installed")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "MANA.exe"), []byte("old executable"), 0644); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(root, "session-state.json")
	if err := os.WriteFile(sentinel, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installUpdate(ctx, up.manifest, public, up.current, target, nil); err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		if b, err := os.ReadFile(filepath.Join(target, name)); err != nil || string(b) != want {
			t.Fatal("update omitted runtime or license", name, err)
		}
	}
	if b, err := os.ReadFile(sentinel); err != nil || string(b) != "untouched" {
		t.Fatal("outside session state changed", err)
	}
}
