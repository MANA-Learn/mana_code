//go:build !windows

package sshtest

import "os/exec"

func hide(c *exec.Cmd)            {}
func secureKey(path string) error { return nil }
