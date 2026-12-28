package main

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/NexusFox88/iso-topology/cmd/internal/handoff"
)

func viewsTool() map[string]any {
	return map[string]any{
		"name": "iso_views", "annotations": map[string]any{"readOnlyHint": true},
		"description": "Check named audience views against an inline .isotopo.json project. Supply version 1 YAML with a views list. Each view needs a name and projection (top or iso). Optional include, hide, collapse, labels, positions and styles refer to project part IDs. Inspect source_edges and defects in the manifest. Export files with isotopo bundle PROJECT DIRECTORY --views views.yaml.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"project", "views"}, "additionalProperties": false,
			"properties": map[string]any{"project": map[string]any{"type": "object", "required": []string{"version", "source", "layout_state"}}, "views": map[string]any{"type": "string", "minLength": 1}}}}
}
func callViews(ctx context.Context, raw json.RawMessage) (string, bool) {
	var args struct {
		Project json.RawMessage `json:"project"`
		Views   string          `json:"views"`
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&args); err != nil {
		return err.Error(), true
	}
	bundle, err := handoff.Build(ctx, args.Project, handoff.Options{Version: serverVersion, Views: []byte(args.Views)})
	if err != nil {
		return err.Error(), true
	}
	return string(bundle.Files["manifest.json"]), false
}
