package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelMCPExportRejectsMissingGeometry(t *testing.T) {
	asset, err := nodecraft.Builtin("service")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(asset)
	for _, projection := range []string{"iso", "top"} {
		source := []byte("canvas: {projection: " + projection + "}\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: gpu, shape: rectangle, geom: {w: 100001, d: 120, h: 60}}\n")
		source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: "gpu", Fields: map[string]string{"asset": string(raw)}})
		if err != nil {
			t.Fatal(err)
		}
		doc, err := iso.ParseYAML(source)
		if err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		target := filepath.Join(out, "topology.svg")
		os.WriteFile(target, []byte("previous"), 0600)
		paths, err := renderAll(doc, &toolArgs{DSL: string(source), Format: "yaml"}, out)
		if err == nil || !strings.Contains(err.Error(), "gpu") || len(paths) > 0 {
			t.Fatal("MCP published failed model", err)
		}
		saved, _ := os.ReadFile(target)
		if string(saved) != "previous" {
			t.Fatal("MCP overwrote prior output")
		}
	}
}
