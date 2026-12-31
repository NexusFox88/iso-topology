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
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
	"github.com/NexusFox88/iso-topology/cmd/internal/reading"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/layout"
)

// designCommand keeps generated placement beside the untouched source. Explicit
// --state makes replay independent of the current directory or process history.
func designCommand(args []string) error {
	fs := flag.NewFlagSet("design", flag.ContinueOnError)
	clone := fs.String("clone", "", "copy a group or comma-separated sibling IDs with internal links")
	reconnect := fs.String("reconnect", "", "with --clone, also connect the copy to these zero-based external edge indices")
	extract := fs.Bool("extract-source", false, "copy a saved project's editable source into a new file")
	statePath := fs.String("state", "", "previous project.isotopo.json or layout-state.json; saved separately from source")
	width := fs.Float64("width", 0, "intended display width in pixels (160–10000)")
	purpose := fs.String("purpose", "", "overview, explanation or deployment; retained in saved projects")
	deliver := fs.Bool("deliver", false, "publish a checked revision via current.json")
	seal := fs.Bool("seal-requirements", false, "freeze a brief and its inventory before writing the diagram")
	reqPath := fs.String("requirements", "", "sealed requirements JSON for --deliver")
	repair := fs.Bool("repair-missing", false, "include uniquely evidenced missing links in the checked revision")
	expectedPath := fs.String("expect-graph", "", "independent graph JSON to match before delivery")
	title := fs.String("review-title", "", "add a titled review sheet to a delivery")
	summaryText := fs.String("review-summary", "", "optional review sheet description")
	readable := fs.Bool("readable", false, "compose a readability-first diagram and retain this mode on reopen")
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
	if *seal {
		if fs.NFlag() != 1 && !(fs.NFlag() == 2 && *statePath != "") {
			return fmt.Errorf("--seal-requirements only accepts --state")
		}
		return sealRequirements(in, out, *statePath)
	}
	var parent []byte
	var contract *delivery.Contract
	if *reqPath != "" {
		if !*deliver {
			return fmt.Errorf("--requirements requires --deliver")
		}
		raw, e := os.ReadFile(*reqPath)
		if e != nil {
			return e
		}
		contract = new(delivery.Contract)
		if e = json.Unmarshal(raw, contract); e != nil {
			return e
		}
		if e = contract.Validate(); e != nil {
			return e
		}
	}
	if *repair && contract == nil {
		return fmt.Errorf("--repair-missing requires --requirements")
	}
	if *extract {
		if fs.NFlag() != 1 || !isStudioProject(in) {
			return fmt.Errorf("usage: isotopo design --extract-source project.isotopo.json new-file.yaml")
		}
		content, err := os.ReadFile(in)
		if err != nil {
			return err
		}
		project, err := isotopo.ParseDesignProject(content)
		if err != nil {
			return err
		}
		lang, _ := classifyInput(out)
		if lang != project.Format {
			return fmt.Errorf("choose a .%s output file", project.Format)
		}
		f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, writeErr := io.WriteString(f, project.Source)
		closeErr := f.Close()
		if writeErr != nil || closeErr != nil {
			os.Remove(out)
			if writeErr != nil {
				return writeErr
			}
			return closeErr
		}
		fmt.Fprintf(os.Stderr, "Source copied to %s. After editing, run isotopo design --deliver --state %q %q <new-output-dir>\n", out, in, out)
		return nil
	}
	var tx *delivery.Transaction
	var expected []byte
	var prep error
	if *title != "" || *summaryText != "" {
		if !*deliver || strings.TrimSpace(*title) == "" {
			return fmt.Errorf("a review sheet requires --deliver and --review-title")
		}
	}
	if *expectedPath != "" {
		if !*deliver {
			return fmt.Errorf("--expect-graph requires --deliver")
		}
		expected, prep = os.ReadFile(*expectedPath)
		if prep != nil {
			return prep
		}
	}
	if *deliver {
		if *readingViews || *clone != "" {
			return fmt.Errorf("preview edits and reading views separately before delivery")
		}
		tx, prep = delivery.Begin(out)
		if prep != nil {
			return prep
		}
	}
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
	if isStudioProject(in) {
		parent = data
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
		if isStudioProject(*statePath) {
			parent = encoded
			p, e := isotopo.ParseDesignProject(encoded)
			if e != nil {
				return fmt.Errorf("parse previous project: %w", e)
			}
			if p.Format != lang {
				return fmt.Errorf("previous project uses %s, input uses %s", p.Format, lang)
			}
			opts.Previous = &p.State
		} else {
			opts.Previous = &isotopo.LayoutState{}
			if err := json.Unmarshal(encoded, opts.Previous); err != nil {
				return fmt.Errorf("parse layout state: %w", err)
			}
		}
	}
	if tx != nil {
		data, doc, err = tx.Reconcile(contract, parent, lang, data, doc, &opts, *repair)
		if err != nil {
			return fmt.Errorf("blocked: %w", err)
		}
	}
	if *readable || *deliver {
		if err := delivery.CheckInput(doc, expected); err != nil {
			return fmt.Errorf("blocked: %w", err)
		}
	}
	if *readable {
		if e := editing.RequestReadingGrid(&opts); e != nil {
			return e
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
		result, err = isotopo.DesignScene(doc, editing.NewProjectOptions(doc, opts))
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
	if tx != nil {
		result.Issues = issues
		if e := delivery.CheckSavedWidth(opts, result); e != nil {
			return e
		}
		tx.Review = delivery.Review{Title: *title, Summary: *summaryText}
		fmt.Fprintln(os.Stderr, "Checking the saved project and its connections…")
		rev, err := tx.Commit(context.Background(), doc, result, lang, data, expected)
		if err != nil {
			if opts.Previous == nil && result.State.Presentation == "" && doc.Scene().Shape == "composite" {
				if _, reason := layout.CheckReadingInput(doc.Scene()); reason != nil {
					fmt.Fprintf(os.Stderr, "Automatic layout skipped: %v. For a new draft, omit unrequested place, position, offset and layout fields together. Keep all user constraints, labels and links.\n", reason)
				}
			}
			return fmt.Errorf("blocked: %w (checked %d candidates at %.0f px, current.json unchanged). Save a separate draft with design without --deliver", err, result.Candidates, result.State.DisplayWidth)
		}
		if c := tx.Requirements; c != nil {
			var authored []string
			for i, o := range c.Obligations {
				if o.Source == "inventory" {
					edge := c.Contract.Graph.Edges[i]
					authored = append(authored, edge.From+"→"+edge.To)
				}
			}
			if len(authored) > 0 {
				fmt.Fprintf(os.Stderr, "From the submitted inventory only (not independently parsed from prose): %s.\n", strings.Join(authored, ", "))
			}
			fmt.Fprintf(os.Stderr, "Requirements matched %d/%d direct links, %d roles, %d restored. History: %s. Evidence: %s\n", c.Report.Matched, c.Report.Required, len(c.Report.Bindings), len(c.Repaired), c.Contract.History, filepath.Join(out, rev.Revision, "requirements.json"))
		}
		if images := strings.Count(result.Scene.SVG, "<image "); images > 0 {
			fmt.Fprintf(os.Stderr, "Rendered SVG contains %d images. Automatic symbols are resolved from component names at render time and need no icon field in the source.\n", images)
		}
		fmt.Fprintf(os.Stderr, "checked %s · %s · %d parts, %d links · %s\n", rev.Checked, rev.Revision, len(rev.Graph.Nodes), len(rev.Graph.Edges), filepath.Join(out, rev.Revision, "project.isotopo.json"))
		if rev.Files["coverage.json"] != "" {
			fmt.Fprintf(os.Stderr, "Offline reader %s · static details %s\n", filepath.Join(out, rev.Revision, "read.html"), filepath.Join(out, rev.Revision, "details.md"))
		}
		fmt.Fprintf(os.Stderr, "SVG %s · %.0f px · %.2f px minimum type · %d bends · candidates checked: %d. Verified source and saved SVG on reopen.\nDelivery complete. Share the paths above. No further validation or file inspection is needed.\n", filepath.Join(out, rev.Revision, "topology.svg"), result.State.DisplayWidth, result.Report.Display.Targets[0].MinimumEmPX, result.Report.Readability.Bends, result.Candidates)
		return nil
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
	if len(parent) > 0 {
		c, e := delivery.ProjectContract(parent)
		if e != nil {
			return e
		}
		project, e = delivery.WithContract(project, c)
		if e != nil {
			return e
		}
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

func sealRequirements(in, out, state string) error {
	data, e := os.ReadFile(in)
	if e != nil {
		return e
	}
	var parent []byte
	if state != "" {
		parent, e = os.ReadFile(state)
		if e != nil {
			return e
		}
	}
	c, e := delivery.Seal(data, parent)
	if e != nil {
		return e
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		os.Remove(out)
		return e
	}
	for _, v := range c.Evidence.Spans {
		if v.Inferred {
			fmt.Fprintf(os.Stderr, "Brief also requires %s → %s at bytes %d..%d. Include this link.\n", v.From, v.To, v.Start, v.End)
		}
	}
	if state == "" {
		fmt.Fprintf(os.Stderr, "Suggested new source filename: diagram-%s.yaml. ", c.Digest[:8])
	}
	fmt.Fprintf(os.Stderr, "Inventory frozen in %s (%d roles, %d relations). Now finish the source and run design --deliver --requirements %s --repair-missing with the same state.\n", out, len(c.Graph.Nodes), len(c.Graph.Edges), out)
	return nil
}
