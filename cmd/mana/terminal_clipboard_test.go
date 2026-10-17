package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func clipboardImage(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if e := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}

func TestLocalTerminalScreenshotUsesNativeBracketedPaste(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, _, _, pump := commitHarness(t, root)
	s := &sessionView{data: &workspace.Session{ID: "clipboard", Dir: root, Name: "Clipboard"}, running: true, generation: 1}
	opts := terminal.Options{}
	a.configureTerminalClipboard(&opts, s, 1)
	if opts.ClipboardRead != terminal.ClipboardAsk {
		t.Fatal("unsolicited clipboard reads must ask")
	}
	term, conn := reviewNativeTerminal(t, opts)
	s.term = term
	a.sessions = append(a.sessions, s)
	term.Feed([]byte("\x1b[?2004h"))
	d := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, clipboardImage(t))))
	if opts.OnPaste(d) {
		t.Fatal("local screenshot should use native Ghostty paste")
	}
	term.PasteData(d)
	select {
	case got := <-conn.input:
		if string(got) != "\x1b[200~\x1b[201~" {
			t.Fatalf("screenshot trigger must be an empty bracketed paste with no Enter: %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("native image trigger missing")
	}
	opts.OnPasteStatus(terminal.PasteProgress{Status: terminal.PasteNotTaken})
	pump(func() bool { return strings.Contains(a.status, "not read yet") })
	s.generation++
	before := a.status
	opts.OnPasteStatus(terminal.PasteProgress{Status: terminal.PasteSent})
	drained := false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if a.status != before {
		t.Fatal("old process overwrote paste status")
	}
	s.generation, s.running = 1, false
	opts.OnPasteStatus(terminal.PasteProgress{Status: terminal.PasteSent})
	drained = false
	a.post(func() { drained = true })
	pump(func() bool { return drained })
	if a.status != before {
		t.Fatal("exited process overwrote paste status")
	}
}

func TestSSHTerminalClipboardUploadAndProcessGuard(t *testing.T) {
	// Native VT + actual system OpenSSH against an ephemeral loopback host.
	// No shell in the terminal, no model requests, no external account.
	if os.Getenv("MANA_TEST_GHOSTTY") == "" {
		t.Skip("set MANA_TEST_GHOSTTY for native VT/SSH paste validation")
	}
	h := sshtest.Start(t)
	root := t.TempDir()
	scmFixture(t, root)
	a, _, _, pump := commitHarness(t, root)
	s := &sessionView{data: &workspace.Session{ID: "remote-clipboard", Dir: h.Dir, Name: "Remote clipboard"}, running: true, generation: 1}
	opts := terminal.Options{}
	a.configureTerminalClipboard(&opts, s, 1)
	term, conn := reviewNativeTerminal(t, opts)
	s.term = term
	a.sessions = append(a.sessions, s)
	term.Feed([]byte("\x1b[?2004h"))
	plain := transfer.TextData("echo ordinary text")
	if opts.OnPaste(plain) {
		t.Fatal("ordinary remote text paste was intercepted")
	}
	wirePath := func() string {
		t.Helper()
		select {
		case data := <-conn.input:
			prefix, suffix := "\x1b[200~", "\x1b[201~"
			if !bytes.HasPrefix(data, []byte(prefix)) || !bytes.HasSuffix(data, []byte(suffix)) {
				t.Fatalf("upload paste has no framing or appended Enter: %q", data)
			}
			text := strings.TrimSuffix(strings.TrimPrefix(string(data), prefix), suffix)
			if !strings.HasSuffix(text, " ") {
				t.Fatal("missing trailing path separator", text)
			}
			text = strings.TrimSuffix(text, " ")
			if strings.HasPrefix(text, "'") && strings.HasSuffix(text, "'") {
				text = strings.ReplaceAll(text[1:len(text)-1], `'\''`, "'")
			}
			return text
		case <-time.After(3 * time.Second):
			t.Fatal("remote path not pasted")
			return ""
		}
	}
	image := clipboardImage(t)
	d := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, image)))
	if !opts.OnPaste(d) || len(a.terminalTransfers) != 1 {
		t.Fatal("remote screenshot upload did not start")
	}
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	imagePath := wirePath()
	if got, e := h.Conn.ReadFile(imagePath, 1024); e != nil || !bytes.Equal(got, image) {
		t.Fatal("remote image bytes differ", imagePath, e)
	}
	local := filepath.Join(t.TempDir(), "a b'$(ignored).txt")
	if e := os.WriteFile(local, []byte("original local bytes"), 0600); e != nil {
		t.Fatal(e)
	}
	files, e := transfer.FileData(local)
	if e != nil {
		t.Fatal(e)
	}
	if !opts.OnPaste(files) {
		t.Fatal("remote file paste not intercepted")
	}
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	filePath := wirePath()
	if !strings.HasSuffix(filePath, "/"+filepath.Base(local)) {
		t.Fatal("remote filename not preserved", filePath)
	}
	if got, e := h.Conn.ReadFile(filePath, 1024); e != nil || string(got) != "original local bytes" {
		t.Fatal("remote file bytes differ", e)
	}
	if !opts.OnPaste(d) {
		t.Fatal("upload before generation change not started")
	}
	s.generation++ // Complete upload must not paste into a replacement process.
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	if !strings.Contains(a.status, "terminal changed") {
		t.Fatal("changed terminal not reported", a.status)
	}
	select {
	case got := <-conn.input:
		t.Fatalf("old upload reached new generation: %q", got)
	case <-time.After(50 * time.Millisecond):
	}
	if !a.terminalPaste(s, s.generation, d) {
		t.Fatal("cancelable upload did not start")
	}
	a.cancelTerminalTransfers(s)
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	if !strings.Contains(a.status, "canceled") {
		t.Fatal("upload cancellation not reported", a.status)
	}
	select {
	case got := <-conn.input:
		t.Fatalf("canceled upload pasted paths: %q", got)
	case <-time.After(50 * time.Millisecond):
	}
	if got, e := os.ReadFile(local); e != nil || string(got) != "original local bytes" {
		t.Fatal("upload changed local source", e)
	}
}

func TestClipboardUploadRejectsInvalidImageAndCancellation(t *testing.T) {
	p := remote.NewProgress()
	if _, e := uploadClipboard(nil, nil, []byte("not PNG"), p); e == nil || !strings.Contains(e.Error(), "invalid PNG") {
		t.Fatal("invalid image reached remote upload", e)
	}
	p.Cancel()
	if _, e := uploadClipboard(nil, nil, nil, p); !errors.Is(e, remote.ErrCanceled) {
		t.Fatal("canceled upload continued", e)
	}
	if got := quoteTerminalPaths([]string{"/tmp/a b'$(x).png", "/tmp/normal"}); got != `'/tmp/a b'\''$(x).png' /tmp/normal ` {
		t.Fatal("wrong POSIX quoting", got)
	}
}

func TestTerminalNativeClipboardReadAsksBeforeReply(t *testing.T) {
	a := &application{}
	s := &sessionView{data: &workspace.Session{Name: "Permission test"}, generation: 1}
	opts := terminal.Options{}
	a.configureTerminalClipboard(&opts, s, 1)
	opts.OnPasteStatus = nil
	term, conn := reviewNativeTerminal(t, opts)
	tt := ui.NewTester(func(c *ui.Context) { terminal.View(c, term).Fill() }, 800, 480)
	const clip = "private clipboard fixture"
	tt.SetClipboard(clip)
	request := func() {
		t.Helper()
		term.Feed([]byte("\x1b]52;c;?\x07"))
		tt.Frame()
		if !tt.HasText("A program wants to read the clipboard") {
			t.Fatal("native clipboard permission prompt missing", tt.Texts())
		}
		select {
		case got := <-conn.input:
			t.Fatalf("clipboard replied before permission: %q", got)
		case <-time.After(30 * time.Millisecond):
		}
	}
	reply := func(allowed bool) {
		t.Helper()
		select {
		case got := <-conn.input:
			encoded := base64.StdEncoding.EncodeToString([]byte(clip))
			if bytes.Contains(got, []byte(encoded)) != allowed {
				t.Fatalf("clipboard permission decision not respected: %q", got)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("clipboard decision did not reach VT connection")
		}
	}
	request()
	if out := os.Getenv("MANA_CLIPBOARD_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
	if e := tt.Click("Deny"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	reply(false)
	request()
	if e := tt.Click("Allow"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	reply(true)
}
