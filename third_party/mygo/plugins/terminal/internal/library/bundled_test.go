//go:build mana_bundled

package library

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBundledMissingLibraryNeverDownloads(t *testing.T) {
	t.Setenv("MYGO_GHOSTTY_VT", "")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("must not fetch"))
	}))
	defer server.Close()
	name := "mana-missing-" + filepath.Base(t.TempDir()) + ".native"
	manifest := []byte(fmt.Sprintf(`{"libraries":[{"name":"libghostty-vt","files":{%q:{"name":%q,"url":%q,"sha256":"%s"}}}]}`, runtime.GOOS+"-"+runtime.GOARCH, name, server.URL, strings.Repeat("0", 64)))
	path, e := Find(manifest)
	if path != "" || e == nil || !strings.Contains(e.Error(), "MANA Code distribution") {
		t.Fatal("missing bundled library should have an actionable error", path, e)
	}
	if requests.Load() != 0 {
		t.Fatal("release attempted an implicit native download")
	}
	custom := filepath.Join(t.TempDir(), "custom.native")
	if e := os.WriteFile(custom, []byte("explicit override"), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("MYGO_GHOSTTY_VT", custom)
	if path, e := Find(manifest); e != nil || path != custom {
		t.Fatal("explicit library override lost", path, e)
	}
}
