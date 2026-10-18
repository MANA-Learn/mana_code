package editor

import (
	"bytes"
	"testing"
)

func TestVimHonorsHunkLockAndReloadClearsPendingCommand(t *testing.T) {
	hs, d := vimHarness(t, "locked.txt", "first\nsecond\n")
	hs.doc.SetReadOnly(true)
	hs.vim("ddi")
	hs.insert("blocked")
	hs.vim("<Esc>")
	expectText(t, d, "first\nsecond\n")
	hs.doc.SetReadOnly(false)
	hs.vim("d")
	if len(d.vim.keys) == 0 {
		t.Fatal("operator was not pending")
	}
	if e := hs.doc.ObserveDisk([]byte("external\nsecond\n"), nil, false); e != nil {
		t.Fatal(e)
	}
	if len(d.vim.keys) != 0 || d.vim.mode != vimNormal {
		t.Fatal("reload kept pending operator")
	}
	hs.frames()
	hs.vim("w")
	expectText(t, d, "external\nsecond\n")
	hs.vim("ggdd")
	expectText(t, d, "second\n")
}

func TestVimUnicodeAndCRLFSave(t *testing.T) {
	hs, d := vimHarness(t, "unicode.txt", "中文🙂 word\r\nsecond\r\n")
	hs.vim("lx")
	expectText(t, d, "中🙂 word\nsecond\n")
	hs.vim("u0llx")
	expectText(t, d, "中文 word\nsecond\n")
	r, e := hs.doc.PrepareSave()
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(r.Data, []byte("中文 word\r\nsecond\r\n")) {
		t.Fatalf("CRLF changed: %q", r.Data)
	}
}

func TestEscapeClosesChangeAndLeavesVimInsertMode(t *testing.T) {
	hs, d := vimHarness(t, "peek.txt", "first\nsecond\n")
	hs.vim("i")
	if d.vim.mode != vimInsert {
		t.Fatal("insert mode was not entered")
	}
	line := 0
	hs.doc.peekChange = &line
	hs.vim("<Esc>")
	if hs.doc.peekChange != nil || d.vim.mode != vimNormal {
		t.Fatal("Escape did not close change and restore normal mode")
	}
	expectText(t, d, "first\nsecond\n")
}
