//go:build windows

package vfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestExternalReadWithoutDeleteSharingStillRefusesReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "locked.txt")
	if e := os.WriteFile(path, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	name, e := windows.UTF16PtrFromString(path)
	if e != nil {
		t.Fatal(e)
	}
	handle, e := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(handle)
	if _, e = WriteFile(path, []byte("refuse"), 0600); e == nil {
		t.Fatal("external lock was bypassed")
	}
	data, e := os.ReadFile(path)
	if e != nil || string(data) != "keep" {
		t.Fatal("failed replacement changed original", e, string(data))
	}
}

func TestWindowsOwnedReadAndReplaceLongUnicodePath(t *testing.T) {
	dir := t.TempDir()
	for range 8 {
		dir = filepath.Join(dir, strings.Repeat("目录", 12))
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "长文件.txt")
	if e := os.WriteFile(path, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	read, e := openLocalRead(path)
	if e != nil {
		t.Fatal(e)
	}
	defer read.Close()
	read.Close()
	if _, e = WriteFile(path, []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	data, e := ReadFile(path)
	if e != nil || string(data) != "new" {
		t.Fatal(string(data), e)
	}
}

func TestWindowsDeleteThenRestoreWhileOldReaderOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restore.txt")
	if e := os.WriteFile(path, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	read, e := openLocalRead(path)
	if e != nil {
		t.Fatal(e)
	}
	defer read.Close()
	done := make(chan error, 1)
	go func() {
		if e := RemoveFile(path); e != nil {
			done <- e
			return
		}
		_, e := WriteFile(path, []byte("restored"), 0600)
		done <- e
	}()
	read.Close()
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil || string(data) != "restored" {
		t.Fatal(string(data), e)
	}
}
