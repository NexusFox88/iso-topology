package playback

import (
	"context"
	"fmt"
	"html/template"

	"github.com/NexusFox88/iso-topology/internal/motion"
)

type sceneView struct {
	SVG      template.HTML
	Timeline motion.Timeline
}
type playlist struct {
	sceneView
	Alternates []sceneView
}

// All scenes in one player share a projection and the exact same geometry.
// A standalone SVG always contains only the requested scene.
func (o *Output) playlist(ctx context.Context, dynamic string) (playlist, error) {
	selected := o.Report.Timeline
	list := playlist{sceneView: sceneView{template.HTML(dynamic), selected}}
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
		list.Alternates = append(list.Alternates, sceneView{template.HTML(data), t})
	}
	return list, nil
}
