package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
	"github.com/NexusFox88/iso-topology/cmd/internal/reading"
	"github.com/NexusFox88/iso-topology/internal/editing"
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
			"export_component": map[string]any{"type": "string", "description": "Export this group ID as a versioned component. Returns component data, including ports and portable resources."},
			"component_label":  map[string]any{"type": "string", "description": "Optional group name for this insertion. Leaves the saved component unchanged."},
			"insert_template":  map[string]any{"type": "string", "minLength": 1, "description": "Add a complete cloud template to an existing manually placed YAML scene. List template IDs with iso_capabilities section=templates. Returns template_ids for the inserted nodes and scopes."},
			"insert_component": map[string]any{"type": "object", "description": "Place a previously exported component in this YAML scene. The response includes the new ID mapping."},
			"reconnect":        map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 0}, "uniqueItems": true, "description": "With clone, also copy these zero-based external edge indices from the same input. Keep originals. Recompute manual bends only on the new external links."},
			"clone":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": 1, "description": "Copy one group or sibling IDs in YAML. Rewrites internal edges and returns ID map and excluded external edge indices. Use previous to retain the displayed layout."},
			"reading_views":    map[string]any{"type": "boolean", "description": "Add same-source readable detail SVGs and explicit node/edge coverage. The complete overview and editable project are retained. Inspect coverage completeness; unsupported or unreadable details remain uncovered."},
			"output_dir":       map[string]any{"type": "string", "description": "Artifact directory; defaults to a fresh temporary directory."},
			"deliver":          map[string]any{"type": "boolean", "description": "Check and publish an immutable revision via current.json. Returned files are revision-specific."},
			"review_title":     map[string]any{"type": "string", "description": "With deliver, add a review sheet without changing the source."},
			"review_summary":   map[string]any{"type": "string", "description": "Optional description under review_title."},
			"requirements":     map[string]any{"type": "object", "description": "Sealed inventory JSON or an independent brief, nodes and edges. Use with deliver. With previous_project, provide only the delta."},
			"previous_project": map[string]any{"type": "string", "description": "Exact saved project JSON text, including layout and prior requirements, instead of previous."},
			"repair_missing":   map[string]any{"type": "boolean", "description": "Restore only unambiguous, evidenced missing YAML edges in the checked revision."},
			"expected_graph":   map[string]any{"type": "object", "required": []string{"nodes", "edges"}, "properties": map[string]any{"nodes": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "edges": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "description": "With deliver, compare the independent node (id, parent, label, shape, icon) and edge (from, to, label, arrow) inventories."},
			"readable":         map[string]any{"type": "boolean", "description": "Use the readability-first arrangement for automatic isometric diagrams."},
			"purpose":          map[string]any{"type": "string", "enum": []string{"overview", "explanation", "deployment"}, "description": "Display intent: overview 960px, explanation 1280px, deployment 1600px and more routing space. Explicit width overrides. Saved with layout state."},
			"width":            map[string]any{"type": "number", "minimum": 160, "maximum": 10000, "description": "Intended display width in pixels."},
			"reflow":           map[string]any{"type": "boolean", "default": false, "description": "Recompose unlocked nodes. Saved locks and explicit source placements remain constraints."},
			"previous": map[string]any{"type": "object", "description": "Exact layout_state from the previous accepted source revision. Coordinates are parent-local.", "required": []string{"version", "positions"}, "properties": map[string]any{
				"purpose":       map[string]any{"type": "string", "enum": []string{"overview", "explanation", "deployment"}},
				"presentation":  map[string]any{"type": "string", "enum": []string{"compact", "whole-words", "reading-v1", "reading-v2", "reading-v3"}},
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
	var edit struct {
		Requirements json.RawMessage `json:"requirements"`
		Parent       string          `json:"previous_project"`
		Repair       bool            `json:"repair_missing"`
		Readable     bool            `json:"readable"`
		Title        string          `json:"review_title"`
		Summary      string          `json:"review_summary"`
		Deliver      bool            `json:"deliver"`
		Expected     json.RawMessage `json:"expected_graph"`
		Views        bool            `json:"reading_views"`
		Reconnect    []*int          `json:"reconnect"`
		Clone        []string        `json:"clone"`
		Export       string          `json:"export_component"`
		Template     *string         `json:"insert_template"`
		Insert       json.RawMessage `json:"insert_component"`
		Label        string          `json:"component_label"`
	}
	if err := json.Unmarshal(args, &edit); err != nil {
		return err.Error(), true
	}
	if edit.Reconnect != nil && edit.Clone == nil {
		return "reconnect requires clone", true
	}
	if edit.Label != "" && edit.Insert == nil {
		return "component_label requires insert_component", true
	}
	var component *editing.Component
	var mapping map[string]string
	if edit.Template != nil && (edit.Clone != nil || edit.Export != "" || edit.Insert != nil || parsed.Format != "yaml") {
		return "insert_template requires one template ID and YAML, without clone or component operations", true
	}
	if edit.Export != "" || edit.Insert != nil || edit.Template != nil {
		if parsed.Format != "yaml" || edit.Clone != nil || edit.Export != "" && edit.Insert != nil {
			return "use one component operation per YAML revision", true
		}
		if edit.Insert != nil || edit.Template != nil {
			var data []byte
			var e error
			if edit.Template != nil {
				data, mapping, e = editing.InsertCloudTemplate([]byte(parsed.DSL), *edit.Template, options.Previous)
			} else {
				data, mapping, e = editing.InsertComponent([]byte(parsed.DSL), edit.Insert, edit.Label)
			}
			if e != nil {
				return e.Error(), true
			}
			parsed.DSL = string(data)
			doc, e = isotopo.ParseYAML(data)
			if e != nil {
				return e.Error(), true
			}
		} else {
			c, e := editing.ExportComponent([]byte(parsed.DSL), edit.Export)
			if e != nil {
				return e.Error(), true
			}
			component = &c
		}
	}
	if (edit.Title != "" || edit.Summary != "") && (!edit.Deliver || strings.TrimSpace(edit.Title) == "") {
		return "a review sheet requires deliver and review_title", true
	}
	var tx *delivery.Transaction
	if (edit.Requirements != nil || edit.Parent != "" || edit.Repair) && !edit.Deliver {
		return "requirements and previous_project require deliver", true
	}
	if edit.Repair && edit.Requirements == nil {
		return "repair_missing requires requirements", true
	}
	if edit.Expected != nil && !edit.Deliver {
		return "expected_graph requires deliver", true
	}
	if edit.Deliver {
		if edit.Clone != nil || edit.Views || component != nil || mapping != nil {
			return "preview edits and reading views separately before delivery", true
		}
		var err error
		if parsed.OutputDir == "" {
			parsed.OutputDir, err = os.MkdirTemp("", "isotopo-delivery-*")
			if err != nil {
				return err.Error(), true
			}
		}
		tx, err = delivery.Begin(parsed.OutputDir)
		if err != nil {
			return err.Error(), true
		}
	}
	if tx != nil {
		parent := []byte(edit.Parent)
		if len(parent) > 0 {
			p, e := isotopo.ParseDesignProject(parent)
			if e != nil {
				return e.Error(), true
			}
			if options.Previous != nil || p.Format != parsed.Format {
				return "supply only previous_project in the same format", true
			}
			options.Previous = &p.State
		}
		var c *delivery.Contract
		if edit.Requirements != nil {
			var raw map[string]json.RawMessage
			if e := json.Unmarshal(edit.Requirements, &raw); e != nil {
				return e.Error(), true
			}
			if raw["version"] != nil {
				c = new(delivery.Contract)
				if e := json.Unmarshal(edit.Requirements, c); e != nil {
					return e.Error(), true
				}
			} else {
				next, e := delivery.Seal(edit.Requirements, parent)
				if e != nil {
					return e.Error(), true
				}
				c = &next
			}
		}
		data, next, e := tx.Reconcile(c, parent, parsed.Format, []byte(parsed.DSL), doc, &options, edit.Repair)
		if e != nil {
			return "blocked: " + e.Error(), true
		}
		doc = next
		parsed.DSL = string(data)
	}
	if edit.Readable || edit.Deliver {
		if e := delivery.CheckInput(doc, edit.Expected); e != nil {
			return "blocked: " + e.Error(), true
		}
	}
	if edit.Readable {
		if e := editing.RequestReadingGrid(&options); e != nil {
			return e.Error(), true
		}
	}
	var summary editing.CloneSummary
	var result isotopo.DesignResult
	var err error
	if edit.Clone != nil {
		var indices []string
		for _, index := range edit.Reconnect {
			if index == nil {
				return "reconnect requires edge indices", true
			}
			indices = append(indices, strconv.Itoa(*index))
		}
		reconnect := strings.Join(indices, ",")
		summary, err = editing.DescribeCloneLinks([]byte(parsed.DSL), edit.Clone, reconnect)
		if err != nil {
			return err.Error(), true
		}
		var out []byte
		out, result, err = isotopo.ApplyDesignOpText(parsed.Format, []byte(parsed.DSL), isotopo.EditOp{Kind: "clone", IDs: edit.Clone, Fields: map[string]string{"reconnect": reconnect}}, options)
		if err == nil {
			parsed.DSL = string(out)
			doc, err = isotopo.ParseYAML(out)
		}
	} else {
		result, err = isotopo.DesignScene(doc, editing.NewProjectOptions(doc, options))
	}
	if err != nil {
		return "design: " + err.Error(), true
	}
	if parsed.Format != "d2" {
		result.Issues = append(result.Issues, isotopo.UnknownKeyIssues([]byte(parsed.DSL))...)
	}
	if tx != nil {
		if e := delivery.CheckSavedWidth(options, result); e != nil {
			return e.Error(), true
		}
		tx.Review = delivery.Review{Title: edit.Title, Summary: edit.Summary}
		rev, err := tx.Commit(context.Background(), doc, result, parsed.Format, []byte(parsed.DSL), edit.Expected)
		if err != nil {
			return "blocked: " + err.Error(), true
		}
		var paths []string
		for _, name := range []string{"topology.svg", "source." + parsed.Format, "layout-state.json", "report.json", "project.isotopo.json", "read.html"} {
			paths = append(paths, filepath.Join(parsed.OutputDir, rev.Revision, name))
		}
		for _, n := range []string{"plan.svg", "review.svg", "requirements.json"} {
			if _, ok := rev.Files[n]; ok {
				paths = append(paths, filepath.Join(parsed.OutputDir, rev.Revision, n))
			}
		}
		receipt := map[string]any{"delivery": rev, "files": paths, "layout_state": result.State, "issues": result.Issues, "defects": result.Report.Defects, "display": result.Report.Display, "readability": result.Report.Readability}
		if tx.Requirements != nil {
			receipt["requirements"] = tx.Requirements
		}
		b, err := json.Marshal(receipt)
		if err != nil {
			return err.Error(), true
		}
		return string(b), false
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
	portable, err := editing.PortableServiceSource(parsed.Format, []byte(parsed.DSL))
	if err != nil {
		return err.Error(), true
	}
	project, err := json.MarshalIndent(isotopo.DesignProject{Version: 1, Format: parsed.Format, Source: string(portable), State: result.State}, "", "  ")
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
		added, e := reading.Write(out, *bundle, doc)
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
	if edit.Clone != nil {
		payload["clone"] = summary
	}
	if component != nil {
		payload["component"] = component
	}
	if edit.Template != nil {
		payload["template_ids"] = mapping
	} else if mapping != nil {
		payload["component_ids"] = mapping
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
