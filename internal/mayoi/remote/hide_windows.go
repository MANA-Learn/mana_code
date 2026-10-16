//go:build windows

package remote

import (
	"os/exec"
	"syscall"
)

func hideSSH(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
