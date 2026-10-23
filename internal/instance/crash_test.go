// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package instance

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A separate process is essential here: Close() would release the lock and
// remove the endpoint normally, hiding failures specific to an abrupt exit.
func TestAbnormalOwnerExitReleasesKernelLockAndPreservesPeer(t *testing.T) {
	const childRoot = "MANA_TEST_CRASH_OWNER_ROOT"
	if root := os.Getenv(childRoot); root != "" {
		owner, forwarded, err := Acquire(root, Request{})
		if err != nil || forwarded || owner == nil {
			fmt.Fprintln(os.Stderr, "child acquire", forwarded, err)
			os.Exit(2)
		}
		fmt.Println("MANA crash owner ready")
		// The parent kills this process. No defer or orderly Close is involved.
		for {
			time.Sleep(time.Second)
		}
	}
	root := filepath.Join(t.TempDir(), "MANA crash state")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(root, "sessions.json")
	want := []byte("existing session data must survive\n")
	if err := os.WriteFile(sentinel, want, 0600); err != nil {
		t.Fatal(err)
	}
	peerRoot := t.TempDir()
	peer, forwarded, err := Acquire(peerRoot, Request{})
	if err != nil || forwarded || peer == nil {
		t.Fatal("peer", forwarded, err)
	}
	defer peer.Close()
	peerEndpoint, err := os.ReadFile(filepath.Join(peerRoot, "launch.json"))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAbnormalOwnerExitReleasesKernelLockAndPreservesPeer$", "-test.timeout=30s")
	cmd.Env = append(os.Environ(), childRoot+"="+root)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	t.Cleanup(func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	ready := make(chan string, 1)
	go func() { line, _ := bufio.NewReader(stdout).ReadString('\n'); ready <- line }()
	select {
	case line := <-ready:
		if line != "MANA crash owner ready\n" {
			t.Fatalf("child did not acquire state: %q", line)
		}
	case <-ctx.Done():
		t.Fatal("child readiness timeout")
	}
	oldEndpoint, err := os.ReadFile(filepath.Join(root, "launch.json"))
	if err != nil {
		t.Fatal(err)
	}
	owner, forwarded, err := Acquire(root, Request{})
	if err != nil || !forwarded || owner != nil {
		t.Fatal("live owner lock was bypassed", forwarded, err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	waited = true
	if err == nil {
		t.Fatal("expected forced process exit")
	}
	// A real crash leaves a stale endpoint. Its presence never authorizes a
	// competing writer; the OS lock alone permits the subsequent acquisition.
	stale, err := os.ReadFile(filepath.Join(root, "launch.json"))
	if err != nil || !bytes.Equal(stale, oldEndpoint) {
		t.Fatal("endpoint was cleaned by an orderly exit", err)
	}
	owner, forwarded, err = Acquire(root, Request{})
	if err != nil || forwarded || owner == nil {
		t.Fatal("reacquire after crash", forwarded, err)
	}
	defer owner.Close()
	current, err := os.ReadFile(filepath.Join(root, "launch.json"))
	if err != nil || bytes.Equal(current, oldEndpoint) {
		t.Fatal("stale endpoint reused", err)
	}
	data, err := os.ReadFile(sentinel)
	if err != nil || !bytes.Equal(data, want) {
		t.Fatal("session data changed", err)
	}
	data, err = os.ReadFile(filepath.Join(peerRoot, "launch.json"))
	if err != nil || !bytes.Equal(data, peerEndpoint) {
		t.Fatal("peer endpoint changed", err)
	}
	_, forwarded, err = Acquire(peerRoot, Request{Paths: []string{sentinel}})
	if err != nil || !forwarded {
		t.Fatal("peer forwarding lost", forwarded, err)
	}
	select {
	case request := <-peer.Requests:
		if len(request.Paths) != 1 || request.Paths[0] != sentinel {
			t.Fatal("peer request changed", request)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("peer stopped accepting launches")
	}
}
