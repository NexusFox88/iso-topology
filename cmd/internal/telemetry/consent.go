// Package telemetry implements optional usage counts for the native commands.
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
	"slices"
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

// The v1 file remains the sole ID so a downgrade also respects disable.
// A v1 opt-out left an empty directory. Never seed an existing directory.
func offFile(path string) string { return filepath.Join(filepath.Dir(path), "telemetry-off-v2") }

func absent(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

func savedID(path string) string {
	info, err := os.Lstat(filepath.Dir(path))
	if err != nil || !info.IsDir() || !absent(offFile(path)) {
		return ""
	}
	return readID(path)
}

func consent() string {
	if blocked() != "" {
		return ""
	}
	path, err := configPath()
	if err != nil {
		return ""
	}
	return savedID(path)
}

// Preference is safe to show in Studio. It never includes the ID or a path.
type Preference struct {
	Enabled bool   `json:"enabled"`
	Pending bool   `json:"pending"`
	Blocked string `json:"blocked,omitempty"`
}

func Status() Preference {
	path, err := configPath()
	if err != nil {
		return Preference{Blocked: "configuration"}
	}
	fresh := absent(filepath.Dir(path))
	return Preference{Enabled: fresh || savedID(path) != "", Pending: fresh, Blocked: blocked()}
}

const notice = "isotopo: Usage statistics are on by default. No diagrams or prompts are sent.\n" +
	"Opt out: isotopo telemetry disable   https://iso-topology.beauty/privacy"

// StartDefault claims a brand new profile exactly once. Only foreground
// entry points can do this. A failed notice leaves the directory opted out.
func StartDefault(out io.Writer) bool {
	if blocked() != "" {
		return false
	}
	path, err := configPath()
	if err != nil {
		return false
	}
	dir := filepath.Dir(path)
	if !absent(dir) || os.MkdirAll(filepath.Dir(dir), 0700) != nil || os.Mkdir(dir, 0700) != nil {
		return false
	}
	// Studio uses an inline notice in place of a terminal.
	if out != nil {
		if _, err := fmt.Fprintln(out, notice); err != nil {
			return false
		}
	}
	// Publish only if a concurrent explicit change has not taken precedence.
	if absent(offFile(path)) && rotate(path, true) == nil && !absent(offFile(path)) {
		_ = os.Remove(path)
	}
	return true
}

func firstUse(surface, op string) bool {
	return slices.Contains(operations[surface], op) && StartDefault(os.Stderr)
}

func SetEnabled(enabled bool) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if enabled && blocked() != "" {
		return fmt.Errorf("telemetry blocked by %s", blocked())
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return errors.New("invalid telemetry directory")
	}
	if enabled {
		if savedID(path) != "" {
			return nil
		}
		if err := rotate(path, false); err != nil {
			return err
		}
		if err := os.Remove(offFile(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	// Existence alone blocks sending, even if a write was interrupted.
	f, err := os.OpenFile(offFile(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		err = f.Close()
	}
	if err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func rotate(path string, exclusive bool) error {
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
	if exclusive {
		return os.Link(f.Name(), path)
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
	case "enable", "disable":
		if err := SetEnabled(args[0] == "enable"); err != nil {
			return err
		}
	case "reset":
		if savedID(path) != "" {
			if err := rotate(path, false); err != nil {
				return err
			}
		}
	default:
		return errors.New(usage)
	}
	state := "off"
	pref := Status()
	if pref.Pending {
		state = "on by default (no events sent yet)"
	} else if pref.Enabled {
		state = "on"
	}
	if why := blocked(); why != "" {
		state = "off (blocked by " + why + ", saved setting: " + state + ")"
	}
	fmt.Fprintf(out, "Telemetry: %s\nSettings: %s\n", state, filepath.Dir(path))
	fmt.Fprintln(out, "Shared by the CLI, MCP server and local Studio.")
	if pref.Enabled {
		fmt.Fprintln(out, "Turn off: isotopo telemetry disable")
	}
	fmt.Fprintln(out, "Privacy: https://iso-topology.beauty/privacy")
	return nil
}
