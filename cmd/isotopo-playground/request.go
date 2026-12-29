package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Portable appearances carry geometry with the source. Bound the whole request
// before decoding; meshasset additionally enforces aggregate geometry budgets.
const maxSource = 2 * 1024 * 1024

var externalAsset = regexp.MustCompile(`(?i)(https?://|file:|javascript:|data:)`)

// The AWS tutorial and its exported projects carry four reviewed inline
// icons. Accept only their exact bytes, including the MIME prefix. No user-
// supplied SVG, arbitrary data URL or remote resource is enabled.
var inlineAWSIcon = regexp.MustCompile(`"data:image/svg[+]xml;base64,[A-Za-z0-9+/=]+"`)

// Only skip the exact reviewed inline catalog line of each shipped project.
// Every other line (including other data URLs) is still checked normally.
func withoutCatalogs(src string) string {
	if !strings.Contains(src, "  serviceAssets: {") {
		return src
	}
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(line, "  serviceAssets: {") {
			switch fmt.Sprintf("%x", sha256.Sum256([]byte(line))) {
			case "bcaedbbea0646e0ba4477f995b8ad4af2bdc320a99339fafee67ac90684ab1ef": // aws-dual-az
				continue
			case "97f4396e3ed0939568fae9f63a835b8e2a596b40d3767992820a69ca95e3215d": // azure-hub
				continue
			case "c65a26caf11a9d7ea9e21c789024cb4e065a6deb641ce21bb9f0a54fd046facb": // gcp-regions
				continue
			}
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func hasUntrustedAssets(src string) bool {
	src = withoutCatalogs(src)
	if !externalAsset.MatchString(src) {
		return false
	}
	rest := inlineAWSIcon.ReplaceAllStringFunc(src, func(quoted string) string {
		switch fmt.Sprintf("%x", sha256.Sum256([]byte(quoted[1:len(quoted)-1]))) {
		case "dddde891a088999205983d84a8f4130a76b0f9a5031804841c5fbfdbf5796750": // alb
			return `""`
		case "1eaff4169941dde29e1078668c6b73f1af97dc7aea4c803616e856182cee7dd3": // api, worker
			return `""`
		case "efb7a76d23e05726bb1f3bfcb030592faec7d4c750f4ed0b9f4e09599599b240": // db
			return `""`
		case "b90dbc864a76ca94c0c51f3f8dee883e2a4d66b1f3dd3cc994b7b5f2c6c556fd": // cache
			return `""`
		}
		return quoted
	})
	return externalAsset.MatchString(rest)
}

type request struct {
	Paired   bool             `json:"paired,omitempty"`
	Exercise *exercise        `json:"exercise,omitempty"`
	Purpose  string           `json:"purpose,omitempty"`
	Source   string           `json:"source"`
	Op       *iso.EditOp      `json:"op,omitempty"`
	Previous *iso.LayoutState `json:"previous,omitempty"`
	Reflow   bool             `json:"reflow,omitempty"`
	Width    float64          `json:"width,omitempty"`
}
type appearanceSummary struct {
	Name  string `json:"name,omitempty"`
	Brief string `json:"brief,omitempty"`
}

type node struct {
	Appearance *appearanceSummary `json:"appearance,omitempty"`
	LabelField string             `json:"label_field,omitempty"`
	ID         string             `json:"id"`
	Label      string             `json:"label"`
}
type edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type response struct {
	Plan  string          `json:"plan,omitempty"`
	Model []iso.PartModel `json:"model,omitempty"`
	Edges []edge          `json:"edges,omitempty"`

	Comparison *comparison       `json:"comparison,omitempty"`
	Source     string            `json:"source"`
	SVG        string            `json:"svg,omitempty"`
	Nodes      []node            `json:"nodes,omitempty"`
	Issues     []iso.Issue       `json:"issues,omitempty"`
	Error      string            `json:"error,omitempty"`
	State      *iso.LayoutState  `json:"layout_state,omitempty"`
	Report     *iso.RenderReport `json:"report,omitempty"`
}

// process shares the CLI's parser, source-preserving edits and renderer.
// Each request is isolated; only the caller can accept the resulting source.
func process(raw string) response {
	var page browserSession
	return page.process(raw)
}

func (page *browserSession) process(raw string) (result response) {
	defer func() {
		if recover() != nil {
			result = response{Error: "This scene could not be rendered. Simplify it and try again."}
		}
	}()
	if len(raw) > maxSource*3 {
		return response{Error: "The playground accepts up to 2 MiB of YAML."}
	}
	var req request
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return response{Error: "Invalid request."}
	}
	result.Source = req.Source
	check := func(src string) (*iso.Document, error) {
		if len(src) > maxSource {
			return nil, fmt.Errorf("the playground accepts up to 2 MiB of YAML")
		}
		if hasUntrustedAssets(src) {
			return nil, fmt.Errorf("use bundled icons only; external assets are not supported in this playground")
		}
		doc, err := iso.ParseYAML([]byte(src))
		if err != nil {
			return nil, err
		}
		if len(iso.PartIDs(doc)) > 40 {
			return nil, fmt.Errorf("the playground supports up to 40 nodes; use the CLI for larger scenes")
		}
		return doc, nil
	}
	original, err := check(req.Source)
	if err != nil {
		result.Error = err.Error()
		return
	}
	src := []byte(req.Source)
	if ex := req.Exercise; ex != nil {
		if _, err := check(ex.Before.Source); err != nil || ex.Before.Format != "yaml" || ex.Before.Version != 1 {
			return response{Error: "Invalid reference project."}
		}
		if ex.Apply {
			if req.Op != nil {
				return response{Error: "Choose one edit."}
			}
			src, err = ex.edit(original, src)
			if err != nil {
				return response{Error: err.Error()}
			}
		}
	}
	if req.Op != nil {
		switch req.Op.Kind {
		case "move":
			if !req.Paired || req.Op.Target != "node" {
				return response{Error: "Choose a component to move."}
			}
		case "set-field", "add", "delete", "add-edge", "set-appearance":
		default:
			result.Error = "Unsupported playground edit."
			return
		}
		if req.Op.Kind == "add" && req.Op.Fields["sizing"] == "" {
			if req.Op.Fields == nil {
				req.Op.Fields = map[string]string{}
			}
			req.Op.Fields["sizing"] = "auto"
		}
		edited, err := iso.ApplyOpText("yaml", src, *req.Op)
		if err != nil {
			result.Error = err.Error()
			return
		}
		src = edited
	}
	doc, err := check(string(src))
	if err != nil {
		result.Error = err.Error()
		return
	}
	result.Issues = append(iso.Validate(doc), iso.UnknownKeyIssues(src)...)
	for _, issue := range result.Issues {
		if issue.Severity == iso.SeverityError {
			result.Error = "Fix the YAML diagnostics before rendering."
			return
		}
	}
	options := iso.DesignOptions{Previous: req.Previous, Reflow: req.Reflow, Width: req.Width, Purpose: req.Purpose}
	designed, err := iso.DesignScene(doc, options)
	if err != nil {
		result.Error = err.Error()
		return
	}
	result.SVG, result.State, result.Report = designed.Scene.SVG, &designed.State, &designed.Report
	// Geometry warnings must describe the submitted design, not the unresolved
	// architecture (whose omitted coordinates can all initially be zero).
	result.Issues = append(designed.Issues, iso.UnknownKeyIssues(src)...)
	if result.SVG == "" {
		result.Error = "Add a scene with at least one node."
		return
	}
	if req.Paired {
		if req.Exercise != nil || doc.Canvas.Projection == "top" {
			return response{Error: "Open the original isometric project."}
		}
		plan, _ := engine.PreviewDesignWithReport(designed, "top")
		if plan.SVG == "" || len(designed.Scene.Model) == 0 {
			return response{Error: "Could not build both views."}
		}
		result.Model = designed.Scene.Model
		result.Plan = plan.SVG
		for _, e := range doc.Scene().Connectors {
			result.Edges = append(result.Edges, edge{e.From, e.To})
		}
	}
	result.Source = string(src)
	if ex := req.Exercise; ex != nil {
		result.Comparison = page.compare(*ex, &result, doc, designed, options)
	}
	appearances := map[string]*appearanceSummary{}
	scene.WalkAtomicParts(doc.Scene().Parts, func(p *iso.CompositePart) {
		if p.Appearance != nil {
			if asset, ok := doc.Assets[p.Appearance.Asset]; ok {
				summary := &appearanceSummary{Name: asset.Name}
				if asset.Recipe != nil {
					summary.Brief = asset.Recipe.Brief
				}
				appearances[p.ID] = summary
			}
		}
	})
	for _, id := range iso.PartIDs(doc) {
		label := id
		labelField := "label"
		fields, e := iso.Fields("yaml", src, "node", id, 0)
		if e == nil {
			for _, f := range fields {
				if f.Path == "label" {
					label = f.Value
				}
			}
			for _, f := range fields {
				if f.Path == "content.header" && f.Value != "" {
					label = f.Value
					labelField = "content.header"
				}
			}
		}
		result.Nodes = append(result.Nodes, node{ID: id, Label: label, LabelField: labelField, Appearance: appearances[id]})
	}
	return
}
