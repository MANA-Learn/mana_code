package remote_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"mana/internal/mayoi/remote"
	"mana/internal/sshtest"
)

func TestRealSSHForwardConcurrentReconnectAndStop(t *testing.T) {
	h := sshtest.Start(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "forwarded "+r.URL.RequestURI()) }))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	for _, invalid := range []int{-1, 0, 65536} {
		if _, e := h.Conn.Forward(invalid); e == nil {
			t.Fatal("invalid port accepted", invalid)
		}
	}
	var wg sync.WaitGroup
	results := make(chan *remote.Forward, 12)
	errors := make(chan error, 12)
	for range 12 {
		wg.Go(func() { f, e := h.Conn.Forward(port); results <- f; errors <- e })
	}
	wg.Wait()
	close(results)
	close(errors)
	for e := range errors {
		if e != nil {
			t.Fatal(e)
		}
	}
	var forward *remote.Forward
	for f := range results {
		if forward == nil {
			forward = f
		}
		if forward != f {
			t.Fatal("concurrent forwarding created duplicates")
		}
	}
	defer forward.Close()
	if len(h.Conn.Forwards()) != 1 || forward.Local == port {
		t.Fatal("occupied port fallback or deduplication failed")
	}
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
	request := func() {
		t.Helper()
		res, e := client.Get(forward.URL() + "/中文?q=ok")
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(res.Body)
		res.Body.Close()
		if e != nil || string(data) != "forwarded /%E4%B8%AD%E6%96%87?q=ok" {
			t.Fatalf("forward response %q, %v", data, e)
		}
	}
	request()
	h.Conn.Disconnect()
	if _, e := client.Get(forward.URL()); e == nil {
		t.Fatal("offline forward still reached server")
	}
	h.Conn.Connect()
	deadline := time.Now().Add(20 * time.Second)
	for !h.Conn.Connected() {
		if time.Now().After(deadline) {
			t.Fatal("reconnect timed out")
		}
		time.Sleep(20 * time.Millisecond)
	}
	request()
	active, e := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", fmtPort(forward.Local)), 3*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	defer active.Close()
	forward.Close()
	forward.Close()
	active.SetReadDeadline(time.Now().Add(3 * time.Second))
	var one [1]byte
	if _, e = active.Read(one[:]); e == nil {
		t.Fatal("closed forward retained active connection")
	} else if ne, ok := e.(net.Error); ok && ne.Timeout() {
		t.Fatal("stopping forward did not close accepted connection")
	}
	if len(h.Conn.Forwards()) != 0 || h.Conn.LocalPort(port) != 0 {
		t.Fatal("closed port remains listed")
	}
	if conn, e := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", fmtPort(forward.Local)), time.Second); e == nil {
		conn.Close()
		t.Fatal("closed forward still listening")
	}
}

func fmtPort(port int) string { return strconv.Itoa(port) }
