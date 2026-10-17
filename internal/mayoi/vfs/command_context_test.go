package vfs_test

import (
	"bufio"
	"context"
	"fmt"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestVFSCommandChild(t *testing.T) {
	if os.Getenv("MANA_VFS_COMMAND_CHILD") != "1" {
		return
	}
	fmt.Println("ready")
	time.Sleep(30 * time.Second)
	os.Exit(0)
}

func cancelAfterReady(t *testing.T, cmd *exec.Cmd, cancel context.CancelFunc) {
	t.Helper()
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	ready := make(chan string, 1)
	go func() { s, _ := bufio.NewReader(stdout).ReadString('\n'); ready <- s }()
	select {
	case s := <-ready:
		if s != "ready\n" {
			t.Fatal("child not ready", s)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("child startup timed out")
	}
	cancel()
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	select {
	case e := <-finished:
		if e == nil {
			t.Fatal("canceled command completed successfully")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("cancellation did not end owned child process")
	}
}

func TestCommandContextStopsLocalOwnedProcess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, release, e := vfs.CommandContext(ctx, t.TempDir(), []string{"MANA_VFS_COMMAND_CHILD=1"}, nil, os.Args[0], "-test.run=^TestVFSCommandChild$")
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	cancelAfterReady(t, cmd, cancel)
}

func TestCommandContextStopsSSHClientWithoutDisconnectingHost(t *testing.T) {
	h := sshtest.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, release, e := vfs.CommandContext(ctx, h.Dir, nil, nil, "sh", "-c", "printf 'ready\\n'; sleep 30")
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	cancelAfterReady(t, cmd, cancel)
	if !h.Conn.Connected() {
		t.Fatal("canceling one query disconnected shared host")
	}
}
