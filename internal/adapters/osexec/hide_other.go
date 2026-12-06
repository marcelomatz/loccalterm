//go:build !windows

package osexec

import "os/exec"

func hideWindow(*exec.Cmd) {}
