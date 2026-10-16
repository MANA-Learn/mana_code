// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Image reads adapted from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/viewer.go readImage/decodeImage. MANA adds workspace and pixel limits.
package markdown

import (
	"bytes"
	"errors"
	"github.com/egoist/mygo/ui"
	"image"
	"io"
	"mana/internal/mayoi/highlight"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const MaxBytes = 2 << 20

type Preview struct {
	blocks     []markdownBlock
	cache      markdownCache
	root, path string
	measure    float32
	measured   ui.Font
	list       ui.ListState
	scroll     ui.ScrollState
}

// Parse runs off the UI thread. Cached images and code are immutable after
// publication; each worker receives its own maps, following Mayoi's cache model.
func Parse(source, path, root string, previous *Preview, current func() bool) *Preview {
	p := &Preview{path: path, root: root}
	if previous != nil {
		p.cache = markdownCache{maps.Clone(previous.cache.images), maps.Clone(previous.cache.code)}
	}
	p.blocks = parseMarkdown([]byte(source), path, root, current, &p.cache)
	return p
}
func (p *Preview) KeepPosition(old *Preview) {
	if old != nil {
		p.list = old.list
		p.scroll = old.scroll
	}
}
func (p *Preview) Text() string {
	var b strings.Builder
	for _, block := range p.blocks {
		for _, r := range block.runs {
			b.WriteString(r.text)
		}
		for _, cell := range block.cells {
			for _, r := range cell {
				b.WriteString(r.text)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
func IsMarkdown(path string) bool {
	ext := filepath.Ext(path)
	return strings.EqualFold(ext, ".md") || strings.EqualFold(ext, ".markdown")
}

// Only current-workspace regular files can supply images or local links.
// HTTP links require a click; remote images and other URI schemes are inert.
func safeDestination(root, path, dest string) string {
	local := markdownPath(root, path, dest)
	if root == "" || local == "" {
		return ""
	}
	if remote.Is(root) {
		resolved, e := vfs.ResolveUnder(root, local, false)
		if e != nil {
			return ""
		}
		return resolved
	}
	base, e := filepath.EvalSymlinks(root)
	if e != nil {
		return ""
	}
	actual, e := filepath.EvalSymlinks(local)
	if e != nil {
		return ""
	}
	rel, e := filepath.Rel(base, actual)
	if e != nil || !filepath.IsLocal(rel) {
		return ""
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return ""
		}
	}
	info, e := os.Lstat(actual)
	if e != nil || !info.Mode().IsRegular() {
		return ""
	}
	return actual
}

// Adapted from Mayoi cmd/mayoi/viewer.go readImage/decodeImage at the fixed
// baseline recorded in core.go. Smaller limits bound preview memory; oversized
// images retain alt text rather than allocating a full image then downscaling.
func readImage(path string) ([]byte, error) {
	if remote.Is(path) {
		return vfs.ReadFileLimit(path, 8<<20)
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
	if !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil, errors.New("preview image is not a small regular file")
	}
	data, e := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	if len(data) > 8<<20 {
		return nil, errors.New("preview image exceeds 8 MiB")
	}
	return data, e
}
func decodeImage(path string) (*ui.Bitmap, int, int, int64, error) {
	data, e := readImage(path)
	if e != nil {
		return nil, 0, 0, 0, e
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil {
		return nil, 0, 0, 0, e
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 4_000_000 {
		return nil, 0, 0, 0, errors.New("preview image exceeds pixel limit")
	}
	bm, e := ui.DecodeBitmap(data)
	return bm, cfg.Width, cfg.Height, int64(len(data)), e
}

type palette struct {
	mono                                                                                bool
	text, muted, accent, editor, chrome, border, guideNow, fill, fillText, surfaceHover ui.Color
	syntax                                                                              map[highlight.Kind]ui.Color
}
type style struct {
	FontSize, LineHeight float32
	FontFamily           string
	FontWeight           int
	FontFeatures         []string
}
type renderer struct {
	pal      palette
	settings style
	open     func(string)
}

func (p *Preview) View(c *ui.Context, open func(string)) {
	r := renderer{open: open, settings: style{FontSize: 13, LineHeight: 1.6, FontFamily: "monospace", FontWeight: 400}, pal: palette{
		text: ui.Hex("#d9e2ef"), muted: ui.Hex("#8795aa"), accent: ui.Hex("#8fdfc4"), editor: ui.Hex("#111923"), chrome: ui.Hex("#171e29"), border: ui.Hex("#334052"), guideNow: ui.Hex("#42556b"), fill: ui.Hex("#8fdfc4"), fillText: ui.Hex("#111923"), surfaceHover: ui.Hex("#273143"),
		syntax: map[highlight.Kind]ui.Color{highlight.Keyword: ui.Hex("#bb9af7"), highlight.Type: ui.Hex("#bb9af7"), highlight.String: ui.Hex("#9ece6a"), highlight.Comment: ui.Hex("#73849a"), highlight.Number: ui.Hex("#e0af68"), highlight.Function: ui.Hex("#7aa2f7")},
	}}
	r.markdownView(c, p, filepath.Base(p.path))
}
