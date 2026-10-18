package main

import (
	"bytes"
	"github.com/egoist/mygo/plugins/terminal"
	"io"
	"mana/internal/mayoi/reviewnote"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
	"os"
	"sync"
	"testing"
	"time"
)

type reviewTestConn struct {
	reader *io.PipeReader
	writer *io.PipeWriter
	input  chan []byte
	once   sync.Once
}

func (c *reviewTestConn) Read(p []byte) (int, error)  { return c.reader.Read(p) }
func (c *reviewTestConn) Write(p []byte) (int, error) { c.input <- bytes.Clone(p); return len(p), nil }
func (c *reviewTestConn) Close() error {
	c.once.Do(func() { c.reader.Close(); c.writer.Close() })
	return nil
}

// Opt in with an already verified platform library. This uses actual Ghostty
// VT encoding and an in-memory connection, never a shell or paid agent.
func reviewNativeTerminal(t *testing.T, options ...terminal.Options) (*terminal.Terminal, *reviewTestConn) {
	t.Helper()
	lib := os.Getenv("MANA_TEST_GHOSTTY")
	if lib == "" {
		t.Skip("set MANA_TEST_GHOSTTY to the verified native library for VT wire validation")
	}
	t.Setenv("MYGO_GHOSTTY_VT", lib)
	reader, writer := io.Pipe()
	c := &reviewTestConn{reader: reader, writer: writer, input: make(chan []byte, 8)}
	opts := terminal.Options{}
	if len(options) > 0 {
		opts = options[0]
	}
	opts.Conn = c
	term, e := terminal.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { term.Close() })
	return term, c
}

func TestReviewTerminalDraftNativeWire(t *testing.T) {
	term, c := reviewNativeTerminal(t)
	if term.PasteDraft("file.go:1\nplease change this") {
		t.Fatal("unbracketed terminal accepted a draft")
	}
	select {
	case p := <-c.input:
		t.Fatalf("raw draft input sent: %q", p)
	case <-time.After(50 * time.Millisecond):
	}
	term.Feed([]byte("\x1b[?2004h"))
	text := "file.go:1\n```go\nx := 1\n```\n请检查这里\n\x1b[201~"
	if !term.PasteDraft(text) {
		t.Fatal("bracketed terminal refused draft")
	}
	select {
	case p := <-c.input:
		if !bytes.HasPrefix(p, []byte("\x1b[200~")) || !bytes.HasSuffix(p, []byte("\x1b[201~")) {
			t.Fatalf("missing bracketed framing or appended Enter: %q", p)
		}
		if bytes.Count(p, []byte("\x1b[201~")) != 1 {
			t.Fatalf("embedded closing sequence escaped draft framing: %q", p)
		}
		if !bytes.Contains(p, []byte("请检查这里")) {
			t.Fatal("draft text lost")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("native draft did not reach input connection")
	}
	term.Feed([]byte("\x1b[?2004l"))
	if term.PasteDraft("later draft") {
		t.Fatal("disabled bracketed mode ignored")
	}
	term.Feed([]byte("\x1b[?2004h"))
	c.Close()
	select {
	case <-term.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("in-memory connection did not close")
	}
	if term.PasteDraft("after disconnect") {
		t.Fatal("exited program accepted a draft")
	}
}

func TestReviewSendNativeTerminalKeepsSessionAndGeneration(t *testing.T) {
	term, c := reviewNativeTerminal(t)
	root := t.TempDir()
	scmFixture(t, root)
	a, _, _, pump := commitHarness(t, root)
	n := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "native-review", Path: "code.txt", Layer: workspace.UnstagedView, From: 0, To: 1, Diff: true, Lines: []string{"disk"}, Snippet: []string{"+disk"}, Text: "Please fix this edge case"}}
	if e := a.keepReview(root, []*reviewnote.Note{n}); e != nil {
		t.Fatal(e)
	}
	s := &sessionView{data: &workspace.Session{ID: "native-review-session", Name: "Review target", Dir: root, Project: root}, term: term, running: true, generation: 1}
	a.sessions = append(a.sessions, s)
	a.selected = s
	term.Feed([]byte("\x1b[?2004h"))
	a.reviewMessage(root, true)
	pump(func() bool { return !a.busy })
	if len(a.reviewSpace(root).notes) != 0 {
		t.Fatal("accepted native draft did not clear persisted notes")
	}
	select {
	case p := <-c.input:
		if !bytes.HasPrefix(p, []byte("\x1b[200~")) || !bytes.HasSuffix(p, []byte("\x1b[201~")) || !bytes.Contains(p, []byte(n.Text)) {
			t.Fatalf("wrong review wire content %q", p)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("review not pasted")
	}
	if e := a.keepReview(root, []*reviewnote.Note{n.Clone()}); e != nil {
		t.Fatal(e)
	}
	a.reviewMessage(root, true)
	s.generation++
	pump(func() bool { return !a.busy })
	if len(a.reviewSpace(root).notes) != 1 {
		t.Fatal("generation change dropped comments")
	}
	select {
	case p := <-c.input:
		t.Fatalf("draft pasted to changed process: %q", p)
	default:
	}
	term.Feed([]byte("\x1b[?2004l"))
	a.reviewMessage(root, true)
	pump(func() bool { return !a.busy })
	if len(a.reviewSpace(root).notes) != 1 {
		t.Fatal("unsupported paste mode dropped comments")
	}
}

func TestReviewSendTargetsSelectedStandaloneShell(t *testing.T) {
	term, c := reviewNativeTerminal(t)
	root := t.TempDir()
	scmFixture(t, root)
	a, f, _, pump := commitHarness(t, root)
	note := &reviewnote.Note{ReviewNote: settings.ReviewNote{ID: "shell-review", Path: "code.txt", Layer: workspace.UnstagedView, From: 0, To: 1, Diff: true, Lines: []string{"disk"}, Text: "Review selected shell"}}
	if err := a.keepReview(root, []*reviewnote.Note{note}); err != nil {
		t.Fatal(err)
	}
	shell := &sessionView{standalone: true, data: &workspace.Session{ID: "shell-review-target", Name: "Shell", Dir: root, Project: root}, term: term, running: true, generation: 3}
	f.terminals = []*sessionView{shell}
	f.panelTerminal = shell
	a.keyTerm = shell
	term.Feed([]byte("\x1b[?2004h"))
	a.reviewMessage(root, true)
	pump(func() bool { return !a.busy })
	if a.selected != nil || a.currentTerminal() != shell || len(a.reviewSpace(root).notes) != 0 {
		t.Fatal("review converted shell to managed agent or lost target")
	}
	select {
	case data := <-c.input:
		if !bytes.HasPrefix(data, []byte("\x1b[200~")) || !bytes.HasSuffix(data, []byte("\x1b[201~")) || !bytes.Contains(data, []byte(note.Text)) {
			t.Fatalf("wrong shell review input %q", data)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shell review not pasted")
	}
}
