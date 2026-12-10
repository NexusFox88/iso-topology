package diagnostics

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"testing"
)

func TestGroupRouteSubmittedInk(t *testing.T) {
	n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{ID: "group", Shape: "group", Label: "Platform", Parts: []*model.CompositePart{{ID: "service", Shape: "rectangle"}}}}}
	resolved := layout.ResolvedLayout(n, nil)
	var ink geometry.ScreenRegion
	for _, p := range scene.LowerCompositeParts(resolved.Parts, 0, 0, 0, resolved.GridStep) {
		if *model.CompositePartGroupLabel(p) {
			ink = scene.PartContentRegions(p, nil, "text")
		}
	}
	if len(ink) == 0 {
		t.Fatal("fixture has no caption ink")
	}
	poly := ink[0]
	var cx, cy float64
	for _, p := range poly {
		cx += p[0] / float64(len(poly))
		cy += p[1] / float64(len(poly))
	}
	d := &routing.ConnectorDrawing{Kind: "polyline", StrokeWidth: 2, ProjectionOrigin: [2]float64{700, 300}, Points: [][2]float64{{cx - 100 + 700, cy + 300}, {cx + 100 + 700, cy + 300}}, Coverage: routing.ConnectorBodyCoverage{Spans: []routing.ConnectorCoverSpan{{Segment: 0, T0: 0, T1: 1}}}}
	observed := &render.SceneResult{Routes: []routing.ConnectorRoute{{Index: 3, Drawing: d}}}
	defects := GroupRouteDefects(n, nil, nil, observed)
	if len(defects) != 1 {
		t.Fatalf("missed submitted caption collision: %+v", defects)
	}
	for k := range defects {
		if k.Edge != 3 || k.A != "group" {
			t.Fatalf("unstable identity: %+v", k)
		}
	}
	d.Coverage.Spans[0].OpaqueParts = []string{"foreground"}
	if len(GroupRouteDefects(n, nil, nil, observed)) != 0 {
		t.Fatal("hidden route counted")
	}
	d.Coverage.Spans[0].OpaqueParts = nil
	for i := range d.Points {
		d.Points[i][1] += 1000
	}
	if len(GroupRouteDefects(n, nil, nil, observed)) != 0 {
		t.Fatal("distant route counted")
	}
}

// Screen labels have no iso-plane ink: nil must not act as an unbounded mask.
func TestGroupRouteScreenCaptionDoesNotCoverCanvas(t *testing.T) {
	n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{ID: "group", Shape: "group", Label: "Platform", Parts: []*model.CompositePart{{ID: "service", Shape: "rectangle"}}}}}
	theme := &model.Theme{}
	theme.Text = &model.Text{Orient: "screen"}
	d := &routing.ConnectorDrawing{Kind: "polyline", StrokeWidth: 2, Points: [][2]float64{{1000, 1000}, {1200, 1000}}, Coverage: routing.ConnectorBodyCoverage{Spans: []routing.ConnectorCoverSpan{{Segment: 0, T0: 0, T1: 1}}}}
	if got := GroupRouteDefects(n, theme, nil, &render.SceneResult{Routes: []routing.ConnectorRoute{{Drawing: d}}}); len(got) != 0 {
		t.Fatalf("empty caption geometry treated as a canvas mask: %+v", got)
	}
}
