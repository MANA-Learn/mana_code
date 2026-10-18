// Copyright (c) 2026 MyGo contributors
// SPDX-License-Identifier: MIT
package terminal

import (
	"github.com/egoist/mygo/plugins/terminal/internal/pty"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestMANADeferredPTYChild(t *testing.T) {
	if os.Getenv("MANA_DEFERRED_PTY_CHILD") != "1" {
		return
	}
	// Keep the child alive after a terminal hangup so cancellation has to
	// observe exit, rather than accidentally passing on a fast shell exit.
	signal.Notify(make(chan os.Signal, 16))
	if err := os.WriteFile(os.Getenv("MANA_DEFERRED_PTY_READY"), []byte("ready"), 0600); err != nil {
		os.Exit(3)
	}
	time.Sleep(time.Minute)
	os.Exit(0)
}

func TestCloseDuringDeferredPTYStartWaitsForRealProcessExit(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	ready := filepath.Join(root, "ready")
	term := &Terminal{done: make(chan struct{})}
	opts := &pty.Options{Path: executable, Args: []string{executable, "-test.run=^TestMANADeferredPTYChild$"}, Dir: root, Env: append(os.Environ(), "MANA_DEFERRED_PTY_CHILD=1", "MANA_DEFERRED_PTY_READY="+ready)}
	started := make(chan *pty.PTY, 1)
	proceed := make(chan struct{})
	var proceedOnce sync.Once
	release := func() { proceedOnce.Do(func() { close(proceed) }) }
	defer func() { term.mu.Lock(); term.closed = true; term.mu.Unlock(); release() }()
	failures := make(chan error, 1)
	go term.startPTY(opts, func(options pty.Options) (*pty.PTY, error) {
		child, err := pty.Start(options)
		if err != nil {
			failures <- err
			return nil, err
		}
		started <- child
		<-proceed
		return child, nil
	})
	var child *pty.PTY
	select {
	case child = <-started:
	case err := <-failures:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("PTY startup timed out")
	}
	t.Cleanup(func() {
		select {
		case <-child.Exited():
		default:
			child.Kill()
		}
		child.Close()
		child.Wait()
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			release()
			t.Fatal("child did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Simulate Close after spawn began and before its PTY was published.
	term.mu.Lock()
	term.closed = true
	term.mu.Unlock()
	release()
	select {
	case <-term.Done():
	case <-time.After(6 * time.Second):
		t.Fatal("closed terminal never completed")
	}
	select {
	case <-child.Exited():
	default:
		t.Fatal("Done preceded process exit")
	}
}
