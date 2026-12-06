//go:build !js && !plan9

package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func init() {
	if os.Getenv("ISOTOPO_TEST_STUDIO_PROCESS") == "1" {
		if err := studioCommand(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func TestStudioBackgroundSurvivesLauncherAndReportsConflict(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "diagram with spaces.yaml")
	if err := os.WriteFile(source, []byte(starterSource), 0600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	launch := exec.Command(exe, "studio", "--background", source)
	launch.Env = append(os.Environ(), "ISOTOPO_TEST_STUDIO_PROCESS=1", "ISOTOPO_PORT=0")
	data, err := launch.CombinedOutput()
	if err != nil {
		t.Fatalf("launch: %v\n%s", err, data)
	}
	// CombinedOutput has returned: the launcher is gone before the HTTP check.
	var url, logPath string
	var pid int
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "open: ") {
			url = strings.TrimPrefix(line, "open: ")
		}
		if strings.HasPrefix(line, "pid: ") {
			fmt.Sscanf(line, "pid: %d", &pid)
		}
		if strings.HasPrefix(line, "log: ") {
			logPath = strings.TrimPrefix(line, "log: ")
		}
	}
	if pid == 0 || url == "" {
		t.Fatalf("no receipt: %s", data)
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = process.Kill()
		if logPath != "" {
			_ = os.RemoveAll(filepath.Dir(logPath))
		}
	})
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(page), "Studio") {
		t.Fatalf("Studio not available after launcher exit: %d", resp.StatusCode)
	}
	current, _ := os.ReadFile(source)
	if string(current) != starterSource {
		t.Fatal("opening changed source")
	}
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	conflict := exec.Command(exe, "studio", "--background", source)
	conflict.Env = append(os.Environ(), "ISOTOPO_TEST_STUDIO_PROCESS=1", fmt.Sprintf("ISOTOPO_PORT=%d", port))
	failed, err := conflict.CombinedOutput()
	if err == nil || strings.Contains(string(failed), "Studio running in background") {
		t.Fatalf("occupied port reported success: %v %s", err, failed)
	}
}
