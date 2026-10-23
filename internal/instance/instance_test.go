package instance

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestOwnerForwardCloseAndReacquire(t *testing.T) {
	root := t.TempDir()
	s, forwarded, err := Acquire(root, Request{})
	if err != nil || forwarded || s == nil {
		t.Fatal("owner", forwarded, err)
	}
	t.Cleanup(s.Close)
	r := Request{Paths: []string{filepath.Join(root, "a b'$(literal).go")}}
	r.Position = &Position{Path: r.Paths[0], Line: 12, Column: 3}
	second, forwarded, err := Acquire(root, r)
	if err != nil || !forwarded || second != nil {
		t.Fatal("forward", forwarded, err)
	}
	select {
	case got := <-s.Requests:
		if !reflect.DeepEqual(got, r) {
			t.Fatal("arguments changed", got)
		}
	case <-time.After(time.Second):
		t.Fatal("request missing")
	}
	s.Close()
	next, forwarded, err := Acquire(root, Request{})
	if err != nil || forwarded {
		t.Fatal("reacquire", forwarded, err)
	}
	next.Close()
}
func TestRejectsUnauthenticatedAndRelativeRequests(t *testing.T) {
	s, _, err := Acquire(t.TempDir(), Request{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := net.Dial("tcp4", s.endpoint.Address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	json.NewEncoder(c).Encode(envelope{Token: "wrong", Request: Request{}})
	var reply response
	if err = json.NewDecoder(c).Decode(&reply); err != nil || reply.Error == "" {
		t.Fatal("unauthenticated request accepted", err)
	}
	if err = send(s.endpoint, Request{Paths: []string{"relative.txt"}}); err == nil {
		t.Fatal("relative path accepted")
	}
	select {
	case <-s.Requests:
		t.Fatal("invalid request queued")
	default:
	}
}
func TestKernelLockReleasesAfterProcessExit(t *testing.T) {
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestInstanceProcessHelper$")
	cmd.Env = append(os.Environ(), "MANA_INSTANCE_HELPER="+root)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	ready := make(chan string, 1)
	go func() { line, _ := bufio.NewReader(pipe).ReadString('\n'); ready <- line }()
	select {
	case line := <-ready:
		if line != "ready\n" {
			t.Fatal("child not ready", line)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("child timeout")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	cmd.Wait()
	s, forwarded, err := Acquire(root, Request{})
	if err != nil || forwarded {
		t.Fatal("stale ownership after death", forwarded, err)
	}
	s.Close()
}
func TestInstanceProcessHelper(t *testing.T) {
	root := os.Getenv("MANA_INSTANCE_HELPER")
	if root == "" {
		return
	}
	s, _, err := Acquire(root, Request{})
	if err != nil {
		os.Exit(2)
	}
	defer s.Close()
	os.Stdout.WriteString("ready\n")
	<-s.Done
}
