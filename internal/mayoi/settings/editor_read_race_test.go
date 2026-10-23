// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"mana/internal/mayoi/vfs"
)

func TestEditedReadsCoordinateWithAtomicEditorSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":12}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := &Settings{path: path}
	done := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-done:
					return
				default:
					s.edited()
				}
			}
		}()
	}
	defer func() { close(done); readers.Wait() }()
	for n := 0; n < 200; n++ {
		if _, err := vfs.WriteFile(path, []byte(fmt.Sprintf(`{"fontSize":%d}`, 12+n%8)), 0600); err != nil {
			t.Fatalf("atomic save %d while settings read: %v", n, err)
		}
	}
	p, ok := s.edited()
	if !ok || p.FontSize != 19 {
		t.Fatalf("final editor save not observed: %v %+v", ok, p)
	}
}
