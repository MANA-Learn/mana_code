package vfs

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestOwnedReadAllowsAtomicReplacementAndKeepsOriginalHandle(t *testing.T) {
	testOwnedReadReplacement(t, openLocalRead)
}

func TestOwnedNonblockingPreviewReadAllowsAtomicReplacement(t *testing.T) {
	testOwnedReadReplacement(t, OpenLocalReadNonblocking)
}

func testOwnedReadReplacement(t *testing.T, open func(string) (*localReadFile, error)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "文档.txt")
	if e := os.WriteFile(path, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	read, e := open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer read.Close()
	done := make(chan error, 1)
	go func() { _, e := WriteFile(path, []byte("new"), 0600); done <- e }()
	if runtime.GOOS == "windows" {
		select {
		case e := <-done:
			t.Fatal("write finished before owned read closed", e)
		case <-time.After(20 * time.Millisecond):
		}
	}
	old, e := io.ReadAll(read)
	if e != nil || string(old) != "old" {
		t.Fatal("open reader did not retain original bytes", string(old), e)
	}
	read.Close()
	select {
	case e = <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("save did not resume after read closed")
	}
	data, e := ReadFileLimit(path, 3)
	if e != nil || string(data) != "new" {
		t.Fatal("new path not replaced", string(data), e)
	}
	if _, e = ReadFileLimit(path, 2); e == nil {
		t.Fatal("read limit not enforced")
	}
}

func TestAtomicWriteCreatesNewPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.txt")
	if _, e := WriteFile(path, []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil || string(data) != "new" {
		t.Fatal(string(data), e)
	}
}
