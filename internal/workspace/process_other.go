//go:build !windows

package workspace

import "os/exec"

func hide(c *exec.Cmd) {}
