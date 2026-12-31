//go:build !windows

package telemetry

import "os/exec"

func configureChild(*exec.Cmd) {}
