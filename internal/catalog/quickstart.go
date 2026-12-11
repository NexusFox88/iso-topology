package catalog

import "encoding/json"

// Keep this example executable: contract tests validate and render it through
// the same MCP tools that a client uses.
const quickstartYAML = `nodes:
  scene:
    shape: composite
    parts:
      - {id: user, shape: person, label: User}
      - {id: api, shape: rectangle, label: API Gateway}
      - {id: db, shape: cylinder, label: Database}
    connectors:
      - {from: user, to: api, label: HTTPS, routing: orthogonal, arrow: triangle}
      - {from: api, to: db, label: query, routing: orthogonal, arrow: triangle}
`

func QuickstartCapabilities() string {
	enc, _ := json.MarshalIndent(map[string]any{
		"section":      "quickstart",
		"formats":      []string{"yaml", "d2", "json"},
		"example_yaml": quickstartYAML,
		"structure":    "YAML nodes is a mapping. Use nodes.scene with shape: composite; put parts, layout and connectors INSIDE that scene. Every part needs an id and shape. Theme is a mapping (e.g. theme: {use: clean-light}), not a string. Edges are connectors with from/to, not root edges.",
		"workflow": []string{
			"Read the current source file before editing. Preserve existing IDs, labels, connectors and comments unless the user asks to change them. After Studio saves, reread the file; never resume from a stale copy.",
			"Write the source file, then call iso_validate with its exact text as dsl and format: yaml. Correct errors before rendering. Warnings are diagnostics and do not block SVG rendering.",
			"For a new diagram, call iso_design with the saved source, purpose (overview/explanation/deployment) and an explicit output_dir. It measures content and checks routed candidates. Save layout_state alongside source and pass it as previous for the next edit. Reflow explicitly recomposes unlocked nodes. Inspect display/readability and the actual SVG; bounded search can leave issues.",
			"Call iso_evaluate once if layout feedback is needed. Make at most two focused repair attempts, then render and report remaining warnings. Never remove requested nodes or relationships to improve a score.",
			"For the lower-level renderer without design-state selection, call iso_render with the exact saved dsl and an explicit output_dir. It writes topology.svg, topology.html and node fragments. Return the source path, SVG path and remaining issues.",
			"SVG needs no rasterizer. iso_snapshot is optional PNG export and needs an installed rasterizer; do not make it a prerequisite for SVG delivery.",
		},
		"more": "Request iso_capabilities section=full only for shapes, styles or icons not covered here.",
	}, "", "  ")
	return string(enc)
}
