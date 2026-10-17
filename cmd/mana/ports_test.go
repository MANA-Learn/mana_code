package main

import (
	"github.com/egoist/mygo/ui"
	"io"
	"mana/internal/sshtest"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestPortPromptRetainsHostAndTerminalLinkPaths(t *testing.T) {
	h := sshtest.Start(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "port UI") }))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	q := make(chan func(), 2048)
	a := &application{project: h.Dir, dispatch: func(fn func()) { q <- fn }}
	defer func() {
		for _, f := range a.files {
			f.close()
		}
		for _, v := range a.sshHosts {
			v.unsubscribe()
		}
		for _, f := range h.Conn.Forwards() {
			f.Close()
		}
	}()
	tt := ui.NewTester(a.view, 960, 800)
	if !a.runCommand("remote.forwardPort") {
		t.Fatal("forward command unavailable")
	}
	tt.Frame()
	tt.Type("65536")
	if e := tt.Click("Forward port"); e != nil {
		t.Fatal(e)
	}
	if a.portPrompt == nil || a.portPrompt.err == "" || len(h.Conn.Forwards()) != 0 {
		t.Fatal("invalid port created a forward")
	}
	// Switching project while the dialog is open must not change its target.
	a.project = t.TempDir()
	a.portPrompt.value = strconv.Itoa(port)
	tt.Frame()
	if e := tt.Click("Forward port"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if a.portPrompt != nil || len(h.Conn.Forwards()) != 1 {
		t.Fatal("dialog lost captured host", a.status)
	}
	forward := h.Conn.Forwards()[0]
	client := &http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, Timeout: 8 * time.Second}
	res, e := client.Get(forward.URL())
	if e != nil {
		t.Fatal(e)
	}
	data, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if string(data) != "port UI" {
		t.Fatal("dialog did not create real SSH forward")
	}
	for _, host := range []string{"localhost", "127.0.0.1", "0.0.0.0", "[::1]"} {
		to, ok := a.localLink(h.Conn.Host, "https://"+host+":"+strconv.Itoa(port)+"/a%20b?q=one#part")
		u, e := url.Parse(to)
		if !ok || e != nil || u.Port() != strconv.Itoa(forward.Local) || u.EscapedPath() != "/a%20b" || u.RawQuery != "q=one" || u.Fragment != "part" {
			t.Fatal("terminal link lost URL components", to, e)
		}
	}
	for _, link := range []string{"https://example.com:3000/path", "file:///tmp/test", "http://localhost/path"} {
		if _, ok := a.localLink(h.Conn.Host, link); ok {
			t.Fatal("non-forwardable link changed", link)
		}
	}
	if len(h.Conn.Forwards()) != 1 {
		t.Fatal("link rewriting duplicated forward")
	}
	h.Conn.Disconnect()
	if !a.remoteTerminalLink(h.Dir, "http://localhost:"+strconv.Itoa(port)+"/path") {
		t.Fatal("offline remote link fell through to local browser service")
	}
}
