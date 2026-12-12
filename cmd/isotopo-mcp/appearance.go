package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func appearanceTool() map[string]any {
	return map[string]any{"name": "iso_node_appearance", "description": "Inspect, create or apply an explicitly requested node appearance. Preserve ordinary defaults unless the user asks for advanced styling. For custom architecture-aware designs, inspect the node context and saved recipe, then author a suitable recipe yourself; do not limit the user to the preset catalog. Speak about node appearances. list returns optional offline presets and the Agent recipe reference. inspect is read-only and never runs a saved recipe. build creates a validated asset with its editable recipe and brief. apply changes only the target appearance and adds the asset to source, then returns a rendered portable project and layout state. Existing projects render offline without a builder. Imported assets are reused on ordinary edits. Native declarative assemblies rebuild locally on size edits; they do not execute saved recipes. Inspect the rendered result before delivery.", "inputSchema": map[string]any{"type": "object", "required": []string{"action"}, "properties": map[string]any{
		"action":     map[string]any{"type": "string", "enum": []string{"list", "inspect", "build", "apply", "reset"}},
		"assembly":   map[string]any{"type": "object", "description": "Bounded native parametric appearance for apply. Contains finish (matte/soft), color/accent (#RRGGBB), and 1..32 parts (id, parent, shape box/cylinder/prism, size/fixed/inset/align triples, bevel, rotate, sides, color, material body/accent/inset/metal). Supports local surface shadow (boolean) and decorative repeat {axis:x/y/z,count:1..16,gap:nonnegative}. Rebuilds on size edits without executing code. Mutually exclusive with preset/recipe/asset_file. Use the assembly reference from list."},
		"preset":     map[string]any{"type": "string", "description": "Offline preset ID from list. Mutually exclusive with recipe and asset_file."},
		"recipe":     map[string]any{"type": "string", "maxLength": nodecraft.MaxRecipeBytes, "description": "Agent-authored custom modeling recipe; use list for syntax. Do not ask the user to write it."},
		"asset_file": map[string]any{"type": "string", "description": "Previously created asset JSON file. Reuse this instead of regenerating."},
		"brief":      map[string]any{"type": "string", "maxLength": meshasset.MaxRecipeBriefBytes, "description": "Original desired appearance, saved with a custom recipe for later redesign; requires recipe."},
		"name":       map[string]any{"type": "string", "maxLength": 256},
		"dsl":        map[string]any{"type": "string", "description": "YAML, JSON or D2 diagram source for inspect/apply/reset."},
		"format":     map[string]any{"type": "string", "enum": []string{"yaml", "json", "d2"}},
		"node":       map[string]any{"type": "string", "description": "Target node ID for inspect/apply/reset."},
		"output_dir": map[string]any{"type": "string", "description": "Output artifact directory; existing input files are not rewritten."},
		"previous":   map[string]any{"type": "object", "description": "Exact layout_state from the last accepted diagram, to preserve placement."},
	}}}
}
func callAppearance(raw json.RawMessage) (string, bool) {
	var a struct {
		Action, Preset, Recipe, Name, Brief, DSL, Format, Node string
		AssetFile                                              string               `json:"asset_file"`
		OutputDir                                              string               `json:"output_dir"`
		Assembly                                               json.RawMessage      `json:"assembly"`
		Previous                                               *isotopo.LayoutState `json:"previous"`
	}
	if e := json.Unmarshal(raw, &a); e != nil {
		return e.Error(), true
	}
	fail := func(e error) (string, bool) { return "node appearance: " + e.Error(), true }
	if a.Action == "list" {
		data, _ := json.Marshal(map[string]any{"presets": nodecraft.Presets(), "recipe_reference": nodeAppearanceRecipeReference, "assembly_reference": nodeAssemblyReference})
		return string(data), false
	}
	if len(a.Assembly) > 0 && string(a.Assembly) != "null" {
		if a.Action != "apply" || a.Preset != "" || a.Recipe != "" || a.AssetFile != "" || a.Brief != "" {
			return fail(fmt.Errorf("assembly supports apply and cannot be combined with an asset or recipe"))
		}
		if a.DSL == "" || a.Node == "" {
			return fail(fmt.Errorf("dsl and node are required"))
		}
		if a.Format == "" {
			a.Format = "yaml"
		}
		source, err := isotopo.ApplyOpText(a.Format, []byte(a.DSL), isotopo.EditOp{Kind: "set-appearance", Target: "node", ID: a.Node, Fields: map[string]string{"assembly": string(a.Assembly)}})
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
	if a.Action == "inspect" {
		if a.Preset != "" || a.Recipe != "" || a.Brief != "" {
			return fail(fmt.Errorf("inspect only reads a saved asset or source node"))
		}
		result, err := inspectNodeAppearance(a.DSL, a.Format, a.Node, a.AssetFile)
		if err != nil {
			return fail(err)
		}
		return result, false
	}
	if a.Brief != "" && a.Recipe == "" {
		return fail(fmt.Errorf("brief requires recipe"))
	}
	if a.Action != "build" && a.Action != "apply" && a.Action != "reset" {
		return fail(fmt.Errorf("action must be list, inspect, build, apply or reset"))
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
			asset, err = nodecraft.Build(context.Background(), program, nodecraft.Request{Name: a.Name, Recipe: a.Recipe, Brief: a.Brief})
		}
	case a.AssetFile != "":
		asset, err = readNodeAppearanceAsset(a.AssetFile)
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
Use a small number of proportioned solids and a consistent material palette. Details must remain visible at a 120-unit node size. Do not add text or arrows to the model: diagram labels and connectors remain separate. Use inspect to recover a saved recipe and architectural context before redesigning. Keep related nodes in a coherent material family while varying their actual structures by purpose. Fixed presets are optional starting points, not the limit of this capability. Reuse saved assets for ordinary edits. A recipe is not a natural-language prompt; interpret the user's description yourself, validate with build/apply, inspect the rendered model, and adjust if needed.`

const nodeAssemblyReference = `Native node assemblies are an explicit alternative to imported model assets. Apply only when requested. Units match node geometry. Each part occupies a frame inside the root or named parent's frame: size is a proportion (0 means 1), fixed overrides positive dimensions, inset reserves physical margins, align is 0..1. Parts may overlap intentionally to build one solid silhouette; they do not create semantic nodes or ports. Parent dependencies must be acyclic, depth <=16, total <=32. Optional repeat {axis:x/y/z,count:1..16,gap:nonnegative} repeats decorative parts in equally sized cells; repeated parents cannot have children. shadow:false disables local surface shadows without changing geometry. Structured content tables require ordinary shapes; native icons share caption occupancy. box/cylinder/prism support physical top/bottom bevel bands; prism sides are 3..12 (default 6). rotate is local Z rotation in degrees, -360..360, inherited by children. label:surface asks for a measured name plate on the body when it fits; screen retains external captions. Invalid constraints fail rather than silently distorting. Material slots body/accent/inset/metal share a matte or soft finish palette; a part color overrides its slot. Text and connectors remain semantic node properties and use the shared mesh surface. Example: {"finish":"matte","parts":[{"id":"body","inset":[0,0,4],"bevel":3},{"id":"cap","fixed":[0,0,4],"inset":[6,6,0],"align":[0.5,0.5,1],"material":"accent","bevel":1}]}. Resize edits rebuild this bounded declaration; saved JavaScript recipes are never executed. Preserve source, layout state and all nodes/edges. Inspect at delivery width; do not claim legibility from a zoomed detail alone.`
