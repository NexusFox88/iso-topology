package playback

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/review"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Keep the original and candidate geometry unchanged while a wire fades.
// Transition frames never contribute to the verification verdict.
func wireTransition(ctx context.Context, drawing render.MotionDrawing, changes []review.Edge, start int, entering bool) ([]render.WorldFrame, error) {
	if len(changes) == 0 {
		return nil, nil
	}
	edges := map[int]bool{}
	for _, change := range changes {
		count := 0
		for _, r := range drawing.Routes {
			if r.From == change.From && r.To == change.To {
				edges[r.Index] = true
				count++
			}
		}
		if count != 1 {
			return nil, fmt.Errorf("cannot identify unique rendered wire %s → %s, use side-by-side review", change.From, change.To)
		}
	}
	frames := make([]render.WorldFrame, 0, 6)
	for idx, pct := range []int{5, 17, 36, 64, 83, 95} {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !entering {
			pct = 100 - pct
		}
		svg, err := drawing.WireFrame(edges, pct)
		if err != nil {
			return nil, err
		}
		frames = append(frames, render.WorldFrame{At: start + idx*1000/30, SVG: svg})
	}
	return frames, nil
}

func disconnected(d iso.DesignResult, omit []review.Edge) (string, error) {
	doc := editing.DesignViewDocument(d, "iso")
	removed := map[review.Edge]bool{}
	for _, e := range omit {
		removed[e] = true
	}
	var kept []*model.Connector
	seen := map[review.Edge]bool{}
	for _, c := range doc.Scene().Connectors {
		edge := review.Edge{From: c.From, To: c.To}
		if seen[edge] && removed[edge] {
			return "", fmt.Errorf("ambiguous edge %s → %s, use side-by-side review", edge.From, edge.To)
		}
		seen[edge] = true
		if !removed[edge] {
			kept = append(kept, c)
		}
	}
	for _, e := range omit {
		if !seen[e] {
			return "", fmt.Errorf("missing endpoint pair")
		}
	}
	doc.Scene().Connectors = kept
	view := render.RenderScene(doc)
	if view.SVG == "" {
		return "", fmt.Errorf("could not draw intermediate connections")
	}
	return view.SVG, nil
}

func describeEdges(d iso.DesignResult, changes []review.Edge) string {
	doc := editing.DesignViewDocument(d, "iso")
	var labels []string
	name := func(ref string) string {
		if part := scene.FindPart(doc, model.ConnectorTarget(ref)); part != nil && part.Label != "" {
			return part.Label
		}
		return ref
	}
	for _, e := range changes {
		labels = append(labels, name(e.From)+" → "+name(e.To))
	}
	return strings.Join(labels, ", ")
}

// Changes only reads the two replayed projects. The verification verdict
// survives unchanged in review.json, including failures and unknowns.
func Changes(ctx context.Context, base, candidate, policy []byte, version string) (*Output, error) {
	req, err := json.Marshal(struct {
		Before json.RawMessage `json:"before"`
		After  json.RawMessage `json:"after"`
		Expect json.RawMessage `json:"expect,omitempty"`
	}{base, candidate, policy})
	if err != nil {
		return nil, err
	}
	result, pair, err := review.CompareDrawings(ctx, req)
	if err != nil {
		return nil, err
	}
	var report review.Report
	summary := "Compare both revisions. No rule supplied."
	switch r := result.(type) {
	case review.Report:
		report = r
	case review.Verdict:
		report = r.Report
		summary = "Rule check · " + r.Status
		if len(r.Violations) > 0 {
			if len(report.Connections.Removed) > 0 {
				summary += ". Observed removal: " + describeEdges(pair[0], r.Report.Connections.Removed) + "."
			}
			for _, v := range r.Violations {
				if v.Rule != "connections.remove" || v.Actual != 0 {
					continue
				}
				from, to, ok := strings.Cut(v.Object, " → ")
				if ok {
					summary += " Expected removal: " + describeEdges(pair[0], []review.Edge{{From: from, To: to}}) + "."
				}
			}
		}
	}
	changes := report.Connections
	if len(changes.Added)+len(changes.Removed) == 0 {
		return nil, fmt.Errorf("no rewiring detected, use project review")
	}
	if len(report.Nodes.Added) > 0 && len(report.Nodes.Removed) > 0 {
		return nil, fmt.Errorf("ambiguous node identity, use side-by-side review")
	}
	if len(report.Nodes.Moved) > 0 {
		summary += fmt.Sprintf(" · %d moved", len(report.Nodes.Moved))
	}
	timeline := motion.Timeline{ID: "revision", Title: "Which connection changed?", Projection: "iso", Summary: summary, Repeat: 1}
	var snapshots []render.WorldFrame
	revisionFocus := map[int]string{}
	add := func(i int, omit []review.Edge, caption string, ms int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		at := timeline.Duration
		doc := editing.DesignViewDocument(pair[i], "iso")
		if len(omit) > 0 {
			svg, err := disconnected(pair[i], omit)
			if err != nil {
				return err
			}
			if _, err = render.InspectMotion(svg, doc.Scene().Connectors); err != nil {
				return err
			}
			snapshots = append(snapshots, render.WorldFrame{At: at, SVG: svg})
		} else {
			view, _ := engine.PreviewDesignWithReport(pair[i], "iso")
			if view.SVG == "" {
				return fmt.Errorf("could not render the saved diagram")
			}
			drawing, err := render.InspectMotion(view.SVG, doc.Scene().Connectors)
			if err != nil {
				return err
			}
			drawing.BindArrows(view)
			if i == 0 {
				snapshots = append(snapshots, render.WorldFrame{At: at, SVG: view.SVG})
				fade, err := wireTransition(ctx, drawing, changes.Removed, at+ms-200, false)
				if err != nil {
					return err
				}
				snapshots = append(snapshots, fade...)
			} else {
				fade, err := wireTransition(ctx, drawing, changes.Added, at, true)
				if err != nil {
					return err
				}
				snapshots = append(snapshots, fade...)
				stamp := at
				if len(fade) > 0 {
					stamp += 200
				}
				snapshots = append(snapshots, render.WorldFrame{At: stamp, SVG: view.SVG})
			}
		}
		// The inspector zooms to the affected device only when this frame
		// has a single destination. Never infer an ID from the caption.
		focus := changes.Removed
		if i == 1 {
			focus = changes.Added
		}
		if len(focus) == 1 {
			revisionFocus[at] = model.ConnectorTarget(focus[0].To)
		}
		timeline.Duration += ms
		timeline.Events = append(timeline.Events, motion.Event{Track: "revision", Step: len(timeline.Events), Start: at, End: at + ms, Until: at + ms, Effect: "revision", Caption: caption})
		return nil
	}
	if err := add(0, nil, "Original wiring", 1400); err != nil {
		return nil, err
	}
	if len(changes.Removed) > 0 {
		if err := add(0, changes.Removed, "Disconnect "+describeEdges(pair[0], changes.Removed), 1450); err != nil {
			return nil, err
		}
	}
	if len(report.Nodes.Added) > 0 {
		if err := add(1, changes.Added, "Place "+strings.Join(report.Nodes.Added, ", "), 1300); err != nil {
			return nil, err
		}
	}
	ending := "Current wiring"
	if len(changes.Added) > 0 {
		ending = "Connect " + describeEdges(pair[1], changes.Added)
	}
	if err := add(1, nil, ending, 2500); err != nil {
		return nil, err
	}
	last := snapshots[len(snapshots)-1].SVG
	drawing := render.MotionDrawing{SVG: last}
	if err := drawing.WithFrames(snapshots); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	out := &Output{revisionFocus: revisionFocus, Report: Report{Version: version, Input: Hash(candidate), Baseline: Hash(base), Timeline: timeline}, Drawing: drawing, Files: map[string][]byte{
		"review.json": append(raw, '\n'), "before.isotopo.json": base, "project.isotopo.json": candidate, "before.svg": []byte(snapshots[0].SVG), "diagram.svg": []byte(last),
	}}
	if len(policy) > 0 {
		out.Files["expect.json"] = policy
	}
	if err := out.Export(ctx, nil); err != nil {
		return nil, err
	}
	return out, nil
}
