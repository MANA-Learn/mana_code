package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchOptionsBuffersAndLimits(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	write := func(name, text string) {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0755)
		if e := os.WriteFile(p, []byte(text), 0644); e != nil {
			t.Fatal(e)
		}
	}
	write("src/日本.go", "你好 Needle needle\r\nneedlework\r\n")
	write("src/skip_test.go", "needle")
	write("node_modules/a.js", "needle")
	write("binary", "Needle\x00")
	write("large", "Needle"+strings.Repeat("x", maxSearchBytes+1))
	r, e := Run(context.Background(), root, Options{Query: "needle", Include: "*.go", Exclude: "*_test.go", WholeWord: true}, nil)
	if e != nil || r.Count != 2 || len(r.Files) != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	m := r.Files[0].Matches[0]
	if m.Line != 0 || m.Col != 3 || m.Pre != "你好 " {
		t.Fatalf("Unicode position %+v", m)
	}
	r, e = Run(context.Background(), root, Options{Query: "Needle", MatchCase: true}, map[string]string{"src/日本.go": "buffer Needle\n"})
	if e != nil || r.Count != 1 || r.Files[0].Matches[0].Pre != "buffer " {
		t.Fatalf("buffer results %+v %v", r, e)
	}
	if _, e = Run(context.Background(), root, Options{Query: "[", Regex: true}, nil); e == nil {
		t.Fatal("invalid regex accepted")
	}
	write("many", strings.Repeat("needle ", MaxMatches+4))
	r, e = Run(context.Background(), root, Options{Query: "needle", Include: "many"}, nil)
	if e != nil || !r.Limited || r.Count != MaxMatches {
		t.Fatalf("limit %+v %v", r, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = Run(ctx, root, Options{Query: "needle"}, nil); e != context.Canceled {
		t.Fatal("cancel ignored")
	}
}
func TestSymlinkDoesNotSearchOutsideWorkspace(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	os.WriteFile(outside, []byte("needle"), 0644)
	if e := os.Symlink(outside, filepath.Join(root, "link")); e != nil {
		t.Skip("symlinks unavailable")
	}
	r, e := Run(context.Background(), root, Options{Query: "needle"}, nil)
	if e != nil || r.Count != 0 {
		t.Fatalf("outside file searched: %+v %v", r, e)
	}
}
