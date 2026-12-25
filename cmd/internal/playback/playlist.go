package playback

import (
	"context"
	"fmt"
	"html/template"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
)

type playerStep struct {
	motion.Event
	Label  string
	Target string
}

type sceneView struct {
	Steps    []playerStep
	SVG      template.HTML
	Timeline motion.Timeline
}
type playlist struct {
	sceneView
	Alternates []sceneView
}

// Keep human-readable labels in the player, separate from the timeline IDs
// that clients use to rebind an edit to the same part.
func (o *Output) playerScene(svg string, t motion.Timeline) sceneView {
	v := sceneView{SVG: template.HTML(svg), Timeline: t}
	// Collapse adjacent segments only when the IDs, interval and narration
	// agree. Matching display names alone cannot establish connectivity.
	first := 0
	for i, e := range t.Events {
		step := playerStep{Event: e, Label: o.labels.route(e), Target: e.Node}
		if e.Effect == "revision" {
			step.Target = o.revisionFocus[e.Start]
		}
		if i > 0 && samePath(t.Events[i-1], e) {
			v.Steps[first].Label += " → " + o.labels.name(e.To)
			step.Label = ""
		} else {
			first = i
		}
		v.Steps = append(v.Steps, step)
	}
	return v
}

func samePath(a, b motion.Event) bool {
	return a.Effect == "dashes" && b.Effect == a.Effect &&
		a.Start == b.Start && a.End == b.End && a.Until == b.Until && a.Caption == b.Caption &&
		a.From != "" && a.To != "" && b.From != "" && b.To != "" &&
		model.ConnectorTarget(a.To) == model.ConnectorTarget(b.From)
}

// All scenes in one player share a projection and the exact same geometry.
// A standalone SVG always contains only the requested scene.
func (o *Output) playlist(ctx context.Context, dynamic string) (playlist, error) {
	selected := o.Report.Timeline
	list := playlist{sceneView: o.playerScene(dynamic, selected)}
	if len(o.scenes) < 2 {
		return list, nil
	}
	total := len(dynamic)
	for _, s := range o.scenes {
		if err := ctx.Err(); err != nil {
			return list, err
		}
		if s.ID == selected.ID {
			list.Alternates = append(list.Alternates, list.sceneView)
			continue
		}
		t, err := motion.Compile(s, selected.Projection, o.Drawing.Nodes, o.Drawing.Routes)
		if err != nil {
			return list, err
		}
		data, err := o.Drawing.Frame(t, -1)
		if err != nil {
			return list, err
		}
		total += len(data)
		if total > 32<<20 {
			return list, fmt.Errorf("combined player is larger than 32 MiB, split the score")
		}
		list.Alternates = append(list.Alternates, o.playerScene(data, t))
	}
	return list, nil
}
