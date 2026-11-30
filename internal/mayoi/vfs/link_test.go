// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package vfs_test

import (
	"context"
	"errors"
	"fmt"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveLeafUnderSSHValidatesParentsAndMetadata(t *testing.T) {
	h := sshtest.Start(t)
	host, base, _ := remote.Split(h.Dir)
	dir := remote.Path(host, path.Join(base, "nested folder"))
	if err := vfs.MkdirAll(dir); err != nil {
		t.Fatal(err)
	}
	leaf := remote.Path(host, path.Join(base, "nested folder", "leaf [1]"))
	if got, err := vfs.ResolveLeafUnder(h.Dir, leaf); err != nil || got != leaf {
		t.Fatal(got, err)
	}
	for _, p := range []string{h.Dir, remote.Path(host, path.Join(base, ".git", "config")), remote.Path(host, path.Join(base, "nested folder", ".GIT", "config")), remote.Path(host, path.Join(base, "..", "outside")), remote.Path("another-host", path.Join(base, "file"))} {
		if _, err := vfs.ResolveLeafUnder(h.Dir, p); err == nil {
			t.Fatal("unsafe entry accepted", p)
		}
	}
	if !h.Conn.Connected() {
		t.Fatal("validation disconnected shared host")
	}
}

func TestReadlinkSSHRealLinkPreservesTrailingNewline(t *testing.T) {
	h := sshtest.Start(t)
	host, base, _ := remote.Split(h.Dir)
	if out, err := h.Conn.Run(nil, `test -d "$1"`, base); err != nil {
		t.Fatalf("remote fixture directory unavailable: %v: %s", err, out)
	}
	for i, target := range []string{"../missing target", "../missing target \n", "../missing target \n\n", "../控制 target\t "} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			file := path.Join(base, fmt.Sprintf("link [%d]", i))
			if out, err := h.Conn.Run(nil, `ln -s "$1" "$2" && test -L "$2"`, target, file); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("Windows Git Bash cannot create this true POSIX symlink: %v: %s", err, out)
				}
				t.Fatalf("create POSIX symlink: %v: %s", err, out)
			}
			p := remote.Path(host, file)
			if _, err := vfs.ResolveUnder(h.Dir, p, true); err == nil {
				t.Fatal("normal IO accepted final link")
			}
			if _, err := vfs.ResolveLeafUnder(h.Dir, p); err != nil {
				t.Fatal("opaque leaf refused", err)
			}
			got, err := vfs.ReadlinkContext(context.Background(), p)
			if err != nil || got != target {
				t.Fatalf("target bytes: %q want %q: %v", got, target, err)
			}
			child := remote.Path(host, path.Join(file, "child"))
			if _, err := vfs.ResolveLeafUnder(h.Dir, child); err == nil {
				t.Fatal("symlink parent accepted")
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := vfs.ReadlinkContext(ctx, p); !errors.Is(err, context.Canceled) {
				t.Fatal("remote cancellation ignored", err)
			}
		})
	}
	if !h.Conn.Connected() {
		t.Fatal("metadata read disconnected shared host")
	}
}

func TestReadlinkContextCanceledBeforeIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := vfs.ReadlinkContext(ctx, filepath.Join(t.TempDir(), "missing")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestReadlinkPreservesOpaqueExternalTarget(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(outside, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("real symlink creation unavailable: %v", err)
	}
	got, err := vfs.Readlink(link)
	if err != nil || got != outside {
		t.Fatal(got, err)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "unchanged" {
		t.Fatal("target changed", err)
	}
}
