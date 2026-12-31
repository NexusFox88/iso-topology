// Package telemetry implements opt-in usage counts for the native commands.
// It is deliberately outside the renderer, SDK, and generated diagrams.
package telemetry

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var installID = regexp.MustCompile("^[0-9a-f]{32}$")

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(dir) {
		return "", errors.New("no per-user configuration directory")
	}
	return filepath.Join(dir, "iso-topology", "telemetry-v1"), nil
}

func readID(path string) string {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 32 {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil || !installID.Match(b) {
		return ""
	}
	return string(b)
}

func blocked() string {
	if v, ok := os.LookupEnv("ISOTOPO_TELEMETRY"); ok && v != "1" {
		return "ISOTOPO_TELEMETRY"
	}
	for _, k := range []string{"DO_NOT_TRACK", "DNT", "CI", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL"} {
		switch strings.ToLower(os.Getenv(k)) {
		case "", "0", "false", "no":
			continue
		}
		return k
	}
	return ""
}

func consent() string {
	if blocked() != "" {
		return ""
	}
	path, err := configPath()
	if err != nil {
		return ""
	}
	return readID(path)
}

func rotate(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".consent-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	var id [16]byte
	rand.Read(id[:])
	_, err = f.WriteString(hex.EncodeToString(id[:]))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Command only reads or writes local state, even when telemetry is on.
func Command(args []string, version string, out io.Writer) error {
	const usage = "usage: isotopo telemetry status|preview|enable|disable|reset"
	if len(args) != 1 {
		return errors.New(usage)
	}
	path, err := configPath()
	if err != nil {
		return err
	}
	switch args[0] {
	case "status":
	case "preview":
		fmt.Fprintln(out, string(payload("00000000000000000000000000000000", "cli", "render", "ok", version)))
		fmt.Fprintln(out, "Local example only. The zero ID stands for a random installation ID.")
		return nil
	case "enable":
		if why := blocked(); why != "" {
			return fmt.Errorf("telemetry blocked by %s", why)
		}
		if readID(path) == "" {
			if err := rotate(path); err != nil {
				return err
			}
		}
	case "reset":
		if readID(path) != "" {
			if err := rotate(path); err != nil {
				return err
			}
		}
	case "disable":
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	default:
		return errors.New(usage)
	}
	state := "off"
	if readID(path) != "" {
		state = "on"
	}
	if why := blocked(); why != "" {
		state = "off (blocked by " + why + ", saved setting: " + state + ")"
	}
	fmt.Fprintf(out, "Telemetry: %s\nSettings: %s\n", state, path)
	fmt.Fprintln(out, "Optional CLI, MCP and local Studio usage counts via Cloudflare to PostHog US.")
	fmt.Fprintln(out, "Run isotopo telemetry preview to inspect the fields. Disable removes the local ID.")
	return nil
}
