package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func demoSmokeAckCommand(cmd []string) []string {
	if runtime.GOOS == "windows" {
		return append(cmd, "-WaitForSmokeAck")
	}
	return append(cmd, "--wait-for-smoke-ack")
}

// Test acknowledgements live outside the repository, so they never change
// the diff/checkpoint being verified. The caller uses a fresh isolated Store.
func demoSmokeAckPath(dir string) string {
	return filepath.Join(filepath.Dir(filepath.Dir(dir)), "native-smoke-acks", filepath.Base(dir))
}

func waitDemoSmokeAck(dir string, budget time.Duration) error {
	deadline := time.Now().Add(budget)
	for {
		if _, err := os.Stat(demoSmokeAckPath(dir)); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("native smoke diff acknowledgement timed out")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
