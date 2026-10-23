// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package terminal

import (
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

type releaseTestConn struct{ *io.PipeReader }

func (c releaseTestConn) Write(b []byte) (int, error) { return len(b), nil }

// A closed tab is removed immediately; another View frame is not guaranteed.
func TestCloseReleasesNativeInputWithoutAnotherFrame(t *testing.T) {
	if path := os.Getenv("MANA_TEST_GHOSTTY"); path != "" {
		t.Setenv("MYGO_GHOSTTY_VT", path)
	} else {
		t.Skip("set MANA_TEST_GHOSTTY to the pinned native library")
	}
	r, w := io.Pipe()
	t.Cleanup(func() { w.Close() })
	term, err := New(Options{Conn: releaseTestConn{r}})
	if err != nil {
		t.Fatal(err)
	}
	v := &view{t: term}
	term.mu.Lock()
	term.v = v
	v.keys, err = vt.NewKeyEncoder()
	if err == nil {
		v.mouse, err = vt.NewMouseEncoder()
	}
	if err == nil {
		v.gesture, err = vt.NewGesture(uint64(time.Second), 5)
	}
	term.mu.Unlock()
	t.Cleanup(func() { term.Close(); term.mu.Lock(); v.release(); term.mu.Unlock() })
	if err != nil {
		t.Fatal(err)
	}
	// Input encoders and Close share the terminal mutex. This also covers
	// late input reaching an already closed terminal without a live frame.
	var input sync.WaitGroup
	input.Add(1)
	go func() {
		defer input.Done()
		for i := 0; i < 100; i++ {
			v.encodeKey(vt.KeyEvent{Action: vt.KeyPress, Text: "x"}, true)
		}
	}()
	if err := term.Close(); err != nil {
		t.Fatal(err)
	}
	input.Wait()
	term.mu.Lock()
	retained := v.keys != nil || v.mouse != nil || v.gesture != nil
	term.mu.Unlock()
	if retained {
		t.Fatal("Close retained native input resources until another view frame")
	}
	if err := term.Close(); err != nil {
		t.Fatal("second close", err)
	}
	select {
	case <-term.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("closed connection did not finish")
	}
}
