package diagnostics

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// GroupRouteDefects compares submitted polyline stroke envelopes with group
// caption line ink in projected world coordinates. Known body-covered spans
// are excluded. It is a conservative geometric observation, not a glyph-pixel
// visibility proof; curved routes and experimental depth clips are out of scope.
func GroupRouteDefects(n *model.Node, theme *model.Theme, canvas *model.Canvas, observed *render.SceneResult) quality.VisualDefects {
	out := quality.VisualDefects{}
	if n == nil || canvas != nil && canvas.Projection == "top" {
		return out
	}
	resolved := layout.ResolvedLayout(n, canvas)
	flat := scene.LowerCompositeParts(resolved.Parts, 0, 0, 0, resolved.GridStep)
	flat, _ = render.OrderCompositeParts(flat, canvas, resolved.GridStep)
	flat = scene.ResolveGroupLabelOcclusion(flat, theme)
	captions := map[string]geometry.ScreenRegion{}
	for _, p := range flat {
		if p != nil && *model.CompositePartGroupLabel(p) {
			// Screen-oriented captions are placed later by the screen-label
			// pipeline. An empty region is not a whole-canvas caption mask.
			if ink := scene.PartContentRegions(p, theme, "text"); len(ink) > 0 {
				captions[*model.CompositePartLabelFor(p)] = ink
			}
		}
	}
	if len(captions) == 0 {
		return out
	}
	if observed == nil {
		s := render.RenderSceneObserved(&model.Document{Nodes: map[string]*model.Node{"scene": n}, Theme: theme, Canvas: canvas}, true)
		observed = &s
	}
	for _, route := range observed.Routes {
		d := route.Drawing
		if d == nil || d.Kind != "polyline" || d.Spatial != nil {
			continue
		}
		var ink geometry.ScreenRegion
		// The opaque label backing can cover a title even if the line
		// itself clears it. Compare both in projected world coordinates.
		if model.UsesAutomaticPorts(canvas) && d.Label != nil {
			b := routing.ConnectorLabelRect(*d.Label)
			x, y := d.ProjectionOrigin[0], d.ProjectionOrigin[1]
			ink = append(ink, [][2]float64{{b.X0 - x, b.Y0 - y}, {b.X1 - x, b.Y0 - y}, {b.X1 - x, b.Y1 - y}, {b.X0 - x, b.Y1 - y}})
		}
		for _, span := range d.Coverage.Spans {
			if len(span.OpaqueParts) != 0 || span.Segment < 0 || span.Segment+1 >= len(d.Points) {
				continue
			}
			a, b := d.Points[span.Segment], d.Points[span.Segment+1]
			at := func(t float64) [2]float64 {
				return [2]float64{a[0] + (b[0]-a[0])*t - d.ProjectionOrigin[0], a[1] + (b[1]-a[1])*t - d.ProjectionOrigin[1]}
			}
			pieces, ok := geometry.SpatialRibbon(at(span.T0), at(span.T1), 0, 0, d.StrokeWidth/2+.03)
			if ok {
				for _, p := range pieces {
					ink = append(ink, p.Poly)
				}
			}
		}
		for id, caption := range captions {
			if area := geometry.RegionIntersectionArea(ink, caption); area > .1 {
				out[quality.VisualDefect{Kind: "group-caption-route", A: id, Edge: route.Index}] = area
			}
		}
	}
	return out
}

func GroupRouteReport(n *model.Node, theme *model.Theme, canvas *model.Canvas, observed *render.SceneResult) []ReportDefect {
	defects := GroupRouteDefects(n, theme, canvas, observed)
	var out []ReportDefect
	// Iterate authored connector order and lowered caption order deterministically.
	if n == nil {
		return out
	}
	resolved := layout.ResolvedLayout(n, canvas)
	for i := range n.Connectors {
		for _, p := range scene.LowerCompositeParts(resolved.Parts, 0, 0, 0, resolved.GridStep) {
			if p != nil && *model.CompositePartGroupLabel(p) && defects[quality.VisualDefect{Kind: "group-caption-route", A: *model.CompositePartLabelFor(p), Edge: i}] > 0 {
				out = append(out, ReportDefect{Kind: "group-caption-route", Severity: "warning", Location: fmt.Sprintf("connector[%d], %s", i, *model.CompositePartLabelFor(p)), Message: "Submitted polyline stroke intersects group caption ink outside known body-covered spans."})
			}
		}
	}
	return out
}
