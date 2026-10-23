// Copyright (c) 2026 MANA Code contributors
// SPDX-License-Identifier: MIT
package vfs

import (
	"os"
	"sync"
	"syscall"
)

type localReadFile struct {
	*os.File
	once    sync.Once
	release func()
	err     error
}

func (f *localReadFile) Close() error {
	f.once.Do(func() {
		f.err = f.File.Close()
		if f.release != nil {
			f.release()
		}
	})
	return f.err
}

func openLocalRead(path string) (*localReadFile, error) {
	return openLocalReadFlags(path, os.O_RDONLY)
}

// OpenLocalReadNonblocking coordinates a guarded regular-file preview with
// editor-owned writes on Windows, while preserving nonblocking FIFO checks.
// Callers validate scope/type/identity and must close the returned reader.
func OpenLocalReadNonblocking(path string) (*localReadFile, error) {
	return openLocalReadFlags(path, os.O_RDONLY|syscall.O_NONBLOCK)
}

func openLocalReadFlags(path string, flags int) (*localReadFile, error) {
	lock := localPathLock(path)
	if lock != nil {
		lock.RLock()
	}
	file, err := os.OpenFile(path, flags, 0)
	if err != nil {
		if lock != nil {
			lock.RUnlock()
		}
		return nil, err
	}
	read := &localReadFile{File: file}
	if lock != nil {
		read.release = lock.RUnlock
	}
	return read, nil
}
