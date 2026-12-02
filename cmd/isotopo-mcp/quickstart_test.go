package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	isotopo "github.com/MarkovWangRR/iso-topology"
)

func TestCapabilitiesFullCompatibility(t *testing.T) {
	want, err := json.MarshalIndent(isotopo.CapabilityReport(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{"", "{}", "null", `{"section":"full"}`} {
		got, failed := callTool("iso_capabilities", json.RawMessage(args))
		if failed || got != string(want) {
			t.Fatalf("full inventory changed for %q", args)
		}
	}
}

func TestQuickstartCanValidateAndRender(t *testing.T) {
	text, failed := callTool("iso_capabilities", json.RawMessage(`{"section":"quickstart"}`))
	if failed || len(text) > 5000 {
		t.Fatalf("quickstart must be concise: %d bytes, error=%v", len(text), failed)
	}
	var report struct {
		Example string `json:"example_yaml"`
	}
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		t.Fatal(err)
	}
	if report.Example == "" {
		t.Fatal("missing executable example")
	}
	dir := t.TempDir()
	args, _ := json.Marshal(map[string]any{"dsl": report.Example, "format": "yaml", "output_dir": dir})
	for _, name := range []string{"iso_validate", "iso_render"} {
		if text, failed := callTool(name, args); failed {
			t.Fatalf("%s failed: %s", name, text)
		}
	}
	svg, err := os.ReadFile(filepath.Join(dir, "topology.svg"))
	if err != nil {
		t.Fatal(err)
	}
	// Multi-word labels can wrap across SVG text elements.
	for _, label := range []string{"User", "API", "Gateway", "Database", "HTTPS", "query"} {
		if !strings.Contains(string(svg), label) {
			t.Errorf("render lost %q", label)
		}
	}
}

func TestCapabilitiesRejectsUnknownSection(t *testing.T) {
	_, failed := callTool("iso_capabilities", json.RawMessage(`{"section":"invented"}`))
	if !failed {
		t.Fatal("unknown section silently accepted")
	}
}

// These are real discovery-answer failures. Keep the original source intact:
// validation must locate the structural errors, not silently render a guess.
func TestDiscoveryAnswerStructureFailures(t *testing.T) {
	for _, name := range []string{"q12-r1.yaml", "q12-r2.yaml"} {
		t.Run(name, func(t *testing.T) {
			dsl, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			args, _ := json.Marshal(map[string]any{"dsl": string(dsl), "format": "yaml", "output_dir": t.TempDir()})
			text, failed := callTool("iso_validate", args)
			if !failed || !strings.Contains(text, "shape") {
				t.Fatalf("missing shape diagnosis: %s", text)
			}
			if _, failed := callTool("iso_render", args); !failed {
				t.Fatal("invalid source rendered")
			}
		})
	}
}
