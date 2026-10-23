// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Install/uninstall and path cases adapt pinned Mayoi internal/cli/cli_test.go.
package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestInstallAndUninstallRetainForeignCommands(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	exe := filepath.Join(root, "MANA Code's app", "mana")
	os.MkdirAll(filepath.Dir(exe), 0700)
	os.WriteFile(exe, []byte("fixture"), 0700)
	p, err := Install([]string{first, second}, exe)
	if err != nil || p != filepath.Join(first, "mana") {
		t.Fatal("install", p, err)
	}
	if info, err := os.Stat(p); err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
		t.Fatal("executable mode", err)
	}
	if _, err = Install([]string{first}, exe); err != nil {
		t.Fatal("reinstall", err)
	}
	os.MkdirAll(second, 0700)
	foreign := filepath.Join(second, "mana")
	os.WriteFile(foreign, []byte("another program"), 0700)
	if _, err = Install([]string{second}, exe); err == nil {
		t.Fatal("foreign command overwritten")
	}
	removed, err := Uninstall([]string{first, second})
	if err != nil || !slices.Equal(removed, []string{p}) {
		t.Fatal("uninstall", removed, err)
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "another program" {
		t.Fatal("foreign command changed")
	}
}
func TestDirs(t *testing.T) {
	local := filepath.Join("/home/u", ".local", "bin")
	if got := Dirs("/home/u", []string{"/usr/bin", local}); !slices.Equal(got, []string{local, "/usr/local/bin"}) {
		t.Fatal(got)
	}
	if got := Dirs("/home/u", []string{"/usr/bin"}); !slices.Equal(got, []string{"/usr/local/bin"}) {
		t.Fatal(got)
	}
}

func TestScriptPreservesArgumentsAndWorkingDirectory(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil && runtime.GOOS == "windows" {
		if git, e := exec.LookPath("git"); e == nil {
			candidate := filepath.Join(filepath.Dir(filepath.Dir(git)), "bin", "bash.exe")
			if _, e = os.Stat(candidate); e == nil {
				sh, err = candidate, nil
			}
		}
	}
	if err != nil {
		t.Skip("POSIX shell is not installed")
	}
	root := t.TempDir()
	exe := filepath.Join(root, "MANA Code's app", "mana-fixture.sh")
	os.MkdirAll(filepath.Dir(exe), 0700)
	if err = os.WriteFile(exe, []byte("#!/bin/sh\nprintf '%s\\0' \"$(pwd -P)\" \"$@\" >\"$MANA_TEST_CAPTURE\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	installed, err := Install([]string{filepath.Join(root, "bin")}, filepath.ToSlash(exe))
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"--state", "state with spaces", "--goto", "a b'$(literal).go:12:3", "relative.txt"}
	capture := filepath.Join(root, "argv.bin")
	cmd := exec.Command(sh, append([]string{filepath.ToSlash(installed)}, args...)...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "MANA_TEST_CAPTURE="+filepath.ToSlash(capture))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal("launcher", string(out), err)
	}
	wd := exec.Command(sh, "-c", "pwd -P")
	wd.Dir = root
	wantDir, err := wd.Output()
	if err != nil {
		t.Fatal(err)
	}
	want := append([]string{strings.TrimSpace(string(wantDir))}, args...)
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, _ := os.ReadFile(capture)
		if strings.HasSuffix(string(data), "\x00") {
			got := strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
			if slices.Equal(got, want) {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("launcher changed arguments or cwd: %q", data)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type memoryPath struct {
	value PathValue
	fail  bool
}

func (p *memoryPath) Read() (PathValue, error) { return p.value, nil }
func (p *memoryPath) Write(v PathValue) error {
	if p.fail {
		return errors.New("fixture write denied")
	}
	p.value = v
	return nil
}
func cliExe(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "应用 MANA's app", "MANA.exe")
	os.MkdirAll(filepath.Dir(p), 0700)
	if err := os.WriteFile(p, []byte("fixture executable"), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestWindowsPathOwnershipUpgradeAndUserChanges(t *testing.T) {
	store := &memoryPath{value: PathValue{"%SystemRoot%\\System32;user-first", true}}
	receiptPath := filepath.Join(t.TempDir(), "cli.json")
	exe := cliExe(t)
	if _, err := InstallPath(store, receiptPath, exe); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallPath(store, receiptPath, exe); err != nil {
		t.Fatal(err)
	}
	if strings.Count(store.value.Text, filepath.Dir(exe)) != 1 || !store.value.Expand {
		t.Fatal("duplicate or registry type lost")
	}
	store.value.Text += ";user-added-later"
	newExe := cliExe(t)
	if _, err := InstallPath(store, receiptPath, newExe); err != nil {
		t.Fatal(err)
	}
	if hasDir(store.value.Text, filepath.Dir(exe)) || !hasDir(store.value.Text, filepath.Dir(newExe)) {
		t.Fatal("upgrade did not migrate owned entry")
	}
	if _, err := UninstallPath(store, receiptPath); err != nil {
		t.Fatal(err)
	}
	if store.value.Text != "%SystemRoot%\\System32;user-first;user-added-later" || !store.value.Expand {
		t.Fatal("uninstall changed user PATH", store.value)
	}
}
func TestWindowsPathPreexistingAndFailureStayUnchanged(t *testing.T) {
	exe := cliExe(t)
	path := filepath.Dir(exe)
	store := &memoryPath{value: PathValue{path + ";other", false}}
	receiptPath := filepath.Join(t.TempDir(), "cli.json")
	if _, err := InstallPath(store, receiptPath, exe); err != nil {
		t.Fatal(err)
	}
	if _, err := UninstallPath(store, receiptPath); err != nil {
		t.Fatal(err)
	}
	if store.value.Text != path+";other" || store.value.Expand {
		t.Fatal("preexisting PATH was removed")
	}
	store.value = PathValue{"unrelated", false}
	store.fail = true
	if _, err := InstallPath(store, receiptPath, exe); err == nil {
		t.Fatal("failure accepted")
	}
	if store.value.Text != "unrelated" {
		t.Fatal("failed registry write changed PATH")
	}
	if _, err := os.Stat(receiptPath); !os.IsNotExist(err) {
		t.Fatal("failed install left ownership receipt")
	}
	os.WriteFile(receiptPath, []byte("foreign file"), 0600)
	store.fail = false
	if _, err := InstallPath(store, receiptPath, exe); err == nil {
		t.Fatal("foreign receipt overwritten")
	}
}

type changingPath struct {
	memoryPath
	reads int
}

func (p *changingPath) Read() (PathValue, error) {
	p.reads++
	if p.reads == 2 {
		p.value.Text += ";concurrent-user-entry"
	}
	return p.value, nil
}
func TestWindowsPathRejectsDetectedConcurrentUserChange(t *testing.T) {
	store := &changingPath{memoryPath: memoryPath{value: PathValue{"original", true}}}
	receiptPath := filepath.Join(t.TempDir(), "cli.json")
	if _, err := InstallPath(store, receiptPath, cliExe(t)); err == nil {
		t.Fatal("concurrent PATH change was overwritten")
	}
	if store.value.Text != "original;concurrent-user-entry" {
		t.Fatal("user change lost")
	}
	if _, err := os.Stat(receiptPath); !os.IsNotExist(err) {
		t.Fatal("failed install retained new receipt")
	}
}

func TestWindowsPathRetainsEmptyEntries(t *testing.T) {
	original := PathValue{";first;;", true}
	store := &memoryPath{value: original}
	r := filepath.Join(t.TempDir(), "cli.json")
	if _, err := InstallPath(store, r, cliExe(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := UninstallPath(store, r); err != nil {
		t.Fatal(err)
	}
	if store.value != original {
		t.Fatal("empty PATH entries were changed", store.value)
	}
}

type receiptChangingPath struct {
	memoryPath
	change func()
}

func (p *receiptChangingPath) Write(value PathValue) error {
	p.value = value
	if p.change != nil {
		p.change()
	}
	return nil
}
func TestWindowsUninstallRetainsNewOwnershipReceipt(t *testing.T) {
	store := &receiptChangingPath{memoryPath: memoryPath{value: PathValue{Text: "user-original"}}}
	r := filepath.Join(t.TempDir(), "cli.json")
	exe := cliExe(t)
	if _, err := InstallPath(store, r, exe); err != nil {
		t.Fatal(err)
	}
	newDir := filepath.Dir(cliExe(t))
	store.change = func() {
		store.value.Text += ";" + newDir
		if err := writeReceipt(r, &receipt{ScriptMark, newDir, true}); err != nil {
			t.Error(err)
		}
	}
	if _, err := UninstallPath(store, r); err == nil {
		t.Fatal("changed ownership was not reported")
	}
	current, err := readReceipt(r)
	if err != nil || current == nil || current.Directory != newDir || !hasDir(store.value.Text, newDir) {
		t.Fatal("new owner receipt or entry was lost", err)
	}
}
