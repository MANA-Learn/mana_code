// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Remote paste/upload, progress and POSIX quoting adapted from Mayoi
// cmd/mayoi/transfer.go and filedrop.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA binds async completion to
// the exact session, terminal and process generation; image IO is a worker.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
)

type terminalTransfer struct {
	session  *sessionView
	progress *remote.Progress
	label    string
}

func (a *application) configureTerminalClipboard(opts *terminal.Options, s *sessionView, gen int) {
	// The native terminal draws its permission prompt for unsolicited reads.
	// A user-initiated paste continues to offer only that paste's snapshot.
	opts.ClipboardRead = terminal.ClipboardAsk
	opts.OnPaste = func(d transfer.Data) bool { return a.terminalPaste(s, gen, d) }
	opts.OnPasteStatus = func(p terminal.PasteProgress) {
		a.post(func() {
			if s.generation != gen || !s.running || !a.knownTerminal(s) {
				return
			}
			switch p.Status {
			case terminal.PasteOffered:
				a.status = "Paste offered to " + s.data.Name
			case terminal.PasteSending:
				a.status = fmt.Sprintf("Pasting to %s · %d / %d bytes", s.data.Name, p.Sent, p.Total)
			case terminal.PasteSent:
				a.status = "Paste received by " + s.data.Name
			case terminal.PasteNotTaken:
				a.status = "Paste not read yet by " + s.data.Name
			case terminal.PasteNoText:
				a.status = "This program does not accept image/file paste; use a program with clipboard or bracketed-paste support"
			}
		})
	}
}

func (a *application) terminalPaste(s *sessionView, gen int, d transfer.Data, fileDrop ...bool) bool {
	if s == nil || s.generation != gen || !s.running || s.term == nil || !a.knownTerminal(s) {
		return true
	}
	c, _, remoteTerminal := remote.Lookup(s.data.Dir)
	if !remoteTerminal {
		return false // Ghostty's native image/clipboard protocols, including Claude's empty bracketed paste.
	}
	paths, e := d.Files()
	if e != nil && !errors.Is(e, transfer.ErrFormat) {
		a.reportError("Clipboard files: " + e.Error())
		return true
	}
	var image []byte
	if len(paths) == 0 {
		text, _ := d.Read(transfer.Text)
		if len(text) > 0 {
			return false
		}
		image, e = d.Read(transfer.PNG)
		if errors.Is(e, transfer.ErrFormat) {
			return false
		}
		if e != nil {
			a.reportError("Clipboard image: " + e.Error())
			return true
		}
		if len(image) == 0 {
			return false
		}
		if len(image) > 32<<20 {
			a.status = "Clipboard image exceeds 32 MiB; upload a file instead"
			return true
		}
	}
	for _, x := range a.terminalTransfers {
		if x.session == s {
			a.status = "This terminal has an upload in progress; finish or cancel it first"
			return true
		}
	}
	if !c.Connected() {
		a.status = "SSH is disconnected; reconnect before pasting files"
		return true
	}
	label := "image.png"
	if len(paths) > 0 {
		label = filepath.Base(paths[0])
		if len(paths) > 1 {
			label = fmt.Sprintf("%d items", len(paths))
		}
	}
	x := &terminalTransfer{s, remote.NewProgress(), "Uploading " + label + " to " + c.Host}
	dropped := len(fileDrop) > 0 && fileDrop[0]
	target := s.term
	a.terminalTransfers = append(a.terminalTransfers, x)
	a.status = x.label
	go func() {
		got, err := uploadClipboard(c, paths, image, x.progress)
		a.post(func() {
			a.terminalTransfers = slices.DeleteFunc(a.terminalTransfers, func(v *terminalTransfer) bool { return v == x })
			if x.progress.Canceled() || errors.Is(err, remote.ErrCanceled) {
				a.status = "Clipboard upload canceled"
				return
			}
			if err != nil {
				a.reportError("Clipboard upload: " + err.Error())
				return
			}
			if s.generation != gen || s.term != target || !s.running || !a.knownTerminal(s) {
				a.status = "Uploaded files remain on " + c.Host + "; terminal changed, so no paths were pasted"
				return
			}
			if dropped {
				target.Paste(quoteTerminalPaths(got))
			} else if !target.PasteDraft(quoteTerminalPaths(got)) {
				a.status = "Uploaded files remain on " + c.Host + "; program must enable bracketed paste before receiving paths"
				return
			}
			a.status = "Uploaded and pasted file paths to " + s.data.Name
		})
	}()
	return true
}

func uploadClipboard(c *remote.Conn, paths []string, image []byte, p *remote.Progress) ([]string, error) {
	if len(image) > 0 {
		if _, e := png.DecodeConfig(bytes.NewReader(image)); e != nil {
			return nil, fmt.Errorf("invalid PNG: %w", e)
		}
		f, e := os.CreateTemp("", "mana-image-*.png")
		if e != nil {
			return nil, e
		}
		defer os.Remove(f.Name())
		_, e = f.Write(image)
		closeErr := f.Close()
		if e == nil {
			e = closeErr
		}
		if e != nil {
			return nil, e
		}
		paths = []string{f.Name()}
	}
	if p.Canceled() {
		return nil, remote.ErrCanceled
	}
	return c.Upload(paths, "", p)
}

func quoteTerminalPaths(paths []string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		if p != "" && strings.Trim(p, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_@%+=:,./-") == "" {
			quoted[i] = p
		} else {
			quoted[i] = "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
		}
	}
	return strings.Join(quoted, " ") + " "
}

func (a *application) cancelTerminalTransfers(s *sessionView) {
	for _, x := range a.terminalTransfers {
		if x.session == s {
			x.progress.Cancel()
		}
	}
}

func (a *application) terminalTransferView(c *ui.Context) {
	if len(a.terminalTransfers) == 0 {
		return
	}
	x := a.terminalTransfers[0]
	label := x.label
	if total := x.progress.Total(); total > 0 {
		label += fmt.Sprintf(" · %d%%", min(x.progress.Done()*100/total, 100))
	}
	ui.Button(c, a.tr("Cancel · ")+label).Label(a.tr("Cancel terminal transfer")).MaxWidth(360).MaxWidthPercent(100).MinWidth(0).
		Height(22).FontSize(11).SingleLine().Tooltip(label).OnClick(func() { x.progress.Cancel() })
	c.After(250 * time.Millisecond)
}
