//go:build mana_resource_profile

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package main

// Opt-in local diagnostic build only. No listener, forced collection, or change
// to the ordinary application build. The harness sets the directory on the
// owner process alone; forwarded CLI processes do not inherit this opt-in.
import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

var resourceProfileDirectory string

func init() {
	dir := os.Getenv("MANA_RESOURCE_PROFILE_DIR")
	// A terminal launched by the owner must not start another collector in the
	// same directory. The flag belongs to this process, not its descendants.
	_ = os.Unsetenv("MANA_RESOURCE_PROFILE_DIR")
	if dir == "" {
		return
	}
	resourceProfileDirectory = dir
	if err := os.Mkdir(dir, 0700); err != nil {
		panic(fmt.Errorf("diagnostic directory must be new: %w", err))
	}
	go func() {
		if err := collectResourceProfiles(dir); err != nil {
			_ = os.WriteFile(filepath.Join(dir, "error.txt"), []byte(err.Error()), 0600)
		}
	}()
}

func collectResourceProfiles(dir string) error {
	f, err := os.OpenFile(filepath.Join(dir, "go-memory.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	start := time.Now()
	nextProfile := time.Duration(0)
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		elapsed := time.Since(start)
		row := struct {
			ElapsedSeconds  float64
			PID, Goroutines int
			Mem             runtime.MemStats
		}{elapsed.Seconds(), os.Getpid(), runtime.NumGoroutine(), m}
		if err := json.NewEncoder(f).Encode(row); err != nil {
			return err
		}
		label := ""
		request := filepath.Join(dir, "snapshot.request")
		if b, err := os.ReadFile(request); err == nil {
			label = strings.TrimSpace(string(b))
			if label == "" || strings.IndexFunc(label, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') }) >= 0 {
				return fmt.Errorf("invalid diagnostic snapshot label")
			}
			if err := os.Remove(request); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		if elapsed >= nextProfile || label != "" {
			if label == "" {
				label = fmt.Sprintf("periodic-%06d", int(elapsed.Seconds()))
			}
			p, err := os.OpenFile(filepath.Join(dir, label+".heap"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			err = pprof.WriteHeapProfile(p)
			closeErr := p.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			g, err := os.OpenFile(filepath.Join(dir, label+".goroutines"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			err = pprof.Lookup("goroutine").WriteTo(g, 2)
			closeErr = g.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			if err := os.WriteFile(filepath.Join(dir, label+".ready"), []byte("unforced heap profile\n"), 0600); err != nil {
				return err
			}
			nextProfile = elapsed + 5*time.Minute
		}
		<-ticker.C
	}
}
