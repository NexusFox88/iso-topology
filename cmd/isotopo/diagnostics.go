package main

import (
	"encoding/json"
	"flag"
	"fmt"
	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/catalog"
	"io"
	"os"
	"path/filepath"
)

// evaluateFile scores the document's auto-layout connection quality from the
// flat top-down geometry and prints the scorecard as JSON. With outDir set, it
// also writes an annotated plan.svg (crossings + tunnelling edges in red).
func evaluateFile(in, outDir string) error {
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
	sourceLang, _ := classifyInput(in)
	doc, err := loadDocument(sourceLang, data)
	if err != nil {
		return err
	}
	scene := doc.Scene()
	if scene == nil {
		return fmt.Errorf("document has no scene to evaluate")
	}
	svg, planReport := isotopo.RenderPlanAnnotated(scene, doc.Theme, doc.Canvas)
	isoReport := isotopo.EvaluateIso(scene, doc.Theme, doc.Canvas)
	// Report readability alongside both the simplified preview routes
	// and the actual isometric routes.
	readability := isotopo.Readability(doc)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"readability": readability,
		"plan":        planReport,
		"iso":         isoReport,
		// composition = the POSITIVE aesthetics half (balance / alignment /
		// rhythm / aspect / hero dominance / color discipline), report-only,
		// with located findings an agent can act on.
		"composition": isotopo.EvaluateComposition(doc),
	}); err != nil {
		return err
	}
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return err
		}
		if err := writeFile(filepath.Join(outDir, "plan.svg"), []byte(svg)); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "wrote", filepath.Join(outDir, "plan.svg"))
	}
	return nil
}

// repairFile runs the projection-repair loop against the file and either
// reports the fixes (dry-run) or persists them into the source, comment-
// preserved. Exit codes: 0 = already clean, 2 = repairs found (and applied
// when write is set) — so an agent can gate on the code alone.
func repairFile(in string, write bool) (int, error) {
	data, err := os.ReadFile(in)
	if err != nil {
		return 1, err
	}
	lang, _ := classifyInput(in)
	out, fixes, err := isotopo.RepairSourceWithOptions(lang, data, isotopo.RepairOptions{Compose: flagCompose})
	if err != nil {
		return 1, err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{
		"fixes":   fixes,
		"changed": len(fixes) > 0,
		"written": write && len(fixes) > 0,
	})
	if len(fixes) == 0 {
		return 0, nil
	}
	if write {
		if err := os.WriteFile(in, out, 0o644); err != nil {
			return 1, err
		}
		fmt.Fprintf(os.Stderr, "repair: %d fix(es) written to %s\n", len(fixes), in)
	} else {
		fmt.Fprintf(os.Stderr, "repair: %d fix(es) available — re-run with --write to persist\n", len(fixes))
	}
	return 2, nil
}

// validateFile parses the input and runs Validate, emitting structured
// JSON of any issues. Exit code: 0 = clean, 2 = warnings only, 3 = any
// errors. Designed for agent CI loops.
func validateFile(in string) (int, error) {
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
	doc, sourceLang, data, state, err := loadView(in, data)
	if err != nil {
		// Parse failure is a single hard error — emit as one Issue so
		// agents have a uniform JSON contract.
		out := map[string]any{
			"issues": []any{
				map[string]any{
					"severity": "error",
					"path":     "$",
					"message":  fmt.Sprintf("parse failed: %s", err),
				},
			},
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return 3, nil
	}
	issues := isotopo.Validate(doc)
	if sourceLang != "d2" {
		issues = append(issues, isotopo.UnknownKeyIssues(data)...)
	}
	// Flag issues the projection-repair loop clears on its own, so an agent can
	// tell "run `isotopo repair --write`" apart from "edit the source by hand".
	if state == nil {
		if repairedDoc, err := loadDocument(sourceLang, data); err == nil {
			isotopo.RepairAndReport(repairedDoc)
			after := isotopo.Validate(repairedDoc)
			if sourceLang != "d2" {
				after = append(after, isotopo.UnknownKeyIssues(data)...)
			}
			issues = isotopo.MarkRepairable(issues, after)
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{"issues": issues})
	for _, i := range issues {
		if i.Severity == isotopo.SeverityError {
			return 3, nil
		}
	}
	if len(issues) > 0 {
		return 2, nil
	}
	return 0, nil
}

// emitCapabilities writes the structured capability report as
// pretty-printed JSON. Agents call this at startup to learn what
// shapes, primitives, layouts, and style keys are available without
// reading source.
func emitCapabilities(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(isotopo.CapabilityReport())
}

// capabilitiesCommand preserves the full report by default and offers the same
// executable source example as MCP without loading the full icon inventory.
func capabilitiesCommand(args []string, w io.Writer) error {
	f := flag.NewFlagSet("capabilities", flag.ContinueOnError)
	section := f.String("section", "full", "quickstart, full, icons, themes or shapes")
	query := f.String("query", "", "comma-separated names for icons, themes or shapes")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("capabilities: unexpected arguments")
	}
	if *query != "" && *section != "icons" && *section != "themes" && *section != "shapes" {
		return fmt.Errorf("capabilities: --query requires --section icons, themes or shapes. For the source grammar use --section quickstart")
	}
	switch *section {
	case "icons", "themes", "shapes":
		matches, err := catalog.Lookup(*section, *query)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, matches)
		return err
	case "full":
		return emitCapabilities(w)
	case "quickstart":
		_, err := fmt.Fprintln(w, catalog.QuickstartCapabilities())
		return err
	default:
		return fmt.Errorf("capabilities: section must be quickstart or full")
	}
}
