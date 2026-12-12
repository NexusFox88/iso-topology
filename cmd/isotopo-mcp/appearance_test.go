package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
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

func TestAppearanceAgentD2Project(t *testing.T) {
	dir := t.TempDir()
	source := "# Agent D2 architecture\napi: API\napi -> db\n"
	args, _ := json.Marshal(map[string]any{"action": "apply", "preset": "gateway", "dsl": source, "format": "d2", "node": "api", "output_dir": dir})
	result, failed := callAppearance(args)
	if failed {
		t.Fatal(result)
	}
	data, err := os.ReadFile(filepath.Join(dir, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := iso.ParseDesignProject(data)
	if err != nil || p.Format != "d2" || !strings.HasSuffix(p.Source, source) {
		t.Fatal("MCP lost D2 source", err)
	}
	if !strings.HasPrefix(p.Source, "# isotopo-node-appearances: ") {
		t.Fatal("missing portable model")
	}
}

func TestAppearanceInspectContextAndRecipeOffline(t *testing.T) {
	t.Setenv("ISOTOPO_NODE_RUNTIME", filepath.Join(t.TempDir(), "unavailable.wasm"))
	asset, err := nodecraft.Builtin("gateway")
	if err != nil {
		t.Fatal(err)
	}
	// A saved recipe is authoring data, never executed by inspect or rendering.
	asset.Recipe.Code = "unexecutable saved authoring text"
	asset.Recipe.Brief = "An open bridge for KV transfer"
	raw, _ := json.Marshal(asset)
	for _, format := range []string{"yaml", "d2"} {
		t.Run(format, func(t *testing.T) {
			source := "nodes:\n  scene:\n    shape: composite\n    parts:\n      - id: platform\n        shape: group\n        parts:\n          - {id: api, shape: rectangle, label: API}\n          - {id: cache, shape: cylinder, label: Prefix cache}\n    connectors:\n      - {from: api, to: cache, label: lookup}\n"
			id, peer := "api", "cache"
			if format == "d2" {
				source = "platform: {api: API; cache: Prefix cache}\nplatform.api -> platform.cache: lookup\n"
				id = "platform.api"
				peer = "platform.cache"
			}
			changed, err := iso.ApplyOpText(format, []byte(source), iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"asset": string(raw)}})
			if err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "must-not-be-created")
			args, _ := json.Marshal(map[string]any{"action": "inspect", "dsl": string(changed), "format": format, "node": id, "output_dir": out})
			result, failed := callAppearance(args)
			if failed {
				t.Fatal(result)
			}
			var got struct {
				Node      appearanceNodeContext
				Parent    appearanceNodeContext
				Neighbors []appearanceNodeContext
				Current   struct {
					AssetID  string `json:"asset_id"`
					Recipe   *meshasset.RecipeSource
					Editable bool `json:"editable_recipe"`
				}
				Connections []*iso.Connector
			}
			if err = json.Unmarshal([]byte(result), &got); err != nil {
				t.Fatal(err)
			}
			if got.Node.ID != id || got.Parent.ID != "platform" || len(got.Neighbors) != 1 || got.Neighbors[0].ID != peer || len(got.Connections) != 1 || got.Connections[0].Label != "lookup" {
				t.Fatalf("lost architecture context: %s", result)
			}
			if !got.Current.Editable || got.Current.AssetID != asset.ID() || got.Current.Recipe == nil || *got.Current.Recipe != *asset.Recipe {
				t.Fatal("lost editable recipe")
			}
			if strings.Contains(result, asset.Data[:100]) {
				t.Fatal("inspect returned a giant geometry payload")
			}
			if _, err = os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("inspect wrote output")
			}
		})
	}
}

func TestAppearanceInspectBasicAndImported(t *testing.T) {
	source := "nodes:\n  api: {shape: rectangle, label: API}\n"
	result, err := inspectNodeAppearance(source, "yaml", "api", "")
	if err != nil || !strings.Contains(result, `"kind":"basic"`) {
		t.Fatalf("basic: %s %v", result, err)
	}
	a, _ := nodecraft.Builtin("gateway")
	a.Recipe = nil
	data, _ := json.Marshal(a)
	path := filepath.Join(t.TempDir(), "imported.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err = inspectNodeAppearance("", "", "", path)
	if err != nil || !strings.Contains(result, `"editable_recipe":false`) {
		t.Fatalf("imported: %s %v", result, err)
	}
	if _, err = inspectNodeAppearance(source, "yaml", "missing", ""); err == nil {
		t.Fatal("missing node accepted")
	}
	if _, err = inspectNodeAppearance(source, "yaml", "api", path); err == nil {
		t.Fatal("ambiguous inspect accepted")
	}
}

func TestAppearanceAgentGeneratedRedesign(t *testing.T) {
	runtime := os.Getenv("ISOTOPO_NODE_RUNTIME")
	if runtime == "" {
		t.Skip("set ISOTOPO_NODE_RUNTIME for the actual generated redesign gate")
	}
	call := func(args map[string]any) string {
		t.Helper()
		b, _ := json.Marshal(args)
		result, failed := callAppearance(b)
		if failed {
			t.Fatal(result)
		}
		return result
	}
	source := "# preserve semantic source\nnodes:\n  api: {shape: rectangle, label: Inference}\n"
	firstDir := filepath.Join(t.TempDir(), "first")
	recipe := `body = box(3, 2, 0.5, z0=0) | bevel(all, 0.06, segs=3) | mat("shell", color=(0.7, 0.78, 0.8), roughness=0.7)`
	call(map[string]any{"action": "apply", "recipe": recipe, "brief": "低矮的推理模块", "name": "Inference module", "dsl": source, "node": "api", "output_dir": firstDir})
	data, err := os.ReadFile(filepath.Join(firstDir, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := iso.ParseDesignProject(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ISOTOPO_NODE_RUNTIME", filepath.Join(t.TempDir(), "offline.wasm"))
	read := call(map[string]any{"action": "inspect", "dsl": project.Source, "node": "api"})
	var inspected struct {
		Current struct {
			Recipe *meshasset.RecipeSource
			ID     string `json:"asset_id"`
		}
	}
	if err = json.Unmarshal([]byte(read), &inspected); err != nil {
		t.Fatal(err)
	}
	if inspected.Current.Recipe == nil || inspected.Current.Recipe.Code != recipe || inspected.Current.Recipe.Brief != "低矮的推理模块" {
		t.Fatal("saved design cannot be resumed")
	}
	doc, err := iso.ParseYAML([]byte(project.Source))
	if err != nil {
		t.Fatal(err)
	}
	before := iso.RenderScene(doc).SVG
	// Removing authoring metadata must not change any output geometry or styling.
	for key, asset := range doc.Assets {
		asset.Recipe = nil
		doc.Assets[key] = asset
	}
	if iso.RenderScene(doc).SVG != before {
		t.Fatal("recipe metadata changed ordinary rendering")
	}
	t.Setenv("ISOTOPO_NODE_RUNTIME", runtime)
	revised := strings.Replace(inspected.Current.Recipe.Code, "3, 2, 0.5", "3, 2, 1.4", 1)
	secondDir := filepath.Join(t.TempDir(), "second")
	call(map[string]any{"action": "apply", "recipe": revised, "brief": "加高机身，保留原有材质", "name": "Tall inference module", "dsl": project.Source, "node": "api", "previous": project.State, "output_dir": secondDir})
	data, err = os.ReadFile(filepath.Join(secondDir, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := iso.ParseDesignProject(data)
	if err != nil {
		t.Fatal(err)
	}
	doc, err = iso.ParseYAML([]byte(second.Source))
	if err != nil {
		t.Fatal(err)
	}
	a := doc.Assets[doc.Nodes["api"].Appearance.Asset]
	if len(doc.Assets) != 2 || a.ID() == inspected.Current.ID || a.Recipe == nil || a.Recipe.Code != revised || iso.RenderScene(doc).SVG == before {
		t.Fatal("redesign did not create new geometry while retaining the prior resource")
	}
	if doc.Nodes["api"].Shape != "rectangle" || doc.Nodes["api"].Label != "Inference" || !strings.Contains(second.Source, "# preserve semantic source") {
		t.Fatal("redesign changed architecture")
	}
}

func TestAssemblyMCPPortableProjectAndFailedEdit(t *testing.T) {
	t.Setenv("ISOTOPO_NODE_RUNTIME", filepath.Join(t.TempDir(), "missing.wasm"))
	dir := t.TempDir()
	source := "# Keep architecture\nnodes:\n  scene:\n    shape: composite\n    layout: {mode: auto}\n    parts:\n      - {id: a, shape: rectangle, label: Intake}\n      - {id: b, shape: cylinder, label: Store}\n    connectors: [{from: a, to: b, label: write}]\n"
	assembly := map[string]any{"label": "surface", "parts": []any{map[string]any{"id": "body", "bevel": 2}, map[string]any{"id": "ribs", "fixed": []int{6, 20, 4}, "align": []float64{.5, .5, 1}, "repeat": map[string]any{"axis": "x", "count": 3, "gap": 5}, "material": "accent"}}}
	raw, _ := json.Marshal(map[string]any{"action": "apply", "dsl": source, "node": "a", "assembly": assembly, "output_dir": dir})
	if out, failed := callAppearance(raw); failed {
		t.Fatal(out)
	}
	path := filepath.Join(dir, "project.isotopo.json")
	saved, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	p, e := iso.ParseDesignProject(saved)
	if e != nil {
		t.Fatal(e)
	}
	doc, e := iso.ParseYAML([]byte(p.Source))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(p.Source, "# Keep architecture") || len(doc.Scene().Parts) != 2 || len(doc.Scene().Connectors) != 1 || len(doc.Assets) != 0 {
		t.Fatal("native operation changed architecture or introduced a runtime asset")
	}
	inspect, _ := json.Marshal(map[string]any{"action": "inspect", "dsl": p.Source, "node": "a"})
	if out, failed := callAppearance(inspect); failed || !strings.Contains(out, "assembly") {
		t.Fatal("saved declaration not inspectable", out)
	}
	assembly["parts"] = []any{map[string]any{"id": "body", "bevel": 1000}}
	raw, _ = json.Marshal(map[string]any{"action": "apply", "dsl": p.Source, "node": "a", "assembly": assembly, "previous": p.State, "output_dir": dir})
	if out, failed := callAppearance(raw); !failed {
		t.Fatal("impossible shape accepted", out)
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(saved) {
		t.Fatal("failed edit replaced last successful project")
	}
}
