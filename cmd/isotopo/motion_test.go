package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMotionCLI(t *testing.T) {
	project := "../../docs/assets/field-notes/langchain-sql-agent.isotopo.json"
	score := "../../samples/motion/sql.motion.yaml"
	dir := filepath.Join(t.TempDir(), "render")
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"validate", project, score, "--json"}, 0},
		{[]string{"validate", project, score, "--scene", "absent", "--json"}, 1},
		{[]string{"export", project, score, dir, "--frames", "10000"}, 1},
		{[]string{"export", project, score, dir, "--video", "mp4", "--fps", "0"}, 2},
		{[]string{"export", project, score, dir, "--unknown"}, 2},
		{[]string{"export", project, score, dir, "--frames", "4400"}, 0},
		{[]string{"export", project, score, dir}, 2},
	} {
		var b bytes.Buffer
		if code, err := motionCommand(tc.args, &b); code != tc.code {
			t.Fatalf("%v: %d %v", tc.args, code, err)
		}
		if tc.args[len(tc.args)-1] == "--json" && !json.Valid(b.Bytes()) {
			t.Fatal("not JSON", b.String())
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "frame-004400.svg")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if code, err := motionCommand([]string{"export", project, score, dir + "-offline", "--video", "mp4"}, io.Discard); code != 2 || err == nil || !strings.Contains(err.Error(), "resvg") {
		t.Fatal(code, err)
	}
	if _, err := os.Stat(dir + "-offline"); !os.IsNotExist(err) {
		t.Fatal("partial video")
	}
}

func TestMotionChangesCLI(t *testing.T) {
	const root = "../../docs/assets/solutions/"
	dir := filepath.Join(t.TempDir(), "replay")
	args := []string{"changes", root + "store-current.isotopo.json", root + "store-pilot.isotopo.json", dir, "--expect", "../../tools/diagram_review/rules/store.json"}
	if code, err := motionCommand(args, io.Discard); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	report, err := os.ReadFile(filepath.Join(dir, "review.json"))
	if err != nil || !bytes.Contains(report, []byte(`"status": "pass"`)) {
		t.Fatalf("%.160s %v", report, err)
	}
	if code, _ := motionCommand(args, io.Discard); code != 2 {
		t.Fatal("overwrote replay")
	}
	args[2] = args[1]
	if code, _ := motionCommand(args, io.Discard); code != 1 {
		t.Fatal("no change should not create a replay")
	}
}

func TestMotionProjectBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shop.isotopo.json")
	submitted := []byte(`{"source":"A & B","layout_state":{"x":42}}`)
	if !bytes.Equal(motionProjectBytes(path, submitted), submitted) {
		t.Fatal("a missing file must not invalidate the submitted project")
	}
	for _, tc := range []struct {
		name    string
		saved   string
		matches bool
	}{
		{"whitespace", `{ "source": "A & B", "layout_state": { "x": 42 } }`, true},
		{"escaped", `{ "source": "A \u0026 B", "layout_state": { "x": 42 } }`, true},
		{"source", `{"source":"A & C","layout_state":{"x":42}}`, false},
		{"layout", `{"source":"A & B","layout_state":{"x":43}}`, false},
		{"precision", `{"source":"A & B","layout_state":{"x":42.0000000000000001}}`, false},
		{"extra field", `{"source":"A & B","layout_state":{"x":42},"extra":1}`, false},
		{"partial replacement", `{"source":`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := []byte(tc.saved + "\r\n")
			if err := os.WriteFile(path, saved, 0600); err != nil {
				t.Fatal(err)
			}
			want := submitted
			if tc.matches {
				want = saved
			}
			if got := motionProjectBytes(path, submitted); !bytes.Equal(got, want) {
				t.Fatalf("downloaded %q, want %q", got, want)
			}
		})
	}
}
