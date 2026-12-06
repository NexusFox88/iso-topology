//go:build !windows && !js && !plan9

package main

import (
	"os/exec"
	"syscall"
)

func detachStudio(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
