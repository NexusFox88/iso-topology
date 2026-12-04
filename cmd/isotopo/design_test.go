package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestDesignCommandSourceAndReplay(t *testing.T) {
	source := "# authored comment\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n"
	dir := t.TempDir()
	in, out := filepath.Join(dir, "input.yaml"), filepath.Join(dir, "out")
	if err := os.WriteFile(in, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	if err := designCommand([]string{in, out}); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if string(read(in)) != source || string(read(filepath.Join(out, "source.yaml"))) != source {
		t.Fatal("design rewrote authored source")
	}
	doc, _ := iso.ParseYAML([]byte(source))
	direct, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(read(filepath.Join(out, "topology.svg"))) != direct.Scene.SVG {
		t.Fatal("CLI diverged from public API")
	}
	var state iso.LayoutState
	if err := json.Unmarshal(read(filepath.Join(out, "layout-state.json")), &state); err != nil {
		t.Fatal(err)
	}
	if state.Version != 1 || len(state.Positions) != 2 {
		t.Fatal("missing explicit layout state")
	}
	if err := designCommand([]string{"--state", filepath.Join(out, "layout-state.json"), in, filepath.Join(dir, "reopened")}); err != nil {
		t.Fatal(err)
	}
	if string(read(filepath.Join(dir, "reopened", "topology.svg"))) != direct.Scene.SVG {
		t.Fatal("CLI save/reopen changed drawing")
	}
	project, err := iso.ParseDesignProject(read(filepath.Join(out, "project.isotopo.json")))
	if err != nil || project.Source != source {
		t.Fatal("missing portable project", err)
	}
	if err := designCommand([]string{filepath.Join(out, "project.isotopo.json"), filepath.Join(dir, "project-replay")}); err != nil {
		t.Fatal(err)
	}
	if string(read(filepath.Join(dir, "project-replay", "topology.svg"))) != direct.Scene.SVG {
		t.Fatal("project handoff changed SVG")
	}
	if err := designCommand([]string{"--width", "NaN", in, out}); err == nil {
		t.Fatal("accepted invalid display target")
	}
}
