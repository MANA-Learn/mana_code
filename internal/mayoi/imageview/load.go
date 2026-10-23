// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// readImage/decodeImage adapted from Mayoi cmd/mayoi/viewer.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA validates the workspace
// and pixel count before allocating a decoded bitmap.
package imageview

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
)

const MaxBytes = 32 << 20
const MaxPixels = 16_000_000

func IsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp":
		return true
	}
	return false
}

type Image struct {
	Bitmap        *ui.Bitmap
	Width, Height int
	Bytes         int
}

func Load(root, path string) (*Image, error) {
	actual, e := editor.ValidatePath(root, path)
	if e != nil {
		return nil, e
	}
	data, e := readImage(actual)
	if e != nil {
		return nil, e
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return nil, errors.New("image exceeds 8192 pixels per side or 16 megapixels")
	}
	bm, e := ui.DecodeBitmap(data)
	if e != nil {
		return nil, e
	}
	return &Image{bm, cfg.Width, cfg.Height, len(data)}, nil
}

func readImage(path string) ([]byte, error) {
	return ReadLimit(path, MaxBytes)
}

// ReadLimit shares the regular-file/nonblocking IO guard with project logos.
// Image viewers retain their existing limit; logos use the upstream 64 MiB.
func ReadLimit(path string, limit int64) ([]byte, error) {
	if limit <= 0 {
		return nil, errors.New("invalid image read limit")
	}
	if remote.Is(path) {
		return vfs.ReadFileLimit(path, limit)
	}
	f, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("image must be a regular file of at most %d MiB", limit>>20)
	}
	data, e := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("image exceeds %d MiB", limit>>20)
	}
	return data, e
}
