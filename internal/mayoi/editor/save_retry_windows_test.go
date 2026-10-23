// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"mana/internal/testfs"
)

func TestSaveWindowsTransientReadLockAndExternalChange(t *testing.T) {
	for _, changed := range []bool{false, true} {
		t.Run(map[bool]string{false: "same-content", true: "external-change"}[changed], func(t *testing.T) {
			d := fixture(t, "original\n")
			d.SetText("my edit\n")
			r, err := d.PrepareSave()
			if err != nil {
				t.Fatal(err)
			}
			name, err := windows.UTF16PtrFromString(d.Path())
			if err != nil {
				t.Fatal(err)
			}
			h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal(err)
			}
			closed := false
			defer func() {
				if !closed {
					windows.CloseHandle(h)
				}
			}()
			result := make(chan error, 1)
			go func() { result <- WriteSave(r) }()
			select {
			case err := <-result:
				t.Fatalf("save did not allow transient lock to release: %v", err)
			case <-time.After(60 * time.Millisecond):
			}
			if changed {
				if err := os.WriteFile(d.Path(), []byte("external kept\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			windows.CloseHandle(h)
			closed = true
			select {
			case err = <-result:
			case <-time.After(3 * time.Second):
				t.Fatal("save did not finish")
			}
			data, readErr := os.ReadFile(d.Path())
			if readErr != nil {
				t.Fatal(readErr)
			}
			if changed {
				if err == nil || !strings.Contains(err.Error(), "changed") || string(data) != "external kept\n" {
					t.Fatalf("external change overwritten: %q %v", data, err)
				}
			} else {
				if err != nil || string(data) != "my edit\n" {
					t.Fatalf("transient save failed: %q %v", data, err)
				}
			}
		})
	}
}

func TestSaveWindowsPersistentReadLockPreservesOriginal(t *testing.T) {
	d := fixture(t, "original\n")
	d.SetText("my edit\n")
	r, err := d.PrepareSave()
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(d.Path())
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	if err := WriteSave(r); err == nil {
		t.Fatal("persistent external lock bypassed")
	}
	data, err := os.ReadFile(d.Path())
	if err != nil || string(data) != "original\n" || !d.Dirty() {
		t.Fatalf("failed save lost original or draft: %q %v", data, err)
	}
}

func TestSaveWindowsRetryRejectsRetargetedAliasWithSameBytes(t *testing.T) {
	base := t.TempDir()
	first, peer := filepath.Join(base, "first"), filepath.Join(base, "peer")
	for _, dir := range []string{first, peer} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("same baseline\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(base, "alias")
	testfs.Junction(t, alias, first)
	d, err := Open(alias, filepath.Join(alias, "file.txt"), func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.SetText("private edit\n")
	r, err := d.PrepareSave()
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(filepath.Join(first, "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if !closed {
			windows.CloseHandle(h)
		}
	}()
	result := make(chan error, 1)
	go func() { result <- WriteSave(r) }()
	select {
	case err := <-result:
		t.Fatalf("save did not reach retry: %v", err)
	case <-time.After(60 * time.Millisecond):
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	testfs.Junction(t, alias, peer)
	windows.CloseHandle(h)
	closed = true
	select {
	case err = <-result:
	case <-time.After(3 * time.Second):
		t.Fatal("retargeted save did not finish")
	}
	if err == nil {
		t.Fatal("retry followed alias into peer")
	}
	for _, dir := range []string{first, peer} {
		data, e := os.ReadFile(filepath.Join(dir, "file.txt"))
		if e != nil || string(data) != "same baseline\n" {
			t.Fatalf("scope changed: %q %v", data, e)
		}
	}
	if !d.Dirty() || d.Text() != "private edit\n" {
		t.Fatal("retry lost draft")
	}
}
