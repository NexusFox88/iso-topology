package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/reading"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

// designCommand keeps generated placement beside the untouched source. Explicit
// --state makes replay independent of the current directory or process history.
func designCommand(args []string) error {
	fs := flag.NewFlagSet("design", flag.ContinueOnError)
	clone := fs.String("clone", "", "copy a group or comma-separated sibling IDs with internal links")
	reconnect := fs.String("reconnect", "", "with --clone, also connect the copy to these zero-based external edge indices")
	statePath := fs.String("state", "", "previous layout-state.json; saved separately from source")
	width := fs.Float64("width", 0, "intended display width in pixels (160–10000)")
	purpose := fs.String("purpose", "", "overview, explanation or deployment; retained in saved projects")
	readingViews := fs.Bool("reading-views", false, "include measured same-source detail views and complete coverage report")
	reflow := fs.Bool("reflow", false, "recompose unlocked nodes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *reconnect != "" && *clone == "" {
		return fmt.Errorf("--reconnect requires --clone")
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("usage: isotopo design [--state file] [--width 960] [--reading-views] [--reflow] <input.yaml|input.d2|-> <output-dir>")
	}
	in, out := fs.Arg(0), fs.Arg(1)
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
	lang, ext, data, previous, err := decodeInput(in, data)
	if err != nil {
		return err
	}
	opts := isotopo.DesignOptions{Width: *width, Reflow: *reflow, Purpose: *purpose, Previous: previous}
	doc, err := isotopo.LoadInput(context.Background(), lang, data, isotopo.LayoutDagre)
	if err != nil {
		return err
	}
	if *statePath != "" {
		encoded, err := os.ReadFile(*statePath)
		if err != nil {
			return fmt.Errorf("read layout state: %w", err)
		}
		opts.Previous = &isotopo.LayoutState{}
		if err := json.Unmarshal(encoded, opts.Previous); err != nil {
			return fmt.Errorf("parse layout state: %w", err)
		}
	}
	var result isotopo.DesignResult
	var summary editing.CloneSummary
	if *clone != "" {
		ids := strings.Split(*clone, ",")
		summary, err = editing.DescribeCloneLinks(data, ids, *reconnect)
		if err != nil {
			return err
		}
		data, result, err = isotopo.ApplyDesignOpText(lang, data, isotopo.EditOp{Kind: "clone", IDs: ids, Fields: map[string]string{"reconnect": *reconnect}}, opts)
		if err == nil {
			doc, err = isotopo.ParseYAML(data)
		}
	} else {
		result, err = isotopo.DesignScene(doc, opts)
	}
	if err != nil {
		return err
	}
	var bundle *isotopo.ReadingBundle
	if *readingViews {
		target := *width
		if target == 0 {
			target = 960
		}
		b, e := isotopo.BuildReadingBundle(doc, target)
		if e != nil {
			return e
		}
		bundle = &b
	}
	issues := result.Issues
	if lang != "d2" {
		issues = append(issues, isotopo.UnknownKeyIssues(data)...)
	}
	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "%s: %s: %s\n", issue.Severity, issue.Path, issue.Message)
	}
	state, err := json.MarshalIndent(result.State, "", "  ")
	if err != nil {
		return err
	}
	report, err := json.MarshalIndent(result.Report, "", "  ")
	if err != nil {
		return err
	}
	portable, err := editing.PortableServiceSource(lang, data)
	if err != nil {
		return err
	}
	project, err := json.MarshalIndent(isotopo.DesignProject{Version: 1, Format: lang, Source: string(portable), State: result.State}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	for _, file := range []struct {
		name string
		data []byte
	}{
		{"topology.svg", []byte(result.Scene.SVG)},
		{"source" + ext, data},
		{"layout-state.json", state},
		{"report.json", report},
		{"project.isotopo.json", project},
	} {
		if err := writeFile(filepath.Join(out, file.name), file.data); err != nil {
			return err
		}
	}
	if *clone != "" {
		meta, e := json.MarshalIndent(summary, "", "  ")
		if e != nil {
			return e
		}
		if e = writeFile(filepath.Join(out, "clone.json"), meta); e != nil {
			return e
		}
		fmt.Fprintln(os.Stderr, string(meta))
	}
	if bundle != nil {
		if _, err := reading.Write(out, *bundle, doc); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "reading coverage complete: %t; inspect reading/README.md\n", bundle.Complete)
	}
	fmt.Fprintf(os.Stderr, "designed %s: %s, %d candidates, movement %.2f; inspect report.json and topology.svg\n", out, result.Candidate, result.Candidates, result.Movement)
	return nil
}
