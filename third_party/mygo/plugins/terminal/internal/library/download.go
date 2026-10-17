//go:build !mana_bundled

// Copyright remains with MyGo; extracted unchanged from library.go.
package library

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"

	fetch "github.com/egoist/mygo/internal/download"
)

// download downloads f to path, checking its SHA-256, once among the
// processes that need it at the same time.
func download(f nativeFile, path string) error {
	if f.URL == "" || f.SHA256 == "" {
		return fmt.Errorf("terminal: no download of %s for %s/%s", f.Name, runtime.GOOS, runtime.GOARCH)
	}
	log.Printf("terminal: downloading %s into %s", f.URL, filepath.Dir(path))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := fetch.Cached(ctx, fetch.File{URL: f.URL, SHA256: f.SHA256}, path); err != nil {
		return fmt.Errorf("terminal: downloading %s: %w", f.Name, err)
	}
	return nil
}
