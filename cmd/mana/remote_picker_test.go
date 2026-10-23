// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned remote_test.go TestConnectBoxListsHosts and remote_ui_test.go
// TestFolderBoxKeys adapted to MANA; adds real loopback SSH lease/stale guards.
package main

import (
	"fmt"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

// Adapt the pinned refused/cancel scenarios to real system OpenSSH and an
// owned loopback listener that withholds its SSH banner. No host credentials.
func TestRemotePickerConnectingCancelAndRefusal(t *testing.T) {
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("system OpenSSH unavailable")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	port := listener.Addr().(*net.TCPAddr).Port
	host := fmt.Sprintf("mana-picker-%d", port)
	config := filepath.Join(t.TempDir(), "config")
	text := fmt.Sprintf("Host %s\n HostName 127.0.0.1\n Port %d\n User mana-picker\n BatchMode yes\n IdentityAgent none\n", host, port)
	if err := os.WriteFile(config, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	remote.For(host).ConfigFile = config
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			accepted <- conn
		}
	}()
	a, _, d, tt, pump := keyEditor(t)
	var posted, delivered atomic.Int64
	originalDispatch := a.dispatch
	a.dispatch = func(fn func()) { posted.Add(1); originalDispatch(func() { delivered.Add(1); fn() }) }
	d.SetText("private through cancellation\n")
	a.openRemotePicker()
	r := a.remotePick
	t.Cleanup(func() {
		if t.Failed() {
			s, e := remote.For(host).State()
			t.Logf("picker stage=%v conn=%v query=%q error=%q transport=%v transportError=%v current=%v", r.stage, r.conn != nil, r.query, r.err, s, e, a.remotePick == r)
		}
	})
	a.chooseHost(host)
	var socket net.Conn
	select {
	case socket = <-accepted:
	case <-time.After(15 * time.Second):
		t.Fatal("owned OpenSSH client did not connect")
	}
	t.Cleanup(func() { socket.Close(); a.closeRemotePicker() })
	t.Cleanup(func() {
		if t.Failed() {
			s, e := remote.For(host).State()
			t.Logf("BEFORE cleanup stage=%v conn=%v query=%q pickerError=%q transport=%v transportError=%v current=%v posted=%d delivered=%d", r.stage, r.conn != nil, r.query, r.err, s, e, a.remotePick == r, posted.Load(), delivered.Load())
		}
	})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if r.stage != pickConnecting || !tt.HasText("Signing in to "+host) {
		t.Fatal("connecting stage missing", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.remotePick != r || r.stage != pickHost || r.query != host || r.conn != nil {
		t.Fatal("Escape did not return to host selection")
	}
	waitPickerRelease(t, r.released)
	if remote.For(host).Connected() {
		t.Fatal("cancel left SSH connection alive")
	}
	socket.Close()
	listener.Close()
	a.chooseHost(host)
	pump(func() bool {
		if r.stage == pickHost && r.conn == nil {
			if r.err == "" {
				t.Fatal("refused connection returned to host selection but its error was cleared")
			}
			return true
		}
		return false
	})
	waitPickerRelease(t, r.released)
	if d.Text() != "private through cancellation\n" || !d.Dirty() {
		t.Fatal("cancel/refusal changed private buffer")
	}
	t.Logf("SSH cancel/refusal UI callbacks: posted=%d delivered=%d", posted.Load(), delivered.Load())
	if posted.Load() > 1000 {
		t.Fatal("connecting redraws flooded the actor queue")
	}
}

func waitPickerRelease(t *testing.T, done <-chan struct{}) {
	t.Helper()
	if done == nil {
		t.Fatal("connection release was not scheduled")
	}
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("picker connection lease did not release")
	}
}

func TestRemotePickerHostsFilterAndEscapeKeepPrivateBuffer(t *testing.T) {
	a, _, d, tt, _ := keyEditor(t)
	d.SetText("private before picker\n")
	a.settings.AddRecent(remote.Path("recent-box.invalid", "/srv/app"))
	if !a.runCommand("remote.connect") {
		t.Fatal("connect command missing")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if a.remotePick == nil || !tt.HasText("recent-box.invalid") {
		t.Fatal("recent host not listed", tt.Texts())
	}
	tt.Type("someone@typed.invalid")
	tt.Frame()
	if !tt.HasText("Connect to someone@typed.invalid") {
		t.Fatal("typed host is not offered", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.remotePick != nil || d.Text() != "private before picker\n" || !d.Dirty() {
		t.Fatal("Escape did not preserve original editor")
	}
}

func TestRemotePickerFolderKeysOpenAndCancelKeepProjectConnection(t *testing.T) {
	h := sshtest.Start(t)
	host, raw, _ := remote.Split(h.Dir)
	if _, err := workspace.Git(h.Dir, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"picker-visible", ".picker-hidden"} {
		if err := vfs.MkdirAll(remote.Path(host, path.Join(raw, name))); err != nil {
			t.Fatal(err)
		}
	}
	a, _, original, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	original.SetText("source private\n")
	v := a.watchSSH(host)
	t.Cleanup(func() { a.closeRemotePicker(); v.unsubscribe(); waitPickerRelease(t, v.released) })
	a.activateFolder(h.Dir, false)
	if !a.runCommand("remote.openFolder") {
		t.Fatal("remote-folder command missing")
	}
	pump(func() bool { return a.remotePick != nil && a.remotePick.stage == pickFolder })
	r := a.remotePick
	tt.Advance(200 * time.Millisecond)
	r.query = raw + "/"
	pump(func() bool { return !r.listing && r.dir == raw })
	if !slices.Contains(a.pickRows(), "picker-visible") || slices.Contains(a.pickRows(), ".picker-hidden") {
		t.Fatal("folder listing/hidden default differs", a.pickRows())
	}
	if shot := os.Getenv("MANA_REMOTE_PICKER_SHOT"); shot != "" {
		tt.Frame()
		file, err := os.Create(shot)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal("picker screenshot", err, closeErr)
		}
	}
	r.query = raw + "/picker-v"
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	pump(func() bool { return r.query == path.Join(raw, "picker-visible")+"/" })
	if r.query != path.Join(raw, "picker-visible")+"/" {
		t.Fatal("Tab did not enter unique folder", r.query, a.pickRows())
	}
	a.pickFolderRow(1)
	if r.query != raw+"/" {
		t.Fatal("parent row did not return to root", r.query)
	}
	r.query = raw + "/.git/"
	a.pickFolderRow(0)
	pump(func() bool { return !a.busy && !r.checking && r.err != "" })
	if a.project != h.Dir || !strings.Contains(strings.ToLower(r.err), "metadata") {
		t.Fatal("metadata folder was not protected", r.err, a.project)
	}
	a.closeRemotePicker()
	waitPickerRelease(t, r.released)
	if !h.Conn.Connected() {
		t.Fatal("cancelling picker disconnected existing project")
	}
	if _, err := h.Conn.Run(nil, `printf still-connected`); err != nil {
		t.Fatal("project connection unusable after picker cancel", err)
	}
	a.openRemoteFolder()
	pump(func() bool { return a.remotePick != nil && a.remotePick.stage == pickFolder })
	r = a.remotePick
	target := path.Join(raw, "picker-visible")
	r.query = target + "/"
	a.pickFolderRow(0)
	pump(func() bool { return a.remotePick == nil && !a.busy && a.project == remote.Path(host, target) })
	waitPickerRelease(t, r.released)
	if !h.Conn.Connected() || original.Text() != "source private\n" || !original.Dirty() {
		t.Fatal("opening folder lost existing connection or private buffer")
	}
	v.unsubscribe()
	waitPickerRelease(t, v.released)
	if h.Conn.Connected() {
		t.Fatal("final project lease was not released")
	}
}

func TestRemotePickerDropsClosedListingReply(t *testing.T) {
	h := sshtest.Start(t)
	host, raw, _ := remote.Split(h.Dir)
	a, _, _, _, _ := keyEditor(t)
	v := a.watchSSH(host)
	t.Cleanup(func() { a.closeRemotePicker(); v.unsubscribe(); waitPickerRelease(t, v.released) })
	q := make(chan func(), 32)
	a.dispatch = func(fn func()) { q <- fn }
	h.Conn.Acquire()
	r := &remotePicker{open: true, stage: pickFolder, conn: h.Conn, unsub: func() {}, query: raw + "/"}
	a.remotePick = r
	a.listPick()
	var reply func()
	select {
	case reply = <-q:
	case <-time.After(20 * time.Second):
		t.Fatal("real remote listing did not return")
	}
	a.closeRemotePicker()
	waitPickerRelease(t, r.released)
	a.openRemotePicker()
	current := a.remotePick
	reply()
	if a.remotePick != current || current == nil || current.stage != pickHost || current.dir != "" || current.listing {
		t.Fatal("closed picker reply mutated replacement picker")
	}
	if !h.Conn.Connected() {
		t.Fatal("closed listing released project connection")
	}
}
