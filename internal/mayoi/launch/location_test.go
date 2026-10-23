package launch

import (
	"path/filepath"
	"testing"
)

func TestExplicitGotoLocationAndOrdinaryColonNames(t *testing.T) {
	root := t.TempDir()
	for _, c := range []struct {
		arg          string
		line, column int
	}{{"file.go:12:7", 12, 7}, {"file.go:3", 3, 1}, {"a:2:3", 2, 3}, {"file.go", 1, 1}, {filepath.Join(root, "file.go") + ":4:2", 4, 2}} {
		path, line, column, err := Location(c.arg, root)
		if err != nil || !filepath.IsAbs(path) || line != c.line || column != c.column {
			t.Fatal("goto", c.arg, path, line, column, err)
		}
	}
	for _, arg := range []string{"", "file.go:0", "file.go:2:-1", "file.go:abc", "file.go:2:0"} {
		if _, _, _, err := Location(arg, root); err == nil {
			t.Fatal("invalid goto accepted", arg)
		}
	}
	got := ArgPaths([]string{"literal:3"}, root)
	if len(got) != 1 || got[0] != filepath.Join(root, "literal:3") {
		t.Fatal("ordinary filename interpreted as location")
	}
}
