package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

func reviewTool() map[string]any {
	project := map[string]any{
		"type": "object", "required": []string{"version", "source", "layout_state"},
		"properties": map[string]any{
			"version":      map[string]any{"type": "integer", "enum": []int{1}},
			"source":       map[string]any{"type": "string", "minLength": 1},
			"format":       map[string]any{"type": "string", "enum": []string{"yaml", "json", "d2"}},
			"layout_state": map[string]any{"type": "object"},
		},
	}
	ids := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	edges := map[string]any{"type": "array", "items": map[string]any{
		"type": "object", "required": []string{"from", "to"}, "additionalProperties": false,
		"properties": map[string]any{"from": map[string]any{"type": "string"}, "to": map[string]any{"type": "string"}},
	}}
	object := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	}
	preserve := map[string]any{"type": "boolean", "default": true}
	expect := object(map[string]any{
		"version":     map[string]any{"type": "integer", "enum": []int{1}},
		"nodes":       object(map[string]any{"add": ids, "remove": ids, "labels": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}}),
		"connections": object(map[string]any{"add": edges, "remove": edges}),
		"preserve":    object(map[string]any{"positions": preserve, "routes": preserve}),
	})
	expect["required"] = []string{"version"}
	schema := object(map[string]any{"before": project, "after": project, "expect": expect})
	schema["required"] = []string{"before", "after"}
	return map[string]any{
		"name": "iso_review", "annotations": map[string]any{"readOnlyHint": true},
		"description": "Compare two complete inline .isotopo.json projects without writing files. Omit expect to inspect changes only. Pass a trusted version 1 expected delta to verify exact directed endpoints and counts, node IDs, labels and preserved geometry. Read status (pass, violation or unverified) and diagnostics. Do not derive the rules from the candidate.",
		"inputSchema": schema,
	}
}

func callReview(parent context.Context, args json.RawMessage) (string, bool) {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	result, err := review.Evaluate(ctx, args)
	if err != nil {
		return "review: " + err.Error(), true
	}
	data, err := json.Marshal(result)
	if err != nil {
		return "review: " + err.Error(), true
	}
	return string(data), false
}
