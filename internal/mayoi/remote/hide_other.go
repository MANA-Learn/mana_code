//go:build !windows

package remote

import "os/exec"

func hideSSH(c *exec.Cmd) {}
