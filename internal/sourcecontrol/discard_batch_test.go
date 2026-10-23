package sourcecontrol

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
)

func TestSourceDiscardBatchMixedUndoRedoAndIndexPreservation(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("index\x00\xff"))
	run(t, r.Root, "add", "a.txt")
	write(t, r.Root, "a.txt", []byte("working\x00\xfe"))
	write(t, r.Root, "new.txt", []byte("untracked\x00\xfd"))
	write(t, r.Root, "other.txt", []byte("keep"))
	before, err := readIndex(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := m.PreviewDiscardBatch(r, r.Root, []string{r.Abs("new.txt"), r.Abs("a.txt"), r.Abs("a.txt")})
	if err != nil {
		t.Fatal(err)
	}
	if p.Count() != 2 {
		t.Fatal("paths not deduplicated")
	}
	trashed := 0
	trash := func(path string) error { trashed++; return os.Remove(path) }
	if _, err = m.DiscardBatch(r, p, trash); err != nil {
		t.Fatal(err)
	}
	check := func(name string, want []byte) {
		t.Helper()
		data, e := os.ReadFile(r.Abs(name))
		if e != nil || !bytes.Equal(data, want) {
			t.Fatal(name, data, e)
		}
	}
	check("a.txt", []byte("index\x00\xff"))
	if _, err = os.Stat(r.Abs("new.txt")); !errors.Is(err, os.ErrNotExist) || trashed != 1 {
		t.Fatal("Trash not used", err, trashed)
	}
	if _, err = m.UndoDiscard(r, r.Root, trash); err != nil {
		t.Fatal(err)
	}
	check("a.txt", []byte("working\x00\xfe"))
	check("new.txt", []byte("untracked\x00\xfd"))
	if _, err = m.UndoDiscard(r, r.Root, trash); err != nil {
		t.Fatal(err)
	}
	if trashed != 2 {
		t.Fatal("redo did not use Trash")
	}
	check("other.txt", []byte("keep"))
	after, err := readIndex(filepath.Join(r.Dir, "index"))
	if err != nil || !bytes.Equal(before.Data, after.Data) {
		t.Fatal("batch changed real index", err)
	}
}

func TestSourceDiscardBatchStaleAndTrashFailure(t *testing.T) {
	for _, kind := range []string{"stale", "checkpoint", "rollback", "concurrent"} {
		t.Run(kind, func(t *testing.T) {
			m, r := fixture(t, true)
			write(t, r.Root, "a.txt", []byte("working\n"))
			write(t, r.Root, "z.txt", []byte("new\n"))
			p, err := m.PreviewDiscardBatch(r, r.Root, []string{r.Abs("a.txt"), r.Abs("z.txt")})
			if err != nil {
				t.Fatal(err)
			}
			if kind == "stale" {
				write(t, r.Root, "z.txt", []byte("later\n"))
			}
			if kind == "checkpoint" {
				blocked := filepath.Join(t.TempDir(), "file")
				if err = os.WriteFile(blocked, []byte("x"), 0600); err != nil {
					t.Fatal(err)
				}
				m.Dir = blocked
			}
			trash := func(path string) error {
				if kind == "concurrent" {
					write(t, r.Root, "a.txt", []byte("external edit\n"))
				}
				return errors.New("Trash unavailable")
			}
			record, err := m.DiscardBatch(r, p, trash)
			if err == nil {
				t.Fatal("expected refusal")
			}
			data, e := os.ReadFile(r.Abs("a.txt"))
			want := "working\n"
			if kind == "concurrent" {
				want = "external edit\n"
			}
			if e != nil || string(data) != want {
				t.Fatal("rollback overwrote user bytes", string(data), e, err)
			}
			if kind == "rollback" || kind == "concurrent" {
				if _, e = os.Stat(record); e != nil {
					t.Fatal("no prepared recovery", record, e)
				}
				if _, e = m.UndoDiscard(r, r.Root, trash); e == nil {
					t.Fatal("incomplete record accepted")
				}
			}
		})
	}
}

func TestSourceDiscardBatchUndoRejectsAnyLaterEdit(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("working"))
	write(t, r.Root, "z.txt", []byte("new"))
	p, e := m.PreviewDiscardBatch(r, r.Root, []string{r.Abs("a.txt"), r.Abs("z.txt")})
	if e != nil {
		t.Fatal(e)
	}
	trash := func(path string) error { return os.Remove(path) }
	if _, e = m.DiscardBatch(r, p, trash); e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "z.txt", []byte("new user file"))
	if _, e = m.UndoDiscard(r, r.Root, trash); e == nil {
		t.Fatal("undo overwrote a later file")
	}
	if got := run(t, r.Root, "show", ":a.txt"); got != "base\n" {
		t.Fatal("index changed")
	}
	data, e := os.ReadFile(r.Abs("a.txt"))
	if e != nil || string(data) != "base\n" {
		t.Fatal("undo partly restored earlier file", string(data), e)
	}
}

func TestSourceDiscardBatchSSH(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.name", "batch test"}, {"config", "user.email", "batch@mana.local"}, {"config", "commit.gpgsign", "false"}, {"config", "core.autocrlf", "false"}, {"config", "core.hooksPath", "/nonexistent-mana-hooks"}} {
		run(t, root, args...)
	}
	put := func(name, text string) {
		t.Helper()
		if _, e := vfs.WriteFile(filepath.Join(root, name), []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	put("a.txt", "base\n")
	run(t, root, "add", "a.txt")
	run(t, root, "commit", "-m", "base")
	put("a.txt", "working\n")
	put("new.txt", "untracked\n")
	r, e := git.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	m := &Manager{Dir: t.TempDir()}
	before, e := vfs.ReadFile(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	p, e := m.PreviewDiscardBatch(r, root, []string{r.Abs("a.txt"), r.Abs("new.txt")})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.DiscardBatch(r, p, func(string) error { return errors.New("remote must not use local Trash") }); e != nil {
		t.Fatal(e)
	}
	if _, e = vfs.ReadFile(r.Abs("new.txt")); e == nil {
		t.Fatal("remote untracked file retained")
	}
	if _, e = m.UndoDiscard(r, root); e != nil {
		t.Fatal(e)
	}
	for name, want := range map[string]string{"a.txt": "working\n", "new.txt": "untracked\n"} {
		data, e := vfs.ReadFile(r.Abs(name))
		if e != nil || string(data) != want {
			t.Fatal(name, string(data), e)
		}
	}
	after, e := vfs.ReadFile(filepath.Join(r.Dir, "index"))
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("remote index changed", e)
	}
}

func TestSourceDiscardBatchRefusesForeignScopeAndCorruptRecovery(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("working"))
	p, e := m.PreviewDiscardBatch(r, r.Root, []string{r.Abs("a.txt")})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.DiscardBatch(r, p, nil); e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoDiscard(r, r.Abs("child")); e == nil {
		t.Fatal("foreign scope accepted")
	}
	path := m.discardPath(r)
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	data = []byte(strings.Replace(string(data), "BeforeHash\":\"", "BeforeHash\":\"corrupt", 1))
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e == nil {
		t.Fatal("corrupt recovery accepted")
	}
}

func TestSourceDiscardBatchUnbornAndOutsidePath(t *testing.T) {
	m, r := fixture(t, false)
	if _, err := m.PreviewDiscardBatch(r, r.Root, []string{filepath.Join(t.TempDir(), "outside")}); err == nil {
		t.Fatal("outside path accepted")
	}
	p, err := m.PreviewDiscardBatch(r, r.Root, []string{r.Abs("a.txt")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = m.DiscardBatch(r, p, func(path string) error { return os.Remove(path) }); err != nil {
		t.Fatal(err)
	}
	if _, err = m.UndoDiscard(r, r.Root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(r.Abs("a.txt"))
	if err != nil || string(data) != "base\n" {
		t.Fatal("unborn undo lost bytes", string(data), err)
	}
}
