package editor

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestLockBetweenFramesBlocksQueuedTypingAndDelete(t *testing.T) {
	hs, d := editHarness(t, "lock.txt", "keep\n")
	hs.place(d, 0, 4)
	// Do not render ReadOnly between changing the lock and delivering input.
	hs.doc.SetReadOnly(true)
	hs.tt.Compose("中文", 2)
	hs.tt.Type("lost")
	hs.tt.Key(0, ui.KeyBackspace)
	hs.frames()
	expectText(t, d, "keep\n")
	hs.doc.SetReadOnly(false)
	hs.frames()
	hs.insert("ok")
	expectText(t, d, "ok\n")
}

func TestNativeCompositionStillCommitsUnicode(t *testing.T) {
	hs, d := editHarness(t, "ime.txt", "\n")
	hs.place(d, 0, 0)
	hs.tt.Compose("中文🙂", 3)
	hs.frames()
	hs.tt.Type("中文🙂")
	hs.frames()
	expectText(t, d, "中文🙂\n")
	if !hs.doc.Undo() {
		t.Fatal("IME commit has no undo")
	}
	hs.frames()
	expectText(t, d, "\n")
}
