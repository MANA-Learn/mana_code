package remote

import "testing"

func TestWithinKeepsPOSIXCaseAndHostBoundariesOnEveryClient(t *testing.T) {
	root := Path("host", "/repo/Foo")
	for _, test := range []struct {
		path string
		want bool
	}{
		{root, true}, {Path("host", "/repo/Foo/code.txt"), true},
		{Path("host", "/repo/foo/code.txt"), false}, {Path("other", "/repo/Foo/code.txt"), false},
		{Path("host", "/repo/Foo-more/code.txt"), false}, {Path("host", "/repo/Foo/../outside.txt"), false},
	} {
		if got := Within(root, test.path); got != test.want {
			t.Fatalf("Within(%q,%q)=%v", root, test.path, got)
		}
	}
	if !Within(Path("host", "/"), Path("host", "/repo/file")) {
		t.Fatal("host root did not include child")
	}
}
