// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package lexers

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
	"time"
)

// compressedFS keeps every upstream XML byte and exposes its original name.
// Rules are inflated as Chroma reads them; no complete rules cache is retained.
type compressedFS struct{ data embed.FS }

// XML registration reads just the config then closes the stream. Reuse the
// inflater workspace without retaining expanded rules or sharing live readers.
var gzipReaders = sync.Pool{New: func() any { return new(gzip.Reader) }}

func (f compressedFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) || !strings.HasSuffix(name, ".xml") {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	data, err := f.data.ReadFile(name + ".gz")
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	if len(data) < 18 {
		return nil, fmt.Errorf("%s: truncated gzip resource", name)
	}
	reader := gzipReaders.Get().(*gzip.Reader)
	err = reader.Reset(bytes.NewReader(data))
	if err != nil {
		gzipReaders.Put(reader)
		return nil, err
	}
	return &compressedFile{reader: reader, info: compressedInfo{name: path.Base(name), size: int64(binary.LittleEndian.Uint32(data[len(data)-4:]))}}, nil
}

type compressedFile struct {
	reader *gzip.Reader
	info   compressedInfo
}

func (f *compressedFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *compressedFile) Read(p []byte) (int, error) {
	if f.reader == nil {
		return 0, fs.ErrClosed
	}
	return f.reader.Read(p)
}
func (f *compressedFile) Close() error {
	reader := f.reader
	if reader == nil {
		return nil
	}
	f.reader = nil
	err := reader.Close()
	gzipReaders.Put(reader)
	return err
}

type compressedInfo struct {
	name string
	size int64
}

func (i compressedInfo) Name() string       { return i.name }
func (i compressedInfo) Size() int64        { return i.size }
func (i compressedInfo) Mode() fs.FileMode  { return 0444 }
func (i compressedInfo) ModTime() time.Time { return time.Time{} }
func (i compressedInfo) IsDir() bool        { return false }
func (i compressedInfo) Sys() any           { return nil }
