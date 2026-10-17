package workspace

import (
	"strings"
	"sync"
	"testing"
)

func TestConcurrentLayerReadersAndRollbackKeepSessionBoundaries(t *testing.T) {
	store, root := fixture(t)
	a, e := store.Create(root, "A")
	if e != nil {
		t.Fatal(e)
	}
	b, e := store.Create(root, "B")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "change A\n")
	put(t, b.Dir, "hello.txt", "change B\n")
	p, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	start := make(chan struct{})
	errs := make(chan error, 8)
	var wg sync.WaitGroup
	for _, s := range []*Session{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 3 {
				raw, layers, _, e := store.ReadLayers(s)
				if e != nil {
					errs <- e
					return
				}
				if s == b {
					if !strings.Contains(raw, "change B") || strings.Contains(raw, "change A") {
						t.Error("other session diff changed during rollback")
					}
					found := false
					for _, f := range layers[SessionView] {
						if f.Path == "hello.txt" && f.New == "change B\n" {
							found = true
						}
					}
					if !found {
						t.Error("other session layer changed")
					}
				}
			}
		}()
	}
	wg.Add(1)
	go func() { defer wg.Done(); <-start; errs <- store.Apply(a, p) }()
	close(start)
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	if diff, e := store.ReadDiff(a); e != nil || diff != "No changes in this session." {
		t.Fatal("rollback did not complete", diff, e)
	}
}
