// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package lexers

import (
	"bytes"

	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
)

func TestPartialCloseDoesNotShareLiveResourceReaders(t *testing.T) {
	paths, err := fs.Glob(compressed, "embedded/*.xml.gz")
	if err != nil || len(paths) != 279 {
		t.Fatal("missing original resources", err)
	}
	for _, path := range paths {
		name := strings.TrimSuffix(path, ".gz")
		expected, err := fs.ReadFile(embedded, name)
		if err != nil {
			t.Fatal(err)
		}
		a, err := embedded.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		b, err := embedded.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		prefix := make([]byte, 17)
		if _, err = io.ReadFull(a, prefix); err != nil {
			t.Fatal(err)
		}
		if err = a.Close(); err != nil {
			t.Fatal(err)
		}
		// A second close must not release a reader currently used by another file.
		c, err := embedded.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		if err = a.Close(); err != nil {
			t.Fatal(err)
		}
		gotB, err := io.ReadAll(b)
		if err != nil {
			t.Fatal(err)
		}
		gotC, err := io.ReadAll(c)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(expected, gotB) || !bytes.Equal(expected, gotC) {
			t.Fatalf("live streams contaminated: %s", name)
		}
		if err = b.Close(); err != nil {
			t.Fatal(err)
		}
		if err = c.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentResourceReadsRemainIndependent(t *testing.T) {
	paths, _ := fs.Glob(compressed, "embedded/*.xml.gz")
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Go(func() {
			for i := worker; i < len(paths); i += 8 {
				name := strings.TrimSuffix(paths[i], ".gz")
				a, err := fs.ReadFile(embedded, name)
				if err != nil {
					t.Error(err)
					return
				}
				b, err := fs.ReadFile(embedded, name)
				if err != nil {
					t.Error(err)
					return
				}
				if !bytes.Equal(a, b) {
					t.Errorf("concurrent mismatch: %s", name)
				}
			}
		})
	}
	wg.Wait()
}
