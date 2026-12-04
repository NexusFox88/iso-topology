package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestDesignToolParityAndStateHandoff(t *testing.T) {
	source := "# preserve\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n"
	doc, _ := iso.ParseYAML([]byte(source))
	direct, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "explanation"})
	if err != nil {
		t.Fatal(err)
	}
	var previous *iso.LayoutState
	for i := 0; i < 2; i++ {
		out := t.TempDir()
		args, _ := json.Marshal(map[string]any{"dsl": source, "output_dir": out, "previous": previous, "purpose": "explanation"})
		text, failed := callTool("iso_design", args)
		if failed {
			t.Fatal(text)
		}
		var result struct {
			State    iso.LayoutState `json:"layout_state"`
			Movement float64         `json:"movement"`
		}
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			t.Fatal(err)
		}
		if result.State.Purpose != "explanation" || result.State.DisplayWidth != 1280 {
			t.Fatal("MCP lost purpose")
		}
		if result.Movement != 0 || len(result.State.Positions) != 2 {
			t.Fatal("MCP lost stable state")
		}
		bundle, e := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
		if e != nil {
			t.Fatal(e)
		}
		project, e := iso.ParseDesignProject(bundle)
		if e != nil || project.Source != source {
			t.Fatal("missing portable source/state pair", e)
		}
		previous = &result.State
		svg, err := os.ReadFile(filepath.Join(out, "topology.svg"))
		if err != nil || string(svg) != direct.Scene.SVG {
			t.Fatal("MCP differs from Go or saved state", err)
		}
		copy, err := os.ReadFile(filepath.Join(out, "source.yaml"))
		if err != nil || string(copy) != source {
			t.Fatal("MCP rewrote source", err)
		}
	}
	args, _ := json.Marshal(map[string]any{"dsl": source, "previous": map[string]any{"version": 99}})
	if _, failed := callTool("iso_design", args); !failed {
		t.Fatal("MCP accepted unknown state version")
	}
}
