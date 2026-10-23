// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Standalone, opt-in runner for a prebuilt local macOS update fixture.
// It uses the real application's existing diagnostic driver and updater.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

type config struct {
	Address, PublicKey string
	InstalledFiles     map[string]string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Mac update validation FAIL:", err)
		os.Exit(1)
	}
}

func run() error {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "amd64" {
		return errors.New("this fixture requires an Intel Mac")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	root := filepath.Dir(exe)
	var cfg config
	if err = readJSON(filepath.Join(root, "fixture.json"), &cfg); err != nil {
		return err
	}
	// Build-time feed matches this loopback-only address. Never bind all interfaces.
	host, port, err := net.SplitHostPort(cfg.Address)
	if err != nil || host != "127.0.0.1" || port == "0" || port == "" {
		return errors.New("invalid loopback fixture address")
	}
	archive, err := os.ReadFile(filepath.Join(root, "release", "mana.tar.gz"))
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err = readJSON(filepath.Join(root, "release", "update-darwin-amd64.json"), &manifest); err != nil {
		return err
	}
	if err = verifyArchive(archive, manifest, cfg.PublicKey); err != nil {
		return err
	}
	if len(cfg.InstalledFiles) == 0 {
		return errors.New("missing expected complete distribution")
	}
	listener, err := net.Listen("tcp4", cfg.Address)
	if err != nil {
		return fmt.Errorf("local fixture port unavailable (no app started): %w", err)
	}
	defer listener.Close()
	manifest["url"] = "http://" + cfg.Address + "/mana.tar.gz"
	var checks, downloads atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/update.json", func(w http.ResponseWriter, r *http.Request) {
		checks.Add(1)
		_ = json.NewEncoder(w).Encode(manifest)
	})
	mux.HandleFunc("/mana.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		_, _ = w.Write(archive)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	base, err := os.MkdirTemp("", "mana-mac-update-")
	if err != nil {
		return err
	}
	base, err = filepath.EvalSymlinks(base)
	if err != nil {
		return err
	}
	fmt.Println("Retained report directory:", base)
	bundle := filepath.Join(base, "install", "MANA Code.app")
	if err = copyTree(filepath.Join(root, "old", "MANA Code.app"), bundle); err != nil {
		return err
	}
	report := filepath.Join(base, "report.json")
	cmd := exec.Command(filepath.Join(bundle, "Contents", "MacOS", "mana"), "--state", filepath.Join(base, "state"), "--smoke-update-report", report)
	cmd.Dir = base
	log, err := os.Create(filepath.Join(base, "process.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	cleanup, groupGone, err := startOwned(cmd)
	if err != nil {
		return err
	}
	defer cleanup()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	var result map[string]any
	for {
		if readJSON(report, &result) == nil {
			break
		}
		select {
		case <-ctx.Done():
			return errors.New("native update report timed out; inspect retained process.log and progress report")
		case <-time.After(100 * time.Millisecond):
		}
	}
	if err = verifyResult(result); err != nil {
		return err
	}
	select {
	case err = <-exited:
		if err != nil {
			return fmt.Errorf("original process exit: %w", err)
		}
	case <-ctx.Done():
		return errors.New("original process did not exit")
	}
	var quit struct {
		PID       int  `json:"pid"`
		Completed bool `json:"quit_completed"`
	}
	for {
		if readJSON(report+".new-quit.json", &quit) == nil && quit.Completed && float64(quit.PID) == result["new_pid"] && groupGone() {
			break
		}
		select {
		case <-ctx.Done():
			return errors.New("replacement quit callbacks or owned process cleanup missing")
		case <-time.After(100 * time.Millisecond):
		}
	}
	if err = verifyFiles(bundle, cfg.InstalledFiles); err != nil {
		return err
	}
	if checks.Load() < 1 || downloads.Load() != 1 {
		return fmt.Errorf("unexpected feed/download counts: %d/%d", checks.Load(), downloads.Load())
	}
	result["feed_requests"], result["archive_downloads"] = checks.Load(), downloads.Load()
	result["complete_distribution_verified"], result["owned_process_group_empty"] = true, true
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(base, "complete.json"), data, 0600); err != nil {
		return err
	}
	fmt.Println(string(data))
	fmt.Println("Native macOS signed update/relaunch PASS. Reports:", base)
	return nil
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func verifyArchive(data []byte, m map[string]any, public string) error {
	key, e1 := base64.StdEncoding.DecodeString(public)
	sig, e2 := base64.StdEncoding.DecodeString(fmt.Sprint(m["signature"]))
	digest := sha256.Sum256(data)
	if e1 != nil || e2 != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, digest[:], sig) || m["size"] != float64(len(data)) || m["version"] != "0.42.1" {
		return errors.New("fixture signed archive/key/size/version mismatch")
	}
	return nil
}

func verifyResult(r map[string]any) error {
	for _, key := range []string{"passed", "NativeWindow", "DirtyQuitBlocked", "CancelKeptBuffer", "SavedBeforeRelaunch", "LockReleasedBeforeRelaunch"} {
		if r[key] != true {
			return fmt.Errorf("missing native update proof %s: %v", key, r["error"])
		}
	}
	old, ok1 := r["old_pid"].(float64)
	newPID, ok2 := r["new_pid"].(float64)
	if !ok1 || !ok2 || old <= 0 || newPID <= 0 || old == newPID || r["version"] != "0.42.1" {
		return errors.New("replacement PID/version not proven")
	}
	return nil
}

func copyTree(source, destination string) error {
	return filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(destination, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular fixture file: %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, info.Mode().Perm())
	})
}

func verifyFiles(root string, expected map[string]string) error {
	seen := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular installed file: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		want, ok := expected[filepath.ToSlash(rel)]
		if !ok {
			return fmt.Errorf("unexpected installed file: %s", rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(digest[:]), want) {
			return fmt.Errorf("installed file mismatch: %s", rel)
		}
		seen++
		return nil
	})
	if err == nil && seen != len(expected) {
		return errors.New("installed distribution files missing")
	}
	return err
}
