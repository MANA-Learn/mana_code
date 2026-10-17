package vfs

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCreateExclusivePreservesExistingContent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nested", "file.txt")
	var wg sync.WaitGroup
	results := make(chan error, 16)
	for range 16 {
		wg.Go(func() { results <- Create(p) })
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("%d creators succeeded; want one", successes)
	}
	if e := os.WriteFile(p, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if Create(p) == nil {
		t.Fatal("existing file accepted")
	}
	if data, _ := os.ReadFile(p); string(data) != "keep" {
		t.Fatal("existing content overwritten")
	}
}
