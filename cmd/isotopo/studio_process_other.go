//go:build js || plan9

package main

import "os/exec"

func detachStudio(cmd *exec.Cmd) {}
