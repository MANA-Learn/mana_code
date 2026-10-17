package workspace

import (
	"mana/internal/mayoi/review"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func request(t *testing.T, s *Store, v *Session, view, action string, h int) HunkRequest {
	t.Helper()
	_, layers, _, e := s.ReadLayers(v)
	if e != nil {
		t.Fatal(e)
	}
	m := review.Build(layers[view], true, nil)
	for _, f := range m.Files {
		if f.Path == "hello.txt" {
			if h >= len(f.Hunks) {
				t.Fatalf("missing hunk %d: %+v", h, f)
			}
			return HunkRequest{SessionID: v.ID, View: view, Path: f.Path, Action: action, Old: f.Old, New: f.New, Hunk: f.Hunks[h]}
		}
	}
	t.Fatalf("missing hello.txt in %s", view)
	return HunkRequest{}
}
func operate(t *testing.T, s *Store, v *Session, r HunkRequest) {
	t.Helper()
	p, e := s.PreviewHunk(v, r)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHunk(v, p); e != nil {
		t.Fatal(e)
	}
}
func hunkFixture(t *testing.T) (*Store, string, *Session, string, string) {
	t.Helper()
	s, root := fixture(t)
	old := "first\n" + strings.Repeat("context\n", 12) + "last\n"
	put(t, root, "hello.txt", old)
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "two hunks")
	v, e := s.Create(root, "hunks")
	if e != nil {
		t.Fatal(e)
	}
	newer := strings.ReplaceAll(strings.ReplaceAll(old, "first", "FIRST"), "last", "LAST")
	put(t, v.Dir, "hello.txt", newer)
	return s, root, v, old, newer
}
func TestHunkStageUnstageRevertIsolationAndUndo(t *testing.T) {
	s, root, v, old, newer := hunkFixture(t)
	other, e := s.Create(root, "other")
	if e != nil {
		t.Fatal(e)
	}
	source, _ := Capture(root)
	second, _ := Capture(other.Dir)
	_, _, key1, _ := s.ReadLayers(v)
	operate(t, s, v, request(t, s, v, UnstagedView, "Stage", 0))
	_, _, key2, _ := s.ReadLayers(v)
	if key1 == key2 {
		t.Fatal("stage-only layer change did not change refresh key")
	}
	partial := strings.ReplaceAll(old, "first", "FIRST")
	if got := string(gitOK(t, v.Dir, "show", ":hello.txt")); got != partial {
		t.Fatalf("index = %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.txt")); string(b) != newer {
		t.Fatal("stage wrote disk")
	}
	operate(t, s, v, request(t, s, v, UnstagedView, "Revert", 0))
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.txt")); string(b) != partial {
		t.Fatal("revert lost staged hunk")
	}
	undo, e := s.Preview(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Apply(v, undo); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.txt")); string(b) != newer {
		t.Fatal("undo did not recover hunk")
	}
	operate(t, s, v, request(t, s, v, StagedView, "Unstage", 0))
	if got := string(gitOK(t, v.Dir, "show", ":hello.txt")); got != old {
		t.Fatal("unstage changed wrong index")
	}
	if b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.txt")); string(b) != newer {
		t.Fatal("unstage wrote disk")
	}
	undo, e = s.Preview(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Apply(v, undo); e != nil {
		t.Fatal(e)
	}
	if got := string(gitOK(t, v.Dir, "show", ":hello.txt")); got != partial {
		t.Fatal("undo did not restore index")
	}
	now, _ := Capture(root)
	nowOther, _ := Capture(other.Dir)
	if digest(now) != digest(source) || digest(nowOther) != digest(second) {
		t.Fatal("source/other session changed")
	}
}
func TestHunkStaleAndForeignLockProtection(t *testing.T) {
	for _, change := range []string{"work", "index", "head", "lock", "request", "session", "branch"} {
		t.Run(change, func(t *testing.T) {
			s, _, v, _, newer := hunkFixture(t)
			r := request(t, s, v, UnstagedView, "Stage", 0)
			p, e := s.PreviewHunk(v, r)
			if e != nil {
				t.Fatal(e)
			}
			index := strings.TrimSpace(string(gitOK(t, v.Dir, "rev-parse", "--git-path", "index")))
			if !filepath.IsAbs(index) {
				index = filepath.Join(v.Dir, index)
			}
			switch change {
			case "work":
				put(t, v.Dir, "hello.txt", newer+"external\n")
			case "index":
				gitOK(t, v.Dir, "add", "hello.txt")
			case "head":
				gitOK(t, v.Dir, "commit", "--allow-empty", "-m", "external")
			case "lock":
				if e = os.WriteFile(index+".lock", []byte("foreign"), 0600); e != nil {
					t.Fatal(e)
				}
			case "request":
				p.Request.New = "forged"
			case "session":
				p.Request.SessionID = "another"
			case "branch":
				gitOK(t, v.Dir, "switch", "-c", "external")
			}
			if e = s.ApplyHunk(v, p); e == nil {
				t.Fatal("unsafe hunk accepted")
			}
			if change == "lock" {
				b, e := os.ReadFile(index + ".lock")
				if e != nil || string(b) != "foreign" {
					t.Fatal("foreign lock removed")
				}
				os.Remove(index + ".lock")
			}
			leftovers, _ := filepath.Glob(index + ".mana-*")
			if len(leftovers) != 0 {
				t.Fatal("alternate index leaked", leftovers)
			}
			if _, e = os.Stat(index + ".lock"); !os.IsNotExist(e) {
				t.Fatal("lock leaked")
			}
		})
	}
}
func TestHunkCRLFAndUnsupportedInputs(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		t.Run(fmtEnding(ending), func(t *testing.T) {
			s, root := fixture(t)
			old := "你好, first" + ending + strings.Repeat("context"+ending, 10) + "last" + ending
			put(t, root, "hello.txt", old)
			gitOK(t, root, "add", ".")
			gitOK(t, root, "commit", "-m", "endings")
			v, e := s.Create(root, "endings")
			if e != nil {
				t.Fatal(e)
			}
			newer := strings.ReplaceAll(strings.ReplaceAll(old, "first", "FIRST"), "last", "LAST")
			put(t, v.Dir, "hello.txt", newer)
			operate(t, s, v, request(t, s, v, UnstagedView, "Stage", 1))
			want := strings.ReplaceAll(old, "last", "LAST")
			if got := string(gitOK(t, v.Dir, "show", ":hello.txt")); got != want {
				t.Fatalf("endings changed: %q", got)
			}
			operate(t, s, v, request(t, s, v, UnstagedView, "Revert", 0))
			b, _ := os.ReadFile(filepath.Join(v.Dir, "hello.txt"))
			if string(b) != want {
				t.Fatal("revert changed endings")
			}
		})
	}
	for _, text := range []string{"FIRST\r\ncontext\nlast\n", "FIRST\nlast", "binary\x00\n"} {
		s, _, v, _, _ := hunkFixture(t)
		r := request(t, s, v, UnstagedView, "Stage", 0)
		put(t, v.Dir, "hello.txt", text)
		r.New = normalize([]byte(text))
		if _, e := s.PreviewHunk(v, r); e == nil {
			t.Fatal("unsupported input accepted")
		}
	}
}
func fmtEnding(s string) string {
	if s == "\r\n" {
		return "CRLF"
	}
	return "LF"
}
