package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/reading"
)

func designTool(dslProps map[string]any) map[string]any {
	position := map[string]any{}
	for _, key := range []string{"x", "y", "z", "w", "d", "h"} {
		position[key] = map[string]any{"type": "number"}
	}
	position["locked"] = map[string]any{"type": "boolean"}
	return map[string]any{
		"name":        "iso_design",
		"description": "Create or update an architecture diagram using measured content, restrained technical styling and bounded layout candidates checked after real routing. Recommended for new diagrams. Returns SVG/source/state/report and portable project.isotopo.json paths plus layout_state; pass that as previous with the next source revision to keep existing parts stable. Preserve source and state together for undo/reopen. Explicit styles, sizes, positions, ports and waypoints remain authoritative. Inspect report for remaining defects and LOOK at the SVG before delivering; success is not a quality guarantee.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"dsl"}, "properties": map[string]any{
			"dsl": dslProps["dsl"], "format": dslProps["format"],
			"reading_views": map[string]any{"type": "boolean", "description": "Add same-source readable detail SVGs and explicit node/edge coverage. The complete overview and editable project are retained. Inspect coverage completeness; unsupported or unreadable details remain uncovered."},
			"output_dir":    map[string]any{"type": "string", "description": "Artifact directory; defaults to a fresh temporary directory."},
			"purpose":       map[string]any{"type": "string", "enum": []string{"overview", "explanation", "deployment"}, "description": "Display intent: overview 960px, explanation 1280px, deployment 1600px and more routing space. Explicit width overrides. Saved with layout state."},
			"width":         map[string]any{"type": "number", "minimum": 160, "maximum": 10000, "description": "Intended display width in pixels."},
			"reflow":        map[string]any{"type": "boolean", "default": false, "description": "Recompose unlocked nodes. Saved locks and explicit source placements remain constraints."},
			"previous": map[string]any{"type": "object", "description": "Exact layout_state from the previous accepted source revision. Coordinates are parent-local.", "required": []string{"version", "positions"}, "properties": map[string]any{
				"purpose":       map[string]any{"type": "string", "enum": []string{"overview", "explanation", "deployment"}},
				"presentation":  map[string]any{"type": "string", "enum": []string{"compact", "whole-words"}},
				"display_width": map[string]any{"type": "number", "minimum": 160, "maximum": 10000},
				"version":       map[string]any{"type": "integer", "enum": []int{1}},
				"positions":     map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "object", "properties": position, "required": []string{"x", "y", "z", "w", "d", "h"}}},
			}},
		}},
	}
}

func callDesign(args json.RawMessage) (string, bool) {
	doc, parsed, message := loadFromArgs(args)
	if message != "" {
		return message, true
	}
	var options isotopo.DesignOptions
	if err := json.Unmarshal(args, &options); err != nil {
		return "design arguments: " + err.Error(), true
	}
	result, err := isotopo.DesignScene(doc, options)
	if err != nil {
		return "design: " + err.Error(), true
	}
	if parsed.Format != "d2" {
		result.Issues = append(result.Issues, isotopo.UnknownKeyIssues([]byte(parsed.DSL))...)
	}
	var request struct {
		ReadingViews bool `json:"reading_views"`
	}
	if err := json.Unmarshal(args, &request); err != nil {
		return "reading arguments: " + err.Error(), true
	}
	var bundle *isotopo.ReadingBundle
	if request.ReadingViews {
		width := options.Width
		if width == 0 {
			width = 960
		}
		b, e := isotopo.BuildReadingBundle(doc, width)
		if e != nil {
			return "reading views: " + e.Error(), true
		}
		bundle = &b
	}
	out := parsed.OutputDir
	if out == "" {
		out, err = os.MkdirTemp("", "isotopo-design-*")
		if err != nil {
			return "design: " + err.Error(), true
		}
	} else if err := os.MkdirAll(out, 0755); err != nil {
		return "design: " + err.Error(), true
	}
	state, err := json.MarshalIndent(result.State, "", "  ")
	if err != nil {
		return "layout state: " + err.Error(), true
	}
	report, err := json.MarshalIndent(result.Report, "", "  ")
	if err != nil {
		return "report: " + err.Error(), true
	}
	project, err := json.MarshalIndent(isotopo.DesignProject{Version: 1, Format: parsed.Format, Source: parsed.DSL, State: result.State}, "", "  ")
	if err != nil {
		return "project: " + err.Error(), true
	}
	var paths []string
	for _, file := range []struct {
		name string
		data []byte
	}{
		{"topology.svg", []byte(result.Scene.SVG)}, {"source." + parsed.Format, []byte(parsed.DSL)},
		{"layout-state.json", state}, {"report.json", report}, {"project.isotopo.json", project},
	} {
		path := filepath.Join(out, file.name)
		if err := os.WriteFile(path, file.data, 0644); err != nil {
			return "design artifact: " + err.Error(), true
		}
		paths = append(paths, path)
	}
	var coverage any
	if bundle != nil {
		added, e := reading.Write(out, *bundle)
		if e != nil {
			return "reading artifacts: " + e.Error(), true
		}
		paths = append(paths, added...)
		coverage = map[string]any{"complete": bundle.Complete, "uncovered_nodes": bundle.UncoveredNodes, "uncovered_edges": bundle.UncoveredEdges}
	}
	payload := map[string]any{
		"files": paths, "layout_state": result.State, "profile": result.Profile,
		"candidate": result.Candidate, "candidates": result.Candidates, "movement": result.Movement,
		"readability": result.Report.Readability, "display": result.Report.Display,
		"issues": result.Issues, "defects": result.Report.Defects, "content_fits": result.Report.ContentFits,
	}
	if coverage != nil {
		payload["reading_coverage"] = coverage
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "design result: " + err.Error(), true
	}
	return string(encoded), false
}
