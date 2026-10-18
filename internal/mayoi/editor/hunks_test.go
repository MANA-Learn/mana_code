// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi hunks.go replaceHunk tests extended for shared MANA buffers and EOF.
package editor

import (
	"os/exec"
	"testing"
	"time"
)

func TestEditorRevertHunkEOFUnicodeAndSharedUndo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	for _, tc := range []struct{ base, work string }{{"a\nb\nc\n", "a\nB\nc\n"}, {"a\nb\n", "a\nnew\nb\n"}, {"a\nb\n", "a\n"}, {"a\nb", "a"}, {"a", "a\n"}, {"a\n", "a"}, {"", "x"}, {"a", ""}, {"a\nb\nc", "b\nc"}, {"a\nb\nc", "a\nb\nc\nnew"}, {"\t世界\n原行\n", "\t世界\n改行\n"}} {
		t.Run(tc.base+" -> "+tc.work, func(t *testing.T) {
			d := fixture(t, tc.base)
			root := d.Root
			hooks := t.TempDir()
			run := func(args ...string) {
				t.Helper()
				cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=test", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false", "-c", "core.hooksPath=" + hooks}, args...)...)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatal(err, string(out))
				}
			}
			run("init", "-b", "main")
			run("add", ".")
			run("commit", "-m", "base")
			d.SetText(tc.work)
			fork := d.Fork()
			t.Cleanup(fork.CloseView)
			q := make(chan func(), 32)
			deadline := time.NewTimer(15 * time.Second)
			defer deadline.Stop()
			for {
				d.RefreshChanges(func(fn func()) { q <- fn })
				base, hs, v := d.Changes()
				if base != nil && len(hs) == 1 && v == d.Version() {
					if !d.RevertChange(hs[0]) {
						t.Fatal("revert refused")
					}
					break
				}
				select {
				case fn := <-q:
					fn()
				case <-deadline.C:
					t.Fatal("comparison timeout")
				}
			}
			if d.Text() != tc.base || fork.Text() != tc.base {
				t.Fatal("revert bytes", d.Text(), tc.base)
			}
			if !fork.Undo() || d.Text() != tc.work {
				t.Fatal("shared single undo", d.Text(), tc.work)
			}
		})
	}
}
