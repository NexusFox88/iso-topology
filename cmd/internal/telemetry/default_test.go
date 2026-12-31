package telemetry

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultOnlyAfterNotice(t *testing.T) {
	isolate(t)
	path, _ := configPath()
	if !Status().Pending || consent() != "" || firstUse("cli", "help") || firstUse("mcp", "unknown") || !absent(filepath.Dir(path)) {
		t.Fatal("read-only operation initialized reporting")
	}
	var out bytes.Buffer
	if !StartDefault(&out) || !strings.Contains(out.String(), "isotopo telemetry disable") {
		t.Fatal("missing opt-out notice")
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || len(lines[0]) > 80 || len(lines[1]) > 80 {
		t.Fatalf("first-use notice must fit two terminal lines: %q", lines)
	}
	id := consent()
	if !installID.MatchString(id) || Status().Pending || StartDefault(&out) || consent() != id {
		t.Fatal("first use repeated")
	}
	if err := SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if !absent(path) || absent(offFile(path)) || Status().Enabled || StartDefault(&out) {
		t.Fatal("disable did not persist")
	}
	// A restored/stale ID must not undo an explicit v2 opt-out.
	if err := os.WriteFile(path, []byte(id), 0600); err != nil {
		t.Fatal(err)
	}
	if consent() != "" || Status().Enabled {
		t.Fatal("stale ID revived")
	}
	if err := SetEnabled(true); err != nil || consent() == id || consent() == "" {
		t.Fatalf("explicit enable: %v", err)
	}
}

func TestLegacyProfiles(t *testing.T) {
	for _, v := range []string{"", "corrupt", strings.Repeat("a", 32)} {
		t.Run("legacy-"+v, func(t *testing.T) {
			isolate(t)
			path, _ := configPath()
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if v != "" {
				if err := os.WriteFile(path, []byte(v), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			if StartDefault(&out) || out.Len() > 0 || Status().Pending {
				t.Fatal("overwrote an existing profile")
			}
			if want := installID.MatchString(v); Status().Enabled != want || (want && consent() != v) || (!want && consent() != "") {
				t.Fatal("legacy preference lost")
			}
		})
	}
}

func TestNoImplicitEnableUnderOverride(t *testing.T) {
	for _, key := range []string{"CI", "DNT", "DO_NOT_TRACK", "ISOTOPO_TELEMETRY", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL"} {
		t.Run(key, func(t *testing.T) {
			isolate(t)
			v := "1"
			if key == "ISOTOPO_TELEMETRY" {
				v = "0"
			}
			t.Setenv(key, v)
			path, _ := configPath()
			if StartDefault(io.Discard) || Status().Blocked != key || !absent(filepath.Dir(path)) {
				t.Fatal("override lost or wrote ID")
			}
			if err := SetEnabled(false); err != nil {
				t.Fatal(err)
			}
			t.Setenv(key, "1")
			if key != "ISOTOPO_TELEMETRY" {
				t.Setenv(key, "")
			}
			if StartDefault(io.Discard) || Status().Enabled || consent() != "" {
				t.Fatal("re-enabled after override removed")
			}
		})
	}
}

func TestDefaultRace(t *testing.T) {
	isolate(t)
	done := make(chan bool, 12)
	for i := 0; i < cap(done); i++ {
		go func() { done <- StartDefault(io.Discard) }()
	}
	n := 0
	for i := 0; i < cap(done); i++ {
		if <-done {
			n++
		}
	}
	if n != 1 || consent() == "" {
		t.Fatal("first-use winner count", n)
	}
}

func TestFailedNotice(t *testing.T) {
	isolate(t)
	r, w := io.Pipe()
	r.Close()
	if StartDefault(w) || StartDefault(io.Discard) || consent() != "" {
		t.Fatal("failed notice enabled reporting")
	}
}
