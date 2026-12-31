package routing

import (
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func TestAutomaticTrackClearsTallExtrusions(t *testing.T) {
	for _, shape := range []string{"rectangle", "cylinder"} {
		t.Run(shape, func(t *testing.T) {
			parts := []scene.PartInfo{
				{Id: "source", Shape: "rectangle", W: 156, D: 130, H: 24, OffWY: 100},
				{Id: "target", Shape: "rectangle", W: 156, D: 130, H: 24, OffWX: 880, OffWY: 100},
				{Id: "tower", Shape: shape, W: 240, D: 190, H: 230, OffWX: 372, OffWY: 250},
			}
			r := NewReadingRouter(parts, 31, 47)
			c := &model.Connector{From: "source", To: "target", Routing: "orthogonal"}
			r.PlanPorts([]*model.Connector{c})
			line, ok := r.Resolve(c)
			if !ok {
				t.Fatal("no bypass found")
			}
			body := PartBodyRegion(parts[2], 31, 47)
			for j, b := range line.Points[1:] {
				a := line.Points[j]
				for step := 0; step <= 500; step++ {
					f := float64(step) / 500
					if body.Contains([2]float64{a[0]*(1-f) + b[0]*f, a[1]*(1-f) + b[1]*f}) {
						t.Fatalf("stroke crosses the actual silhouette on segment %d: %v", j, line.Points)
					}
				}
			}
		})
	}
}

func TestAutomaticLabelAvoidsShortIncomingArrow(t *testing.T) {
	path := []readingPoint{{0, 0}, {54, 31}}
	tip := geometry.ScreenRect{X0: 35, Y0: 18, X1: 56, Y1: 35}
	x, y, ok := FitReadingLabel(path, 72, 20, nil, []geometry.ScreenRect{tip}, nil, true)
	box := geometry.ScreenRect{X0: x - 36, Y0: y - 10, X1: x + 36, Y1: y + 10}
	if !ok || box.Intersects(tip) || !ConnectorTextStrokeHits(box, []ConnectorTextStroke{{A: path[0], B: path[1]}}) {
		t.Fatalf("caption detached or on top of arrow: %v", box)
	}
}

func TestReadingTitleUsesTransformedInk(t *testing.T) {
	const tx, ty = 135., 90.
	project := func(u, v float64) [2]float64 {
		x, y := geometry.ProjectIso(u, v, 0)
		return [2]float64{x + tx, y + ty}
	}
	title := geometry.ScreenRegion{{project(300, 145), project(430, 145), project(430, 163), project(300, 163)}}
	r := NewReadingRouter([]scene.PartInfo{
		{Id: "pump", Shape: "rectangle", W: 156, D: 130, H: 24, OffWY: 100},
		{Id: "tank", Shape: "rectangle", W: 156, D: 130, H: 24, OffWX: 690, OffWY: 100},
	}, tx, ty)
	edge := &model.Connector{From: "pump", To: "tank", Routing: "orthogonal"}
	r.ReserveCaptions([]geometry.ScreenRegion{title})
	r.PlanPorts([]*model.Connector{edge})
	path, ok := r.Resolve(edge)
	if !ok || len(path.Points) != 2 || title.Contains([2]float64{(path.Points[0][0] + path.Points[1][0]) / 2, (path.Points[0][1] + path.Points[1][1]) / 2}) {
		t.Fatalf("expected straight track beside title: %v", path.Points)
	}
	x, y, ok := FitReadingLabel([]readingPoint{project(100, 153), project(630, 153)}, 70, 22, []geometry.ScreenRegion{title}, nil, nil, true)
	if !ok || title.Contains([2]float64{x, y}) {
		t.Fatalf("label obscures title at %v,%v", x, y)
	}
}
