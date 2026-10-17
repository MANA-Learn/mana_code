// Copyright (c) 2026 MANA Code contributors
// SPDX-License-Identifier: MIT
package vfs

import (
	"os"
	"sync"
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
	lock := localPathLock(path)
	if lock != nil {
		lock.RLock()
	}
	file, err := os.Open(path)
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
