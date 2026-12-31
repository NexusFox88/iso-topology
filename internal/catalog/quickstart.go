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
		"section":        "quickstart",
		"formats":        []string{"yaml", "d2", "json"},
		"example_yaml":   quickstartYAML,
		"automatic_yaml": automaticYAML,
		"structure":      "Use automatic_yaml for a new diagram. Put parts and connectors inside nodes.scene. For a group, nest its parts and use unique IDs. Place all links on the scene. Set theme.use to clean-light, navy-glass or handdrawn-paper. The older example_yaml demonstrates manual geometry.",
		"workflow": []string{
			"Write your YAML first. Omit layout, place, offset, position, geom, ports and routing unless the user asked for constraints. Omit optional icons to use automatic symbols.",
			"CLI: isotopo design --deliver diagram.yaml drawing. MCP: call iso_design with dsl, output_dir and deliver=true. Both validate, render, reopen and check the project.",
			"On checked, return the SVG path, editable project path and check result. On failure, address the listed blockers together. Keep all requested content and the previous revision.",
			"For edits read the latest saved project, including Studio changes. Preserve IDs, comments, labels, connections and intentional constraints. CLI: isotopo design --extract-source project.isotopo.json next.yaml, edit next.yaml, then isotopo design --deliver --state project.isotopo.json next.yaml updated. MCP: send the edited dsl with its previous layout state. Review changes with iso_review.",
			"Optional: iso_validate for source issues, iso_evaluate for diagnostics, iso_render for a standalone render, iso_snapshot for PNG with an installed rasterizer.",
		},
		"more": "For product logos use section=icons with one comma-separated query. Use the full inventory only when explicitly requested.",
	}, "", "  ")
	return string(enc)
}

// Keep the workflow small enough to read together with the user's task.
// example_yaml remains the original, fully styled compatibility sample.
const automaticYAML = `theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
      - {id: sensor, shape: rectangle, label: "Sensor"}
      - id: archive
        shape: group
        label: "Archive"
        parts:
          - {id: import_job, shape: rectangle, label: "Import"}
          - {id: files, shape: cylinder, label: "Files"}
      - {id: viewer, shape: rectangle, label: "Viewer"}
    connectors:
      - {from: sensor, to: import_job, label: "send"}
      - {from: import_job, to: files, label: "store"}
      - {from: viewer, to: files, label: "read"}
`
