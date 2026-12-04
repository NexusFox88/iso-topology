package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppearanceAgentPortableLoop(t *testing.T) {
	t.Setenv("ISOTOPO_NODE_RUNTIME", filepath.Join(t.TempDir(), "unavailable.wasm"))
	call := func(args map[string]any, wantError bool) string {
		t.Helper()
		b, _ := json.Marshal(args)
		result, failed := callAppearance(b)
		if failed != wantError {
			t.Fatalf("error=%v: %s", failed, result)
		}
		return result
	}
	dir := t.TempDir()
	built := call(map[string]any{"action": "build", "preset": "gateway", "output_dir": dir}, false)
	var asset struct {
		File string `json:"asset_file"`
	}
	json.Unmarshal([]byte(built), &asset)
	source := "# Agent-authored architecture\nnodes:\n  api: {shape: rectangle, label: API}\n"
	out := filepath.Join(dir, "project")
	call(map[string]any{"action": "apply", "asset_file": asset.File, "dsl": source, "node": "api", "output_dir": out}, false)
	encoded, err := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := iso.ParseDesignProject(encoded)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML([]byte(p.Source))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Assets) != 1 || doc.Nodes["api"].Appearance == nil || !strings.Contains(p.Source, "# Agent-authored") {
		t.Fatal("asset was not saved with authored source")
	}
	bad := filepath.Join(dir, "bad.json")
	data, _ := os.ReadFile(asset.File)
	os.WriteFile(bad, append(data, []byte(" {}")...), 0600)
	call(map[string]any{"action": "apply", "asset_file": bad, "dsl": p.Source, "node": "api", "output_dir": out}, true)
	after, _ := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	if string(after) != string(encoded) {
		t.Fatal("invalid resource replaced project")
	}
	call(map[string]any{"action": "reset", "dsl": p.Source, "node": "api", "previous": p.State, "output_dir": out}, false)
	encoded, _ = os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	p, err = iso.ParseDesignProject(encoded)
	if err != nil {
		t.Fatal(err)
	}
	doc, err = iso.ParseYAML([]byte(p.Source))
	if err != nil || doc.Nodes["api"].Appearance != nil || len(doc.Assets) != 1 {
		t.Fatalf("reset lost reusable resources: %v", err)
	}
}
