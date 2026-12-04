package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func appearanceTool() map[string]any {
	return map[string]any{"name": "iso_node_appearance", "description": "Choose, create or apply a portable node appearance. Users describe the desired object; handle the internal recipe yourself and speak about node appearances. list returns offline presets and the Agent recipe reference. build creates a reusable validated asset. apply changes only the target appearance and adds the asset to source, then returns a rendered portable project and layout state. Existing projects render offline without a builder. Never regenerate on ordinary diagram edits; reuse the saved asset. Inspect the rendered result before delivery.", "inputSchema": map[string]any{"type": "object", "required": []string{"action"}, "properties": map[string]any{
		"action":     map[string]any{"type": "string", "enum": []string{"list", "build", "apply", "reset"}},
		"preset":     map[string]any{"type": "string", "description": "Offline preset ID from list. Mutually exclusive with recipe and asset_file."},
		"recipe":     map[string]any{"type": "string", "maxLength": nodecraft.MaxRecipeBytes, "description": "Agent-authored custom modeling recipe; use list for syntax. Do not ask the user to write it."},
		"asset_file": map[string]any{"type": "string", "description": "Previously created asset JSON file. Reuse this instead of regenerating."},
		"name":       map[string]any{"type": "string", "maxLength": 256},
		"dsl":        map[string]any{"type": "string", "description": "YAML, JSON or D2 diagram source for apply/reset."},
		"format":     map[string]any{"type": "string", "enum": []string{"yaml", "json", "d2"}},
		"node":       map[string]any{"type": "string", "description": "Target node ID for apply/reset."},
		"output_dir": map[string]any{"type": "string", "description": "Output artifact directory; existing input files are not rewritten."},
		"previous":   map[string]any{"type": "object", "description": "Exact layout_state from the last accepted diagram, to preserve placement."},
	}}}
}
func callAppearance(raw json.RawMessage) (string, bool) {
	var a struct {
		Action, Preset, Recipe, Name, DSL, Format, Node string
		AssetFile                                       string               `json:"asset_file"`
		OutputDir                                       string               `json:"output_dir"`
		Previous                                        *isotopo.LayoutState `json:"previous"`
	}
	if e := json.Unmarshal(raw, &a); e != nil {
		return e.Error(), true
	}
	fail := func(e error) (string, bool) { return "node appearance: " + e.Error(), true }
	if a.Action == "list" {
		data, _ := json.Marshal(map[string]any{"presets": nodecraft.Presets(), "recipe_reference": nodeAppearanceRecipeReference})
		return string(data), false
	}
	if a.Action != "build" && a.Action != "apply" && a.Action != "reset" {
		return fail(fmt.Errorf("action must be list, build, apply or reset"))
	}
	if (a.Action == "apply" || a.Action == "reset") && (a.DSL == "" || a.Node == "") {
		return fail(fmt.Errorf("dsl and node are required"))
	}
	if a.Format == "" {
		a.Format = "yaml"
	}
	if a.Format != "yaml" && a.Format != "json" && a.Format != "d2" {
		return fail(fmt.Errorf("appearance projects require YAML, JSON or D2 source"))
	}
	count := 0
	for _, s := range []string{a.Preset, a.Recipe, a.AssetFile} {
		if s != "" {
			count++
		}
	}
	if a.Action == "reset" {
		if count > 0 {
			return fail(fmt.Errorf("reset does not take an asset"))
		}
	} else if count != 1 {
		return fail(fmt.Errorf("choose exactly one of preset, recipe or asset_file"))
	}
	var asset meshasset.Asset
	var err error
	switch {
	case a.Preset != "":
		asset, err = nodecraft.Builtin(a.Preset)
	case a.Recipe != "":
		var program []byte
		program, err = nodecraft.LoadRuntime(context.Background())
		if err == nil {
			asset, err = nodecraft.Build(context.Background(), program, nodecraft.Request{Name: a.Name, Recipe: a.Recipe})
		}
	case a.AssetFile != "":
		file, e := os.Open(a.AssetFile)
		if e != nil {
			return fail(e)
		}
		data, readErr := io.ReadAll(io.LimitReader(file, nodecraft.MaxResultBytes*2+1))
		file.Close()
		if readErr != nil {
			return fail(readErr)
		}
		if len(data) > nodecraft.MaxResultBytes*2 {
			return fail(fmt.Errorf("asset file exceeds size limit"))
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		err = decoder.Decode(&asset)
		if err == nil {
			var extra any
			if decoder.Decode(&extra) != io.EOF {
				err = fmt.Errorf("asset file must contain one JSON object")
			}
		}
		if err == nil {
			_, err = asset.Decode(meshasset.Limits{})
		}
	}
	if err != nil {
		return fail(err)
	}
	if a.Name != "" {
		if len(a.Name) > 256 {
			return fail(fmt.Errorf("name exceeds 256 bytes"))
		}
		asset.Name = a.Name
	}
	encoded, err := json.Marshal(asset)
	if err != nil {
		return fail(err)
	}
	if a.Action == "build" {
		dir := a.OutputDir
		if dir == "" {
			dir, err = os.MkdirTemp("", "isotopo-appearance-*")
		} else {
			err = os.MkdirAll(dir, 0755)
		}
		if err != nil {
			return fail(err)
		}
		path := filepath.Join(dir, "node-appearance.json")
		if err = os.WriteFile(path, encoded, 0644); err != nil {
			return fail(err)
		}
		result, _ := json.Marshal(map[string]any{"asset_file": path, "asset_id": asset.ID(), "name": asset.Name, "next": "Apply this saved asset to a node; reuse it on later edits."})
		return string(result), false
	}
	value := string(encoded)
	if a.Action == "reset" {
		value = ""
	}
	source, err := isotopo.ApplyOpText(a.Format, []byte(a.DSL), isotopo.EditOp{Kind: "set-appearance", Target: "node", ID: a.Node, Fields: map[string]string{"asset": value}})
	if err != nil {
		return fail(err)
	}
	options := map[string]any{"dsl": string(source), "format": a.Format, "output_dir": a.OutputDir}
	if a.Previous != nil {
		options["previous"] = a.Previous
	}
	request, _ := json.Marshal(options)
	return callDesign(request)
}

// This reference is product-authored. Advanced recipe handling stays with the
// Agent; ordinary users choose a preset or describe the desired appearance.
const nodeAppearanceRecipeReference = `Create named solids with lines such as:
body = box(3, 2, 0.8, z0=0) | bevel(all, 0.06, segs=3) | mat("shell", color=(0.7, 0.78, 0.8), metallic=0.1, roughness=0.7)
status = cyl(0.08, 0.02, z0=0.8) | move(0.8, 0.5, 0) | mat("indicator", color=(0.35, 0.55, 0.4), roughness=0.8)
Primitives: box(width, depth, height, z0=0), cyl(radius, height, z0=0), sphere(radius).
Operations: move(x,y,z), bevel(all|vertical, amount, segs=3), cut(other primitive). Chain operations with |. Each named solid is included in the final scene. Coordinates are Z-up. Materials use RGB factors from 0 to 1, metallic and roughness; avoid transparency, textures and animation.
Use a small number of proportioned solids and a consistent material palette. Details must remain visible at a 120-unit node size. Do not add text or arrows to the model: diagram labels and connectors remain separate. Reuse saved assets. A recipe is not a natural-language prompt; interpret the user's description yourself, validate with build/apply, inspect the rendered model, and adjust if needed.`
