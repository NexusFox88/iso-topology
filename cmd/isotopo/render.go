package main

import (
	"encoding/json"
	"fmt"
	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"io"
	"os"
	"path/filepath"
)

// previewFile renders a SUBSET of the input's scene — selected by part id,
// container id, or "edge:N" — to a single SVG file. The selection is
// re-laid-out and cropped on its own, so the output is a standalone preview
// of just those elements (and any wire between them).
func previewFile(in, outSVG string, ids []string) error {
	var data []byte
	var err error
	if in == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(in)
	}
	if err != nil {
		return err
	}
	doc, _, _, _, err := loadView(in, data)
	if err != nil {
		return err
	}
	// --projection top previews the flat plan view of the subset.
	if flagProjection != "" {
		if doc.Canvas == nil {
			doc.Canvas = &isotopo.Canvas{}
		}
		doc.Canvas.Projection = flagProjection
	}
	svg, err := isotopo.RenderSubgraph(doc, ids)
	if err != nil {
		return err
	}
	if outSVG == "-" {
		_, err = os.Stdout.WriteString(svg)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outSVG), 0o755); err != nil {
		return err
	}
	if err := writeFile(outSVG, []byte(svg)); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "previewed %d selection(s) into %s\n", len(ids), outSVG)
	return nil
}

// renderFile renders the input into outDir and returns a process exit
// code alongside any I/O error. The exit code mirrors `validate`'s
// contract so an agent can gate on `render` alone:
//
//	0  rendered a non-empty scene with no validation errors
//	3  validation errors were present, OR the document produced no scene
//	1  an I/O / parse failure (returned as the error)
//
// Warnings alone do not fail the render (exit stays 0). Rendering still
// writes whatever it produced even on a code-3 result, so the partial
// output is available for inspection — it just is no longer reported as
// success.
// snapshotFile (L3 of the agent-loop harness plan) renders the scene and then
// rasterizes it to a FAITHFUL, deterministic PNG: viewport == the SVG viewBox,
// NO auto-trim — so the image's geometry matches the SVG exactly and the agent
// can trust what it sees, retiring the qlmanage→magick→trim pipeline that
// mis-crops and lies. Repair + report run as for `render`.
func snapshotFile(in, outDir string) (int, error) {
	code, err := renderFile(in, outDir)
	if err != nil || code != 0 {
		return code, err
	}
	svg := filepath.Join(outDir, "topology.svg")
	png := filepath.Join(outDir, "topology.png")
	if err := rasterize(svg, png); err != nil {
		return 1, err
	}
	fmt.Fprintln(os.Stderr, "snapshot →", png)
	return 0, nil
}

// rasterize delegates to the library's rasterizer (resvg → magick → headless
// Chrome/Chromium → $ISOTOPO_RASTERIZER), keeping the SVG's intrinsic size 1:1.
func rasterize(svg, png string) error {
	return isotopo.Rasterize(svg, png)
}

func renderFile(in, outDir string) (int, error) {
	var data []byte
	var err error
	if in == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(in)
	}
	if err != nil {
		return 1, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 1, err
	}
	nodesDir := filepath.Join(outDir, "nodes")
	if err := os.MkdirAll(nodesDir, 0o755); err != nil {
		return 1, err
	}

	encoded := data
	doc, sourceLang, data, state, err := loadView(in, encoded)
	if err != nil {
		return 1, err
	}
	// --theme: layer a built-in design system (roles + text + canvas when the
	// doc declares none) under whatever the doc already styles — how a plain
	// .d2 graph or bare topology gets the full themed look from one flag.
	if flagTheme != "" {
		if err := isotopo.ApplyTheme(doc, flagTheme); err != nil {
			return 1, err
		}
	}
	// --readable: layer the legibility-first documentation profile (screen
	// labels + contrast chip + padding floor) over the loaded doc before repair
	// and render (#11). Opt-in; only fills gaps the author left blank.
	if flagReadable {
		isotopo.ApplyReadableProfile(doc)
	}
	// Resolve the projection before diagnostics and rendering so their
	// collected screen-space geometry belongs to the same view.
	if flagProjection != "" {
		if doc.Canvas == nil {
			doc.Canvas = &isotopo.Canvas{}
		}
		doc.Canvas.Projection = flagProjection
	}
	// A saved design already includes manual placement and routing decisions.
	if flagRepair && state == nil {
		if iters, fixed := isotopo.RepairAndReport(doc); len(fixed) > 0 {
			fmt.Fprintf(os.Stderr, "repaired (%d fix(es), %d iteration(s)):\n", len(fixed), iters)
			for _, f := range fixed {
				fmt.Fprintf(os.Stderr, "  - %s\n", f)
			}
		}
	}
	// Report screen labels come from the same emission as topology.svg.
	var topologySVG string
	var renderErrors []isotopo.Issue
	if flagReport {
		var scene isotopo.SceneResult
		var report isotopo.RenderReport
		if state == nil {
			scene, report = isotopo.RenderSceneWithReport(doc)
		} else {
			scene, report = engine.RenderProjectWithReport(doc, state.DisplayWidth)
		}
		topologySVG = scene.SVG
		renderErrors = scene.Errors
		js, _ := json.MarshalIndent(report, "", "  ")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return 1, err
		}
		if err := writeFile(filepath.Join(outDir, "report.json"), js); err != nil {
			return 1, err
		}
		fmt.Fprintf(os.Stderr, "report: R=%.3f, %d residual defect(s) → %s\n",
			report.Readability.Score, len(report.Defects), filepath.Join(outDir, "report.json"))
	}

	// Pre-flight: run the full validator and surface any issues to stderr
	// before rendering. Errors are prefixed with "error:" so they are
	// immediately visible; warnings use "warn:". Rendering continues in
	// both cases — the output may be incomplete but is never silently wrong.
	errCount, warnCount := 0, 0
	if issues := isotopo.Validate(doc); len(issues) > 0 {
		for _, iss := range issues {
			switch iss.Severity {
			case isotopo.SeverityError:
				errCount++
				fmt.Fprintf(os.Stderr, "error: %s — %s\n", iss.Path, iss.Message)
			case isotopo.SeverityWarning:
				warnCount++
				fmt.Fprintf(os.Stderr, "warn:  %s — %s\n", iss.Path, iss.Message)
			}
		}
		if errCount > 0 {
			fmt.Fprintf(os.Stderr, "render: %d error(s), %d warning(s) — output may be incomplete\n", errCount, warnCount)
		}
	}

	if !flagReport {
		scene := isotopo.RenderScene(doc)
		topologySVG, renderErrors = scene.SVG, scene.Errors
	}
	if len(renderErrors) > 0 {
		for _, issue := range renderErrors {
			fmt.Fprintf(os.Stderr, "error: %s — %s\n", issue.Path, issue.Message)
		}
		return 3, nil
	}
	// An empty topology SVG means the document resolved to no renderable
	// scene (no scene node, or a scene with no parts). Writing a 0-byte
	// topology.svg and exiting 0 is the worst case for an agent: a green
	// light over an empty canvas. Attribute it and fail the exit code.
	emptyScene := topologySVG == ""
	if emptyScene {
		fmt.Fprintln(os.Stderr, "render: document produced no scene — no renderable nodes were resolved (expected a scene node with parts under 'nodes')")
	}
	if err := writeFile(filepath.Join(outDir, "topology.svg"), []byte(topologySVG)); err != nil {
		return 1, err
	}

	sourceFilename := "topology." + sourceLang
	if err := writeFile(filepath.Join(outDir, sourceFilename), data); err != nil {
		return 1, err
	}

	absCopy, err := filepath.Abs(filepath.Join(outDir, sourceFilename))
	if err != nil {
		absCopy = sourceFilename
	}
	var topologyHTML string
	if state == nil {
		topologyHTML = isotopo.TopologyHTML(topologySVG, string(data), sourceLang, absCopy)
	} else {
		projectPath := filepath.Join(outDir, "topology.isotopo.json")
		original, e := os.Stat(in)
		if e != nil {
			return 1, e
		}
		if target, e := os.Stat(projectPath); e != nil || !os.SameFile(original, target) {
			if err := writeFile(projectPath, encoded); err != nil {
				return 1, err
			}
		}
		topologyHTML = isotopo.DesignTopologyHTML(topologySVG, string(data), sourceLang, absCopy, *state)
	}
	if err := writeFile(filepath.Join(outDir, "topology.html"), []byte(topologyHTML)); err != nil {
		return 1, err
	}

	parts := isotopo.RenderParts(doc)
	frags := isotopo.PartFragments(doc)
	ids := isotopo.PartIDs(doc)
	for _, id := range ids {
		svg := parts[id]
		if svg == "" {
			continue
		}
		if err := writeFile(filepath.Join(nodesDir, id+".svg"), []byte(svg)); err != nil {
			return 1, err
		}
		var fragYAML []byte
		if f := frags[id]; f != nil {
			fragYAML, err = isotopo.MarshalFragmentYAML(f)
			if err != nil {
				return 1, err
			}
			if err := writeFile(filepath.Join(nodesDir, id+".yaml"), fragYAML); err != nil {
				return 1, err
			}
		}
		nodeHTML := isotopo.NodeHTML(id, svg, string(fragYAML))
		if err := writeFile(filepath.Join(nodesDir, id+".html"), []byte(nodeHTML)); err != nil {
			return 1, err
		}
	}

	indexHTML := isotopo.NodesIndexHTML(ids)
	if err := writeFile(filepath.Join(nodesDir, "_index.html"), []byte(indexHTML)); err != nil {
		return 1, err
	}

	fmt.Fprintf(os.Stderr, "rendered %d node(s) into %s\n", len(ids), outDir)

	// Exit-code contract (mirrors validate): errors or an empty scene fail
	// the render so an agent gating on the exit code never treats a broken
	// or empty output as success. Warnings alone stay at 0.
	if errCount > 0 || emptyScene {
		return 3, nil
	}
	return 0, nil
}

// renderTopologySVG returns the topology-level scene SVG. Resolution
// is delegated to doc.Scene() so the CLI stays in sync with the
// library's scene rules.
func renderTopologySVG(doc *isotopo.Document) string {
	if scene := doc.Scene(); scene != nil {
		// --projection overrides whatever canvas.projection the document set.
		if flagProjection != "" {
			if doc.Canvas == nil {
				doc.Canvas = &isotopo.Canvas{}
			}
			doc.Canvas.Projection = flagProjection
		}
		return isotopo.RenderWithCanvas(scene, doc.Theme, doc.Canvas, doc.Annotations)
	}
	return ""
}
