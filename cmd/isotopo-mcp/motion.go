package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/NexusFox88/iso-topology/cmd/internal/playback"
	"github.com/NexusFox88/iso-topology/internal/motion"
)

func motionTool() map[string]any {
	return map[string]any{
		"name": "iso_motion", "annotations": map[string]any{"readOnlyHint": true},
		"description": "Validate, preview, edit or export an inline motion score without touching disk. Provide a project object and separate YAML or JSON score string. Use exact directed endpoints. For a hold edit pass track ID, zero-based step and hold_ms with both hashes from validation. Preview before exporting the new score. Export returns one inline artifact. Use changes with baseline, project and optional expect for a read-only replay of rewiring.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"action", "project"}, "additionalProperties": false,
			"properties": map[string]any{
				"action":   map[string]any{"type": "string", "enum": []string{"validate", "preview", "edit", "export", "changes"}},
				"baseline": map[string]any{"type": "object"}, "expect": map[string]any{"type": "object"},
				"project": map[string]any{"type": "object"}, "score": map[string]any{"type": "string", "maxLength": motion.MaxSize},
				"scene": map[string]any{"type": "string"}, "projection": map[string]any{"type": "string", "enum": []string{"iso", "top"}},
				"project_sha256": map[string]any{"type": "string"}, "motion_sha256": map[string]any{"type": "string"},
				"at_ms":    map[string]any{"type": "integer", "minimum": 0},
				"artifact": map[string]any{"type": "string", "enum": []string{"diagram.motion.svg", "diagram.svg", "steps.txt", "player.html", "manifest.json"}},
				"change": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"track", "step", "hold_ms"}, "properties": map[string]any{
					"track": map[string]any{"type": "string"}, "step": map[string]any{"type": "integer", "minimum": 0}, "hold_ms": map[string]any{"type": "integer", "minimum": 0},
				}},
			},
		},
	}
}

func callMotion(parent context.Context, args json.RawMessage) (string, bool) {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	var req struct {
		Baseline    json.RawMessage `json:"baseline"`
		Expect      json.RawMessage `json:"expect"`
		Project     json.RawMessage `json:"project"`
		Action      string          `json:"action"`
		Score       string          `json:"score"`
		Scene       string          `json:"scene"`
		Projection  string          `json:"projection"`
		ProjectHash string          `json:"project_sha256"`
		ScoreHash   string          `json:"motion_sha256"`
		Change      *struct {
			Track string `json:"track"`
			Step  *int   `json:"step"`
			Hold  *int   `json:"hold_ms"`
		} `json:"change"`
		Frame    int    `json:"at_ms"`
		Artifact string `json:"artifact"`
	}
	bad := func(err error) (string, bool) { return "motion: " + err.Error(), true }
	d := json.NewDecoder(bytes.NewReader(args))
	d.DisallowUnknownFields()
	if err := d.Decode(&req); err != nil {
		return bad(err)
	}
	if d.Decode(new(any)) != io.EOF {
		return "motion: expected one request", true
	}
	if req.Frame < 0 {
		return "motion: negative frame", true
	}
	if req.Action == "changes" {
		if len(req.Baseline) == 0 || req.Score != "" || req.ProjectHash != "" || req.ScoreHash != "" || req.Scene != "" || req.Change != nil || req.Frame != 0 || req.Projection != "" {
			return "motion: changes requires project, baseline and optional expect or artifact only", true
		}
		out, err := playback.Changes(ctx, req.Baseline, req.Project, req.Expect, serverVersion)
		if err != nil {
			return bad(err)
		}
		if req.Artifact == "" {
			req.Artifact = "player.html"
		}
		switch req.Artifact {
		case "player.html", "diagram.motion.svg", "diagram.svg", "steps.txt", "manifest.json":
		default:
			return "motion: unsupported artifact", true
		}
		data, err := json.Marshal(map[string]any{"report": out.Report, "review": json.RawMessage(out.Files["review.json"]), "artifact": map[string]string{"name": req.Artifact, "data": string(out.Files[req.Artifact])}})
		if err != nil {
			return bad(err)
		}
		return string(data), false
	}
	if len(req.Baseline)+len(req.Expect) > 0 {
		return "motion: only changes accepts baseline and expect", true
	}
	switch req.Action {
	case "edit", "export", "validate", "preview":
	default:
		return "motion: unknown action", true
	}
	score := []byte(req.Score)
	if req.Action == "edit" || req.Action == "export" || req.ProjectHash != "" || req.ScoreHash != "" {
		if req.ProjectHash != playback.Hash(req.Project) || req.ScoreHash != playback.Hash(score) {
			return "motion: stale or missing hashes. Validate this project and score again.", true
		}
	}
	result := map[string]any{}
	if req.Action == "edit" {
		change := req.Change
		if change == nil || change.Hold == nil || change.Step == nil {
			return "motion: supply track, step and hold_ms", true
		}
		candidate, old, err := motion.EditHold(score, req.Scene, motion.HoldEdit{Track: change.Track, Step: *change.Step, Hold: *change.Hold})
		if err != nil {
			return bad(err)
		}
		score = candidate
		result["patch"] = map[string]any{"track": change.Track, "step": *change.Step, "before_ms": old, "after_ms": *change.Hold}
		result["score"] = string(score)
	} else if req.Change != nil {
		return "motion: only edit accepts a change", true
	}
	out, err := playback.Prepare(ctx, req.Project, score, playback.Options{Scene: req.Scene, Projection: req.Projection, Version: serverVersion})
	if err != nil {
		return bad(err)
	}
	switch req.Action {
	case "preview":
		frame, err := out.Drawing.Frame(out.Report.Timeline, req.Frame)
		if err != nil {
			return bad(err)
		}
		result["svg"] = frame
	case "export":
		if err := out.Export(ctx, nil); err != nil {
			return bad(err)
		}
		if req.Artifact == "" {
			req.Artifact = "diagram.motion.svg"
		}
		switch req.Artifact {
		case "diagram.motion.svg", "diagram.svg", "player.html", "steps.txt", "manifest.json":
			result["artifact"] = map[string]string{"name": req.Artifact, "data": string(out.Files[req.Artifact])}
		default:
			return bad(fmt.Errorf("unsupported artifact"))
		}
	}
	if ctx.Err() != nil {
		return bad(ctx.Err())
	}
	result["report"] = out.Report
	raw, err := json.Marshal(result)
	if err != nil {
		return bad(err)
	}
	return string(raw), false
}

// The example deliberately contains no layout coordinates. Substitute an
// actual pair of endpoints from the project, including ports when ambiguous.
func motionCapabilities() string {
	data, _ := json.Marshal(map[string]any{
		"version": 1, "tool": "iso_motion", "effects": motion.Effects(), "node_effects": motion.NodeEffects(), "states": motion.States(),
		"projection": []string{"iso", "top"}, "max_score_bytes": motion.MaxSize,
		"workflow": []string{
			"Keep the project unchanged. Replace the example endpoints with a unique directed pair from the project.",
			"Validate the project and score together. Select a scene by ID if there is more than one.",
			"Preview at_ms. Use the report's project_sha256 and motion_sha256 for edit and export.",
			"Review the returned patch before saving the proposed score. Revalidate after project edits.",
			"For a revision replay supply baseline and project with action changes instead of a score.",
		},
		"example_yaml": `version: 1
scenes:
  - id: request
    title: Follow a request
    summary: Inspect the handoff from the API to the worker.
    duration_ms: 2400
    tracks:
      - id: path
        effect: trace
        steps:
          - from: api.port-front
            to: worker.port-left
            duration_ms: 1200
            hold_ms: 500
            caption: Send work to the worker.
`,
		"restrictions": []string{
			"The renderer uses existing routes and stable identifiers. No remote resources, scripts, file paths or generated wires.",
			"Lift uses a single dedicated isometric scene. Cubes and capacities have planar fallbacks.",
			"HTML can switch scenes. A standalone SVG plays the selected scene. For MP4 and GIF use the CLI.",
		},
	})
	return string(data)
}
