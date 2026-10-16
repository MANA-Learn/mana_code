package editor

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
)

func TestTabCaretAndClipboardPreserveLiteralTab(t *testing.T) {
	hs, d := editHarness(t, "tabs.go", "\tx\t世界\n")
	hs.place(d, 0, 0)
	before, ok := hs.tt.TextCaret()
	if !ok {
		t.Fatal("no caret")
	}
	hs.key(ui.Shift, ui.KeyRight)
	after, ok := hs.tt.TextCaret()
	// Headless Linux may use an 8-DIP fallback cell. Assert visible
	// movement, not Windows font metrics; native smoke checks DirectWrite.
	if !ok || after.X <= before.X {
		t.Fatalf("Tab has no visible caret advance: %v -> %v", before, after)
	}
	hs.key(ui.Cmd, ui.KeyC)
	if hs.tt.Clipboard() != "\t" {
		t.Fatalf("Tab was transformed in buffer or clipboard: %q", hs.tt.Clipboard())
	}
	expectText(t, d, "\tx\t世界\n")
}

func fixture(t *testing.T, text string) *Document {
	t.Helper()
	root := t.TempDir()
	p := filepath.Join(root, "日本語.go")
	if e := os.WriteFile(p, []byte(text), 0644); e != nil {
		t.Fatal(e)
	}
	d, e := Open(root, p, func() {})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(d.Close)
	return d
}

func TestDiskNotificationWhileHunkLockedKeepsFingerprint(t *testing.T) {
	d := fixture(t, "original\n")
	hash := d.DiskFingerprint()
	d.SetReadOnly(true)
	d.SetText("typing")
	d.Undo()
	if e := d.ObserveDisk([]byte("after revert\n"), nil, false); e != nil {
		t.Fatal(e)
	}
	if d.Text() != "original\n" || d.DiskFingerprint() != hash || d.Dirty() {
		t.Fatal("locked buffer accepted edits or unseen disk fingerprint")
	}
	d.SetReadOnly(false)
	if e := d.ObserveDisk([]byte("after revert\n"), nil, false); e != nil {
		t.Fatal(e)
	}
	if d.Text() != "after revert\n" || d.Dirty() {
		t.Fatal("unlock did not allow disk refresh")
	}
}
func TestSaveCRLFUndoAndConcurrentTyping(t *testing.T) {
	d := fixture(t, "package 日本語\r\n")
	d.SetText("package 世界\n")
	r, e := d.PrepareSave()
	if e != nil {
		t.Fatal(e)
	}
	d.SetText("package newer\n")
	if e = WriteSave(r); e != nil {
		t.Fatal(e)
	}
	d.Saved(r)
	if !d.Dirty() {
		t.Fatal("save completion erased later edits")
	}
	b, _ := os.ReadFile(d.Path())
	if string(b) != "package 世界\r\n" {
		t.Fatalf("CRLF lost: %q", b)
	}
	if !d.Undo() || d.Text() != "package 世界\n" || d.Dirty() {
		t.Fatal("undo did not reach clean saved snapshot")
	}
}
func TestExternalChangesPreserveDirtyBufferAndRejectStaleSave(t *testing.T) {
	d := fixture(t, "original\n")
	d.SetText("my edits\n")
	r, _ := d.PrepareSave()
	external := []byte("agent edits\n")
	os.WriteFile(d.Path(), external, 0644)
	if e := WriteSave(r); e == nil {
		t.Fatal("stale save overwrote agent")
	}
	b, _ := os.ReadFile(d.Path())
	if !bytes.Equal(b, external) {
		t.Fatal("disk lost")
	}
	d.ObserveDisk(external, nil, false)
	if !d.Conflict || d.Text() != "my edits\n" {
		t.Fatal("dirty buffer lost")
	}
	if _, e := d.PrepareSave(); e == nil {
		t.Fatal("conflict save allowed")
	}
	d.ObserveDisk(external, nil, true)
	if d.Dirty() || d.Conflict || d.Text() != string(external) {
		t.Fatal("explicit reload failed")
	}
	d.ObserveDisk([]byte("later\n"), nil, false)
	if d.Text() != "later\n" || d.Dirty() {
		t.Fatal("clean buffer failed to follow disk")
	}
}
func TestOpeningRejectsBinaryMetadataAndOutsideRoot(t *testing.T) {
	d := fixture(t, "text")
	outside := filepath.Join(t.TempDir(), "other")
	os.WriteFile(outside, []byte("outside"), 0644)
	if _, e := Open(d.Root, outside, func() {}); e == nil {
		t.Fatal("outside root opened")
	}
	metadata := filepath.Join(d.Root, ".git", "config")
	os.MkdirAll(filepath.Dir(metadata), 0755)
	os.WriteFile(metadata, []byte("git"), 0644)
	if _, e := Open(d.Root, metadata, func() {}); e == nil {
		t.Fatal("Git metadata opened")
	}
	os.WriteFile(d.Path(), []byte{0, 1, 2}, 0644)
	if _, e := Open(d.Root, d.Path(), func() {}); e == nil {
		t.Fatal("binary opened")
	}
}
