// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestSignedFixtureRejectsTampering(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("signed fixture archive")
	digest := sha256.Sum256(data)
	m := map[string]any{"version": "0.42.1", "size": float64(len(data)), "signature": base64.StdEncoding.EncodeToString(ed25519.Sign(priv, digest[:]))}
	key := base64.StdEncoding.EncodeToString(pub)
	if err := verifyArchive(data, m, key); err != nil {
		t.Fatal(err)
	}
	if verifyArchive(append([]byte(nil), data[:len(data)-1]...), m, key) == nil {
		t.Fatal("truncated archive accepted")
	}
	if verifyArchive(data, m, base64.StdEncoding.EncodeToString(make([]byte, 32))) == nil {
		t.Fatal("wrong key accepted")
	}
	m["version"] = "0.42.0"
	if verifyArchive(data, m, key) == nil {
		t.Fatal("old version accepted")
	}
}

func TestDistributionCheckRejectsMissingExtraAndChangedFiles(t *testing.T) {
	source, target := t.TempDir(), filepath.Join(t.TempDir(), "bundle")
	text := []byte("runtime and license fixture")
	if err := os.WriteFile(filepath.Join(source, "LICENSE.txt"), text, 0644); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(source, target); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(text)
	expected := map[string]string{"LICENSE.txt": hex.EncodeToString(digest[:])}
	if err := verifyFiles(target, expected); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "extra"), text, 0644); err != nil {
		t.Fatal(err)
	}
	if verifyFiles(target, expected) == nil {
		t.Fatal("extra installed file accepted")
	}
	if err := os.Remove(filepath.Join(target, "extra")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "LICENSE.txt"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if verifyFiles(target, expected) == nil {
		t.Fatal("modified installed file accepted")
	}
	if err := os.Remove(filepath.Join(target, "LICENSE.txt")); err != nil {
		t.Fatal(err)
	}
	if verifyFiles(target, expected) == nil {
		t.Fatal("missing installed file accepted")
	}
	if err := verifyFiles(source, expected); err != nil {
		t.Fatal("source fixture changed:", err)
	}
}

func TestUpdateResultRequiresAllProtectionEvidence(t *testing.T) {
	r := map[string]any{"passed": true, "NativeWindow": true, "DirtyQuitBlocked": true, "CancelKeptBuffer": true, "SavedBeforeRelaunch": true, "LockReleasedBeforeRelaunch": true, "version": "0.42.1", "old_pid": float64(1), "new_pid": float64(2)}
	if err := verifyResult(r); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"passed", "NativeWindow", "DirtyQuitBlocked", "CancelKeptBuffer", "SavedBeforeRelaunch", "LockReleasedBeforeRelaunch", "version", "old_pid", "new_pid"} {
		old := r[key]
		delete(r, key)
		if verifyResult(r) == nil {
			t.Fatal("missing proof accepted:", key)
		}
		r[key] = old
	}
	r["new_pid"] = r["old_pid"]
	if verifyResult(r) == nil {
		t.Fatal("same process accepted")
	}
}
