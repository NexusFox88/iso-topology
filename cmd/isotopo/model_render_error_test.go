package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
)

func failingModelSource(t *testing.T, projection string) []byte {
	t.Helper()
	source := []byte("canvas: {projection: " + projection + "}\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: gpu, shape: rectangle, geom: {w: 100001, d: 120, h: 60}}\n")
	asset, err := nodecraft.Builtin("service")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(asset)
	source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: "gpu", Fields: map[string]string{"asset": string(raw)}})
	if err != nil {
		t.Fatal(err)
	}
	return source
}
func TestModelRenderFailurePreservesExistingExport(t *testing.T) {
	oldReport, oldProjection, oldRepair := flagReport, flagProjection, flagRepair
	t.Cleanup(func() { flagReport, flagProjection, flagRepair = oldReport, oldProjection, oldRepair })
	flagProjection, flagRepair = "", false
	for _, projection := range []string{"iso", "top"} {
		for _, report := range []bool{false, true} {
			flagReport = report
			root := t.TempDir()
			in, out := filepath.Join(root, "source.yaml"), filepath.Join(root, "out")
			if err := os.WriteFile(in, failingModelSource(t, projection), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(out, 0700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(out, "topology.svg")
			if err := os.WriteFile(target, []byte("last accepted diagram"), 0600); err != nil {
				t.Fatal(err)
			}
			code, err := renderFile(in, out)
			if err != nil || code != 3 {
				t.Fatalf("render failure accepted: %d %v", code, err)
			}
			saved, _ := os.ReadFile(target)
			if string(saved) != "last accepted diagram" {
				t.Fatal("failed render overwrote accepted SVG")
			}
			if report {
				data, err := os.ReadFile(filepath.Join(out, "report.json"))
				if err != nil || !bytes.Contains(data, []byte("node-appearance-render")) {
					t.Fatal("missing failure report", err)
				}
			}
		}
	}
}
func TestStudioModelFailureDoesNotApplyOrSave(t *testing.T) {
	const original = "nodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: gpu, shape: rectangle, geom: {w: 100001, d: 120, h: 60}}\n"
	path := filepath.Join(t.TempDir(), "source.yaml")
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{"source": original, "appearance": appearanceChange{Node: "gpu", Preset: "service"}})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("POST", "/api/appearance", bytes.NewReader(payload)))
	if response.Code != 422 || !strings.Contains(response.Body.String(), "gpu") || !strings.Contains(response.Body.String(), "dimensions") {
		t.Fatalf("missing actionable failure: %d %s", response.Code, response.Body)
	}
	if bytes.Contains(response.Body.Bytes(), []byte(`"yaml":`)) {
		t.Fatal("failed operation published changed source")
	}
	saved, _ := os.ReadFile(path)
	if string(saved) != original {
		t.Fatal("failed model changed saved source")
	}
}
