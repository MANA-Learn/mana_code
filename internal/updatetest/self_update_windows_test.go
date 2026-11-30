//go:build windows && mana_update_e2e

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Opt-in real-process test; never part of routine go test ./....
package updatetest

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestActualMANASignedUpdateAndRelaunch(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Clean(filepath.Join(wd, "../.."))
	// Use the same explicit candidate as the portable-package/CLI checks.
	// An invalid override must fail rather than silently testing an older build.
	source := os.Getenv("MANA_PACKAGE_TEST_SOURCE")
	if source == "" {
		source = filepath.Join(repo, "build/update-release-stage/windows-amd64")
	}
	source, err = filepath.Abs(source)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		t.Fatalf("complete update-test distribution required at %s: %v", source, err)
	}
	t.Log("Distribution resources:", source)
	base, err := os.MkdirTemp(filepath.Join(repo, "build"), "self-update-real-")
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Retained test artifacts:", base)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	public := base64.StdEncoding.EncodeToString(pub)
	var manifest map[string]any
	var archive []byte
	var checks, downloads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/update.json":
			checks.Add(1)
			_ = json.NewEncoder(w).Encode(manifest)
		case "/mana.tar.gz":
			downloads.Add(1)
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	feed := srv.URL + "/update.json"
	run := func(args []string, env []string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %s: %v\n%s", args[0], err, out)
		}
	}
	copyTree := func(destination string) {
		t.Helper()
		err := filepath.WalkDir(source, func(path string, d os.DirEntry, err error) error {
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
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, data, 0644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	install, newSource := filepath.Join(base, "install"), filepath.Join(base, "new-source")
	for i, dir := range []string{install, newSource} {
		copyTree(dir)
		version := []string{"0.42.0", "0.42.1"}[i]
		flags := "-s -w -H windowsgui -X main.releaseVersion=" + version + " -X github.com/egoist/mygo.production=1 -X github.com/egoist/mygo.packageUpdateFeed=" + feed + " -X github.com/egoist/mygo.packageUpdateKey=" + public
		run([]string{"build", "-tags", "mana_bundled,mana_update_smoke", "-trimpath", "-ldflags", flags, "-o", filepath.Join(dir, "MANA.exe"), "./cmd/mana"}, nil)
		meta, _ := json.Marshal(map[string]any{"version": version, "target": "windows-amd64", "production": true, "updateFeed": feed, "updatePublicKey": public})
		if err := os.WriteFile(filepath.Join(dir, "BUILD-INFO.json"), meta, 0644); err != nil {
			t.Fatal(err)
		}
	}
	newBinary, err := os.ReadFile(filepath.Join(newSource, "MANA.exe"))
	if err != nil {
		t.Fatal(err)
	}
	wantHash := sha256.Sum256(newBinary)
	output := filepath.Join(base, "release")
	run([]string{"run", "github.com/egoist/mygo/cmd/mana-update-release", "-source", newSource, "-output", output, "-target", "windows-amd64", "-version", "0.42.1", "-public-key", public, "-archive-url", "https://example.invalid/mana.tar.gz"}, []string{"MANA_UPDATE_PRIVATE_KEY=" + base64.StdEncoding.EncodeToString(priv)})
	data, err := os.ReadFile(filepath.Join(output, "update-windows-amd64.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	manifest["url"] = srv.URL + "/mana.tar.gz"
	archive, err = os.ReadFile(filepath.Join(output, "mana.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(job)
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(base, "report.json")
	cmd := exec.Command(filepath.Join(install, "MANA.exe"), "--state", filepath.Join(base, "state"), "--smoke-update-report", report)
	cmd.Dir = base
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	log, err := os.Create(filepath.Join(base, "process.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		_ = cmd.Process.Kill()
		t.Fatal(err)
	}
	err = windows.AssignProcessToJobObject(job, process)
	windows.CloseHandle(process)
	if err != nil {
		_ = cmd.Process.Kill()
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	var result map[string]any
	for {
		if data, err := os.ReadFile(report); err == nil && json.Unmarshal(data, &result) == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("native report timeout; artifacts retained at", base)
		case <-time.After(200 * time.Millisecond):
		}
	}
	if result["passed"] != true {
		t.Fatalf("actual self update failed: %s\nartifacts: %s", result["error"], base)
	}
	for _, key := range []string{"NativeWindow", "DirtyQuitBlocked", "CancelKeptBuffer", "SavedBeforeRelaunch", "LockReleasedBeforeRelaunch"} {
		if result[key] != true {
			t.Fatal("missing actual native proof", key, result)
		}
	}
	if result["version"] != "0.42.1" || result["new_pid"] == result["old_pid"] {
		t.Fatal("new version/process was not proven", result)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Fatal("old process", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("old process did not exit")
	}
	// Wait for the replacement and its owned helpers to leave the same Job.
	type accounting struct {
		User, Kernel, PeriodUser, PeriodKernel int64
		Faults, Total, Active, Terminated      uint32
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		var a accounting
		if err := windows.QueryInformationJobObject(job, windows.JobObjectBasicAccountingInformation, uintptr(unsafe.Pointer(&a)), uint32(unsafe.Sizeof(a)), nil); err != nil {
			t.Fatal(err)
		}
		if a.Active == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("owned replacement process did not quit")
		}
		time.Sleep(100 * time.Millisecond)
	}
	installed, err := os.ReadFile(filepath.Join(install, "MANA.exe"))
	if _, err := os.Stat(report + ".new-quit.json"); err != nil {
		t.Fatal("replacement did not complete native quit callbacks", err)
	}
	if err != nil || sha256.Sum256(installed) != wantHash {
		t.Fatal("installed program is not the signed replacement", err)
	}
	if checks.Load() < 1 || downloads.Load() != 1 {
		t.Fatal("unexpected actual feed/download counts", checks.Load(), downloads.Load())
	}
	for _, name := range []string{"ghostty-vt.dll", "licenses/Mayoi-LICENSE.txt", "licenses/ghostty-LICENSE.txt"} {
		a, e := os.ReadFile(filepath.Join(install, name))
		b, e2 := os.ReadFile(filepath.Join(newSource, name))
		if e != nil || e2 != nil || string(a) != string(b) {
			t.Fatal("runtime/license mismatch", name)
		}
	}
	summary := fmt.Sprintf("old PID %v -> new PID %v, version %v, checks=%d downloads=%d; native install/relaunch PASS\n", result["old_pid"], result["new_pid"], result["version"], checks.Load(), downloads.Load())
	if err := os.WriteFile(filepath.Join(base, "complete.txt"), []byte(summary), 0600); err != nil {
		t.Fatal(err)
	}
	t.Log(strings.TrimSpace(summary))
}
