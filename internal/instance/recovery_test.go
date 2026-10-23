// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package instance

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEndpointPublicationFailureReleasesOwnerWithoutChangingPeer(t *testing.T) {
	peerRoot := t.TempDir()
	peer, _, err := Acquire(peerRoot, Request{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(peer.Close)
	peerBefore, err := os.ReadFile(filepath.Join(peerRoot, "launch.json"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	profiles := filepath.Join(root, "agents.json")
	if err := os.WriteFile(profiles, []byte("keep original profiles"), 0600); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(root, "launch.json")
	if err := os.Mkdir(blocker, 0700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(blocker, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep blocker content"), 0600); err != nil {
		t.Fatal(err)
	}
	owner, forwarded, err := Acquire(root, Request{})
	if err == nil || forwarded || owner != nil {
		t.Fatal("failed publication exposed a state writer", forwarded, err)
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "keep blocker content" {
		t.Fatal("publication removed blocker", err)
	}
	if data, err := os.ReadFile(profiles); err != nil || string(data) != "keep original profiles" {
		t.Fatal("publication changed user state", err)
	}
	if files, err := filepath.Glob(filepath.Join(root, ".launch-*")); err != nil || len(files) != 0 {
		t.Fatal("failed publication left endpoint secrets", files, err)
	}
	if data, err := os.ReadFile(filepath.Join(peerRoot, "launch.json")); err != nil || string(data) != string(peerBefore) {
		t.Fatal("other owner's endpoint changed", err)
	}
	// Remove only this test's obstacle, then retry the same public operation.
	if err := os.Remove(keep); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	retry, forwarded, err := Acquire(root, Request{})
	if err != nil || forwarded || retry == nil {
		t.Fatal("failed startup retained its kernel lock", forwarded, err)
	}
	t.Cleanup(retry.Close)
	if _, forwarded, err := Acquire(peerRoot, Request{}); err != nil || !forwarded {
		t.Fatal("other owner stopped accepting launches", err)
	}
}

func TestInvalidLockObjectRemainsIntactAndCanBeRetried(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "launch.lock")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if owner, forwarded, err := Acquire(root, Request{}); err == nil || owner != nil || forwarded {
		t.Fatal("directory lock was accepted")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatal("invalid lock was replaced", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	owner, forwarded, err := Acquire(root, Request{})
	if err != nil || forwarded || owner == nil {
		t.Fatal("corrected lock could not recover", err)
	}
	owner.Close()
}
