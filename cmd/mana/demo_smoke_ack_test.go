package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"mana/internal/workspace"
)

// Exercise the actual Windows console helper, rather than only the Go worker
// that is used on macOS/Linux. An unbound PowerShell argument can be ignored.
func TestWindowsDemoHelperWaitsForObservedDiff(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows console helper")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "worktrees", "demo")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init"}, {"-c", "user.name=Smoke", "-c", "user.email=smoke@localhost", "commit", "--allow-empty", "-m", "Demo baseline"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git: %v: %s", err, out)
		}
	}
	a := &application{store: &workspace.Store{Root: root}}
	args, err := a.demoVariantCommand(dir, "A")
	if err != nil {
		t.Fatal(err)
	}
	args = demoSmokeAckCommand(args)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PSModulePath="+filepath.Join(os.Getenv("WINDIR"), "System32", "WindowsPowerShell", "v1.0", "Modules"))
	done := make(chan error, 1)
	go func() {
		out, err := cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("%w: %s", err, out)
		}
		done <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "hello.go")); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatal("helper exited before writing diff", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("helper did not write file")
		}
		time.Sleep(20 * time.Millisecond)
	}
	select {
	case err := <-done:
		t.Fatal("helper ignored acknowledgement switch", err)
	case <-time.After(4 * time.Second):
	}
	ack := demoSmokeAckPath(dir)
	if err := os.MkdirAll(filepath.Dir(ack), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ack, []byte("observed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("helper ignored observed diff")
	}
}

func TestDemoSmokeAckKeepsWorkerAliveUntilExternalAcknowledgement(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "worktrees", "isolated-demo")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- waitDemoSmokeAck(dir, time.Second) }()
	select {
	case err := <-done:
		t.Fatal("worker did not wait for observed diff", err)
	case <-time.After(40 * time.Millisecond):
	}
	path := demoSmokeAckPath(dir)
	if filepath.Dir(path) != filepath.Join(filepath.Dir(filepath.Dir(dir)), "native-smoke-acks") {
		t.Fatal("acknowledgement not outside worktree", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("observed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker ignored acknowledgement")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("acknowledgement polluted worktree", err)
	}
}

func TestDemoSmokeAckHasBoundedFailureWithoutAcknowledgement(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "worktrees", "never-acknowledged")
	if err := waitDemoSmokeAck(dir, 40*time.Millisecond); err == nil {
		t.Fatal("missing acknowledgement treated as success")
	}
}
