package sourcecontrol

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSourceDiscardStagedBoundaryBinaryUndoAndRedo(t *testing.T) {
	m, r := fixture(t, true)
	index := []byte("staged\x00binary\xff\r\n")
	write(t, r.Root, "a.txt", index)
	run(t, r.Root, "add", "a.txt")
	working := []byte("working\x00bytes\xff no newline")
	write(t, r.Root, "a.txt", working)
	write(t, r.Root, "other.txt", []byte("keep other"))
	before, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		t.Fatal(e)
	}
	p, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	record, e := m.Discard(r, p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(record); e != nil {
		t.Fatal("missing recovery", e)
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || !bytes.Equal(got, index) {
		t.Fatal("revert did not preserve index version", e)
	}
	after, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil || !bytes.Equal(before.Data, after.Data) {
		t.Fatal("revert changed real index", e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e != nil {
		t.Fatal(e)
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || !bytes.Equal(got, working) {
		t.Fatal("undo lost original binary bytes", e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e != nil {
		t.Fatal("redo", e)
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || !bytes.Equal(got, index) {
		t.Fatal("redo lost target", e)
	}
	if got, e := os.ReadFile(r.Abs("other.txt")); e != nil || string(got) != "keep other" {
		t.Fatal("unrelated file changed", e)
	}
}

func TestSourceDiscardDeletedFileAndLiteralCheckoutFilters(t *testing.T) {
	m, r := fixture(t, true)
	if e := os.Remove(r.Abs("a.txt")); e != nil {
		t.Fatal(e)
	}
	p, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e != nil {
		t.Fatal(e)
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || string(got) != "base\n" {
		t.Fatal("deleted file not restored", e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(r.Abs("a.txt")); !os.IsNotExist(e) {
		t.Fatal("undo did not recover deletion", e)
	}
	write(t, r.Root, ".gitattributes", []byte("literal*.txt text eol=crlf\n"))
	write(t, r.Root, "literal[1].txt", []byte("baseline\r\n"))
	write(t, r.Root, "literal1.txt", []byte("neighbor\r\n"))
	run(t, r.Root, "add", ".")
	run(t, r.Root, "commit", "-m", "CRLF fixture")
	write(t, r.Root, "literal[1].txt", []byte("changed"))
	write(t, r.Root, "literal1.txt", []byte("keep neighbor"))
	p, e = m.PreviewDiscard(r, r.Root, r.Abs("literal[1].txt"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e != nil {
		t.Fatal(e)
	}
	if got, e := os.ReadFile(r.Abs("literal[1].txt")); e != nil || string(got) != "baseline\r\n" {
		t.Fatal("checkout filters lost CRLF", string(got), e)
	}
	if got, e := os.ReadFile(r.Abs("literal1.txt")); e != nil || string(got) != "keep neighbor" {
		t.Fatal("literal path became pathspec", e)
	}
}

func TestSourceDiscardStaleForeignLockCheckpointAndUndoGuards(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("preview\n"))
	p, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "a.txt", []byte("later\n"))
	if _, e = m.Discard(r, p); e == nil {
		t.Fatal("stale working bytes accepted")
	}
	p, e = m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	lock := filepath.Join(r.Dir, "index.lock")
	if e = os.WriteFile(lock, []byte("external writer"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e == nil {
		t.Fatal("foreign index lock ignored")
	}
	if got, e := os.ReadFile(lock); e != nil || string(got) != "external writer" {
		t.Fatal("foreign lock removed", e)
	}
	if e = os.Remove(lock); e != nil {
		t.Fatal(e)
	}
	original := m.Dir
	m.Dir = filepath.Join(t.TempDir(), "blocked")
	if e = os.WriteFile(m.Dir, []byte("file"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e == nil {
		t.Fatal("missing durable backup ignored")
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || string(got) != "later\n" {
		t.Fatal("failed operation wrote working file", e)
	}
	m.Dir = original
	if _, e = m.Discard(r, p); e != nil {
		t.Fatal(e)
	}
	write(t, r.Root, "a.txt", []byte("new edit\n"))
	if _, e = m.UndoDiscard(r, r.Root); e == nil {
		t.Fatal("undo overwrote later file edit")
	}
	write(t, r.Root, "a.txt", []byte("base\n"))
	if _, e = m.UndoDiscard(r, filepath.Join(r.Root, "elsewhere")); e == nil {
		t.Fatal("undo escaped opened folder")
	}
	write(t, r.Root, "another.txt", []byte("index change"))
	run(t, r.Root, "add", "another.txt")
	if _, e = m.UndoDiscard(r, r.Root); e == nil {
		t.Fatal("undo ignored changed index")
	}
}

func TestSourceDiscardRejectsUntrackedIndexLinksAndOversize(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "untracked.txt", []byte("keep"))
	if _, e := m.PreviewDiscard(r, r.Root, r.Abs("untracked.txt")); e == nil {
		t.Fatal("untracked file accepted as tracked restore")
	}
	id := run(t, r.Root, "hash-object", "-w", "a.txt")
	run(t, r.Root, "update-index", "--cacheinfo", "120000,"+string(bytes.TrimSpace([]byte(id)))+",a.txt")
	if _, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt")); e == nil {
		t.Fatal("index symlink accepted")
	}
	run(t, r.Root, "reset", "--mixed", "HEAD")
	file, e := os.OpenFile(r.Abs("a.txt"), os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	e = file.Truncate(maxDiscardFile + 1)
	closeErr := file.Close()
	if e != nil || closeErr != nil {
		t.Fatal(e, closeErr)
	}
	if _, e = m.PreviewDiscard(r, r.Root, r.Abs("a.txt")); e == nil {
		t.Fatal("oversized working backup accepted")
	}
}

func TestSourceDiscardRecoveryChecksumRefusesCorruptBeforeBytes(t *testing.T) {
	m, r := fixture(t, true)
	write(t, r.Root, "a.txt", []byte("precious original"))
	p, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(m.discardPath(r))
	if e != nil {
		t.Fatal(e)
	}
	var j discardJournal
	if e = json.Unmarshal(data, &j); e != nil {
		t.Fatal(e)
	}
	j.Before.Data = []byte("corrupted backup")
	data, e = json.Marshal(j)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(m.discardPath(r), data, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e == nil {
		t.Fatal("corrupted original file bytes accepted")
	}
	if got, e := os.ReadFile(r.Abs("a.txt")); e != nil || string(got) != "base\n" {
		t.Fatal("corrupt recovery changed disk", e)
	}
}

func TestSourceDiscardExecutableModeAndUndo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows working files do not expose POSIX executable mode")
	}
	m, r := fixture(t, true)
	run(t, r.Root, "update-index", "--chmod=+x", "a.txt")
	write(t, r.Root, "a.txt", []byte("working bytes"))
	if e := os.Chmod(r.Abs("a.txt"), 0644); e != nil {
		t.Fatal(e)
	}
	p, e := m.PreviewDiscard(r, r.Root, r.Abs("a.txt"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Discard(r, p); e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(r.Abs("a.txt"))
	if e != nil || info.Mode().Perm() != 0755 {
		t.Fatal("index executable mode not restored", info, e)
	}
	if _, e = m.UndoDiscard(r, r.Root); e != nil {
		t.Fatal(e)
	}
	info, e = os.Stat(r.Abs("a.txt"))
	if e != nil || info.Mode().Perm() != 0644 {
		t.Fatal("original working mode not recovered", info, e)
	}
}
