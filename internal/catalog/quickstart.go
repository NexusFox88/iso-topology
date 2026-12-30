package catalog

import (
	_ "embed"
	"encoding/json"
)

// Keep this example executable: contract tests validate and render it through
// the same MCP tools that a client uses.
//
//go:embed quickstart.yaml
var quickstartYAML string

func QuickstartCapabilities() string {
	enc, _ := json.MarshalIndent(map[string]any{
		"section":      "quickstart",
		"formats":      []string{"yaml", "d2", "json"},
		"example_yaml": quickstartYAML,
		"structure":    "YAML nodes is a mapping. Use nodes.scene with shape: composite; put parts, layout and connectors INSIDE that scene. Every part needs an id and shape. Theme is a mapping (e.g. theme: {use: clean-light}), not a string. Edges are connectors with from/to, not root edges.",
		"workflow": []string{
			"Read the current source file before editing. Preserve existing IDs, labels, connectors and comments unless the user asks to change them. After Studio saves, reread the file; never resume from a stale copy.",
			"Write the source file, then call iso_validate with its exact text as dsl and format: yaml. Correct errors before rendering. Warnings are diagnostics and do not block SVG rendering.",
			"For a new diagram, call iso_design with the saved source, purpose (overview/explanation/deployment) and an explicit output_dir. It measures content and checks routed candidates. Save layout_state alongside source and pass it as previous for the next edit. Reflow once only for a diagnosed layout issue. Keep project.isotopo.json, topology.svg and report.json together. Inspect display/readability and the actual SVG; bounded search can leave issues.",
			"For an existing project, edit the latest project.source and pass its layout_state as previous. Use a fresh output_dir. Call iso_review with the saved and proposed project objects as before and after. Check changed fields, locks, connections and routes before replacing anything.",
			"Call iso_evaluate once if layout feedback is needed. Make at most two focused repair attempts, then render and report remaining warnings. Never remove requested nodes or relationships to improve a score.",
			"For the lower-level renderer without design-state selection, call iso_render with the exact saved dsl and an explicit output_dir. It writes topology.svg, topology.html and node fragments. Return the source path, SVG path and remaining issues.",
			"SVG needs no rasterizer. iso_snapshot is optional PNG export and needs an installed rasterizer; do not make it a prerequisite for SVG delivery.",
		},
		"more": "Request iso_capabilities section=full only for shapes, styles or icons not covered here.",
	}, "", "  ")
	return string(enc)
}
