package render

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// BindSpace reruns the renderer at each sample. Every frame owns a fresh
// document and router, so offsets and routing changes never enter the project.
func (m *MotionDrawing) BindSpace(ctx context.Context, doc *model.Document, t motion.Timeline, scenes int) error {
	if !slices.ContainsFunc(t.Events, func(e motion.Event) bool { return e.Effect == "lift" }) {
		return nil
	}
	if t.Projection != "iso" || scenes != 1 {
		return fmt.Errorf("use a dedicated single-scene isometric score to lift layers")
	}
	stamps := map[int]bool{0: true}
	for _, e := range t.Events {
		if e.Effect != "lift" {
			return fmt.Errorf("put flow and lift effects in separate presentations")
		}
		part := scene.FindPart(doc, e.Node)
		if part == nil || part.Offset == nil || scene.ParentOf(doc, e.Node) != "" {
			return fmt.Errorf("lift requires an explicitly positioned top-level part or group: %s", e.Node)
		}
		for i := 0; i*1000 < (e.End-e.Start)*30; i++ {
			stamps[e.Start+(i*1000+15)/30] = true
		}
		if e.End < t.Duration {
			stamps[e.End] = true
		}
	}
	if len(stamps) > 181 {
		return fmt.Errorf("use at most six seconds of active layer movement")
	}
	var times []int
	for at := range stamps {
		if at < t.Duration {
			times = append(times, at)
		}
	}
	slices.Sort(times)
	frames := make([]WorldFrame, 0, len(times))
	last := "initial"
	total := 0
	for _, at := range times {
		if err := ctx.Err(); err != nil {
			return err
		}
		heights := map[string]float64{}
		for _, e := range t.Events {
			if e.Start > at {
				break
			}
			p := math.Min(1, float64(at-e.Start)/float64(e.End-e.Start))
			p = p * p * (3 - 2*p)
			heights[e.Node] += p * (float64(e.Lift) - heights[e.Node])
		}
		frame := scene.CloneDocParts(doc)
		var changes strings.Builder
		for _, p := range frame.Scene().Parts {
			if z := heights[p.ID]; z != 0 {
				off := *p.Offset
				off.WZ += z
				p.Offset = &off
				fmt.Fprintf(&changes, "%q%.4f", p.ID, z)
			}
		}
		if changes.String() == last {
			continue
		}
		last = changes.String()
		svg := m.SVG
		if last != "" {
			result := RenderScene(frame)
			if len(result.Errors) > 0 || result.SVG == "" {
				return fmt.Errorf("layer render failed at %d ms", at)
			}
			drawing, err := InspectMotion(result.SVG, frame.Scene().Connectors)
			if err != nil {
				return fmt.Errorf("layer frame at %d ms: %w", at, err)
			}
			if len(drawing.Routes) != len(m.Routes) {
				return fmt.Errorf("lost a connection at %d ms", at)
			}
			svg = result.SVG
		}
		total += len(svg)
		if total > 128<<20 {
			return fmt.Errorf("layer animation too large, shorten the active movement")
		}
		frames = append(frames, WorldFrame{At: at, SVG: svg})
	}
	board, err := NewStoryboard(frames)
	if err == nil {
		m.board = board
	}
	return err
}
