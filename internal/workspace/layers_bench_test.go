package workspace

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Each iteration reads two real detached worktrees concurrently, as background
// agent monitors do. This measures the store read path, not native frame time.
func BenchmarkTwoSessionLayers(b *testing.B) {
	root := filepath.Join(b.TempDir(), "source")
	if e := os.Mkdir(root, 0755); e != nil {
		b.Fatal(e)
	}
	git := func(args ...string) {
		b.Helper()
		if _, e := Git(root, args...); e != nil {
			b.Fatal(e)
		}
	}
	git("init", "-b", "main")
	git("config", "user.name", "bench")
	git("config", "user.email", "bench@mana.local")
	git("config", "commit.gpgsign", "false")
	git("config", "core.hooksPath", filepath.Join(b.TempDir(), "no-hooks"))
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("baseline\n"), 0644); e != nil {
		b.Fatal(e)
	}
	git("add", ".")
	git("commit", "-m", "base")
	store, e := New(filepath.Join(b.TempDir(), "state"))
	if e != nil {
		b.Fatal(e)
	}
	first, e := store.Create(root, "first")
	if e != nil {
		b.Fatal(e)
	}
	second, e := store.Create(root, "second")
	if e != nil {
		b.Fatal(e)
	}
	for _, s := range []*Session{first, second} {
		if e := os.WriteFile(filepath.Join(s.Dir, "code.txt"), []byte("agent change\n"), 0644); e != nil {
			b.Fatal(e)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var wg sync.WaitGroup
		for _, s := range []*Session{first, second} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _, _, e := store.ReadLayers(s)
				if e != nil {
					b.Error(e)
				}
			}()
		}
		wg.Wait()
	}
}
