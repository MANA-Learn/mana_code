// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os/exec"
	"syscall"
)

func startOwned(cmd *exec.Cmd) (func(), func() bool, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	group := cmd.Process.Pid
	gone := func() bool { return syscall.Kill(-group, 0) == syscall.ESRCH }
	return func() {
		if !gone() {
			_ = syscall.Kill(-group, syscall.SIGKILL)
		}
	}, gone, nil
}
