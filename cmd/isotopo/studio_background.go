package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const studioReadyEnv = "ISOTOPO_STUDIO_READY_FILE"

type studioReady struct {
	PID    int    `json:"pid"`
	URL    string `json:"url"`
	Source string `json:"source"`
}

func studioCommand(args []string, out io.Writer) error {
	background := false
	prepare := prepareStudio
	var files []string
	for _, arg := range args {
		if arg == "--background" {
			background = true
		} else if arg == "--blank" {
			prepare = prepareBlankStudio
		} else if arg == "--help" || arg == "-h" {
			_, err := fmt.Fprintln(out, "Usage: isotopo studio [--background] [file.yaml|file.d2|project.isotopo.json]\n       isotopo studio [--background] --blank [new.yaml] (creates cloud.yaml by default)\nDefault: foreground server. --background: independent local process, URL, PID and stop command.\nISOTOPO_PORT sets the port (default 8731); existing listeners are never replaced.")
			return err
		} else if strings.HasPrefix(arg, "--") {
			return fmt.Errorf("unknown Studio option %q; use isotopo studio --help", arg)
		} else {
			files = append(files, arg)
		}
	}
	file, err := prepare(files)
	if err != nil {
		return err
	}
	if background {
		return startBackgroundStudio(file, out)
	}
	return serveFile(file)
}

func startBackgroundStudio(file string, out io.Writer) error {
	file, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	// Check input before spawning; never silently create a different project.
	if _, err := studioHandler(file); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "isotopo-studio-")
	if err != nil {
		return err
	}
	readyPath := filepath.Join(dir, "ready.json")
	logPath := filepath.Join(dir, "studio.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	cmd := exec.Command(executable, "studio", file)
	cmd.Stdout, cmd.Stderr = log, log
	for _, env := range os.Environ() {
		if !strings.HasPrefix(env, studioReadyEnv+"=") {
			cmd.Env = append(cmd.Env, env)
		}
	}
	cmd.Env = append(cmd.Env, studioReadyEnv+"="+readyPath)
	detachStudio(cmd)
	if err := cmd.Start(); err != nil {
		log.Close()
		os.RemoveAll(dir)
		return err
	}
	log.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			detail, _ := os.ReadFile(logPath)
			return fmt.Errorf("Studio did not start: %v\n%s\nLog: %s", err, strings.TrimSpace(string(detail)), logPath)
		case <-timeout.C:
			_ = cmd.Process.Kill()
			return fmt.Errorf("Studio startup timed out; stopped process %d. Log: %s", cmd.Process.Pid, logPath)
		case <-tick.C:
			data, err := os.ReadFile(readyPath)
			if err != nil {
				continue
			}
			var ready studioReady
			if json.Unmarshal(data, &ready) != nil || ready.PID != cmd.Process.Pid || ready.Source != file {
				continue
			}
			// The receipt is written only after this child owns a listening socket.
			stop := fmt.Sprintf("kill %d", ready.PID)
			if runtime.GOOS == "windows" {
				stop = fmt.Sprintf("Stop-Process -Id %d", ready.PID)
			}
			save := "Local edits auto-save to this project."
			if networkFile(file) {
				save = "Download the edited inventory to save a copy. The source stays unchanged."
			}
			fmt.Fprintf(out, "Studio running in background\nopen: %s\nproject: %s\npid: %d\nstop: %s\nlog: %s\nClosing the browser tab does not stop Studio. %s\n", ready.URL, file, ready.PID, stop, logPath, save)
			return nil
		}
	}
}
