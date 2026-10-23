// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/update"
)

func releaseFixture(t *testing.T, target string) (options, string, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	o := options{source: filepath.Join(base, "app"), output: filepath.Join(base, "signed"), target: target, version: "0.42.0-beta.1", publicKey: base64.StdEncoding.EncodeToString(pub), archiveURL: "https://github.com/MANA-Learn/mana_code/releases/download/v0.42.0-beta.1/mana-" + target + ".tar.gz"}
	exe, lib, resources := "mana", "libghostty-vt.so", o.source
	if target == "windows-amd64" {
		exe, lib = "MANA.exe", "ghostty-vt.dll"
	}
	if strings.HasPrefix(target, "darwin-") {
		o.source += ".app"
		exe, lib, resources = "Contents/MacOS/mana", "libghostty-vt.dylib", filepath.Join(o.source, "Contents/Resources")
	}
	for _, name := range []string{filepath.Join(o.source, exe), filepath.Join(resources, lib), filepath.Join(resources, "LICENSE.txt"), filepath.Join(resources, "licenses/Mayoi-LICENSE.txt"), filepath.Join(resources, "licenses/ghostty-LICENSE.txt")} {
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("fixture\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := json.Marshal(map[string]any{"version": o.version, "target": target, "production": true, "updateFeed": "https://github.com/MANA-Learn/mana_code/releases/latest/download/update-" + target + ".json", "updatePublicKey": o.publicKey})
	if err := os.WriteFile(filepath.Join(resources, "BUILD-INFO.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	return o, base64.StdEncoding.EncodeToString(priv), exe
}

func TestReleaseArchiveIncludesRuntimeAndExecutableMode(t *testing.T) {
	for _, target := range []string{"windows-amd64", "darwin-amd64", "darwin-arm64", "linux-amd64"} {
		t.Run(target, func(t *testing.T) {
			o, key, exe := releaseFixture(t, target)
			if err := publish(o, key); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(o.output, update.ManifestName(target)))
			if err != nil {
				t.Fatal(err)
			}
			var m update.Manifest
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatal(err)
			}
			archive, err := os.ReadFile(filepath.Join(o.output, "mana-"+target+".tar.gz"))
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(archive)
			pub, _ := update.ParsePublicKey(o.publicKey)
			if err := update.Verify(pub, sum[:], m.Signature); err != nil {
				t.Fatal(err)
			}
			if m.Size != int64(len(archive)) || m.Version != o.version || m.URL != o.archiveURL {
				t.Fatal("manifest differs from signed archive")
			}
			f, err := os.Open(filepath.Join(o.output, "mana-"+target+".tar.gz"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			gz, err := gzip.NewReader(f)
			if err != nil {
				t.Fatal(err)
			}
			defer gz.Close()
			tr := tar.NewReader(gz)
			foundExe, foundLibrary, foundLicense := false, false, false
			if strings.HasPrefix(target, "darwin-") {
				exe = filepath.ToSlash(filepath.Join(filepath.Base(o.source), exe))
			}
			for {
				h, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if h.Name == exe {
					foundExe = true
					if h.Mode&0111 != 0111 {
						t.Fatal("cross-built executable lost POSIX permissions", h.Mode)
					}
				}
				foundLibrary = foundLibrary || strings.Contains(h.Name, "ghostty") && !strings.Contains(h.Name, "LICENSE")
				foundLicense = foundLicense || strings.HasSuffix(h.Name, "licenses/Mayoi-LICENSE.txt")
			}
			if !foundExe || !foundLibrary || !foundLicense {
				t.Fatal("archive omitted executable, native library or license")
			}
			if err := publish(o, key); err == nil {
				t.Fatal("existing release overwritten")
			}
		})
	}
}

func TestReleaseRejectsMismatchedBuildOrKeyBeforeWriting(t *testing.T) {
	for _, bad := range []string{"key", "version", "output-in-source", "missing-license", "insecure-url"} {
		t.Run(bad, func(t *testing.T) {
			o, key, _ := releaseFixture(t, "windows-amd64")
			switch bad {
			case "key":
				_, priv, _ := ed25519.GenerateKey(nil)
				key = base64.StdEncoding.EncodeToString(priv)
			case "version":
				o.version = "0.43.0"
			case "output-in-source":
				o.output = filepath.Join(o.source, "nested")
			case "missing-license":
				if err := os.Remove(filepath.Join(o.source, "LICENSE.txt")); err != nil {
					t.Fatal(err)
				}
			case "insecure-url":
				o.archiveURL = "http://example.com/mana.tar.gz"
			}
			if err := publish(o, key); err == nil {
				t.Fatal("invalid release accepted", bad)
			}
			if _, err := os.Stat(o.output); !os.IsNotExist(err) {
				t.Fatal("invalid release wrote output", err)
			}
		})
	}
}
