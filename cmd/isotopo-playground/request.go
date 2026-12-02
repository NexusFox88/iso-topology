package main

import (
	"encoding/json"
	"fmt"
	"regexp"

	iso "github.com/MarkovWangRR/iso-topology"
)

const maxSource = 64 * 1024

var externalAsset = regexp.MustCompile(`(?i)(https?://|file:|javascript:|data:)`)

type request struct {
	Source string      `json:"source"`
	Op     *iso.EditOp `json:"op,omitempty"`
}
type node struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
type response struct {
	Source string      `json:"source"`
	SVG    string      `json:"svg,omitempty"`
	Nodes  []node      `json:"nodes,omitempty"`
	Issues []iso.Issue `json:"issues,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// process shares the CLI's parser, source-preserving edits and renderer.
// Each request is isolated; only the caller can accept the resulting source.
func process(raw string) (result response) {
	defer func() {
		if recover() != nil {
			result = response{Error: "This scene could not be rendered. Simplify it and try again."}
		}
	}()
	if len(raw) > maxSource*3 {
		return response{Error: "The playground accepts up to 64 KiB of YAML."}
	}
	var req request
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return response{Error: "Invalid request."}
	}
	result.Source = req.Source
	check := func(src string) (*iso.Document, error) {
		if len(src) > maxSource {
			return nil, fmt.Errorf("the playground accepts up to 64 KiB of YAML")
		}
		if externalAsset.MatchString(src) {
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
	if _, err := check(req.Source); err != nil {
		result.Error = err.Error()
		return
	}
	src := []byte(req.Source)
	if req.Op != nil {
		switch req.Op.Kind {
		case "set-field", "add", "delete", "add-edge":
		default:
			result.Error = "Unsupported playground edit."
			return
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
	iso.ApplyReadableProfile(doc)
	result.SVG = iso.RenderScene(doc).SVG
	if result.SVG == "" {
		result.Error = "Add a scene with at least one node."
		return
	}
	result.Source = string(src)
	for _, id := range iso.PartIDs(doc) {
		label := id
		fields, e := iso.Fields("yaml", src, "node", id, 0)
		if e == nil {
			for _, f := range fields {
				if f.Path == "label" {
					label = f.Value
				}
			}
		}
		result.Nodes = append(result.Nodes, node{ID: id, Label: label})
	}
	return
}
