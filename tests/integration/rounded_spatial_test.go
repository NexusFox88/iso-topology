package integration_test

import (
	"os"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func TestModelRoundedSpatialUsesPhysicalCorner(t *testing.T) {
	for _, shift := range [][3]float64{{0, 0, 0}, {1000, -2000, 90}} {
		parts := []iso25d.CompositePart{{ID: "slab", Shape: "rectangle", OffWX: shift[0], OffWY: shift[1], OffWZ: shift[2], Opts: iso25d.ConvertOpts{Width: 100, Depth: 100, Height: 40, CornerRadius: 30}}}
		spatial := routing.PrepareConnectorSpatial(parts)
		if spatial.Reason != "" || len(spatial.Boxes) != 1 || !spatial.Boxes[0].HasExactVolume() {
			t.Fatalf("rounded scene fell back: %+v", spatial.Reason)
		}
		for _, tc := range []struct {
			x, y float64
			hits int
		}{{1, 1, 0}, {50, 50, 1}, {99, 99, 0}, {99, 50, 1}} {
			route := [][3]float64{{shift[0] + tc.x, shift[1] + tc.y, shift[2] - 10}, {shift[0] + tc.x, shift[1] + tc.y, shift[2] + 50}}
			actual := routing.SubmittedConnectorCollisions(collisionDrawing(route), spatial.Boxes)
			observed, err := routing.SpatialPenetrationsChecked(route, spatial.Boxes)
			if actual.Status != "complete" || len(actual.Intervals) != tc.hits || err != nil || len(observed) != tc.hits {
				t.Fatalf("corner %v,%v used box envelope: %+v %v %v", tc.x, tc.y, actual, observed, err)
			}
		}
	}
}

func TestModelRoundedSpatialMixedScene(t *testing.T) {
	doc := portableModelDocument(t)
	doc.Canvas = &iso.Canvas{DepthSort: true, Background: "#ffffff"}
	if err := iso.ResolveModelAssets(doc); err != nil {
		t.Fatal(err)
	}
	root := doc.Scene()
	radius := 30.
	root.Parts = append(root.Parts, &iso.CompositePart{ID: "slab", Shape: "rectangle", Geom: &iso.Geom{W: 200, D: 160, H: 20}, Offset: &iso.WorldPoint{WX: 100, WY: 400}, Style: &iso.Style{Effects: &iso.Effects{CornerRadius: &radius}}})
	rc := &render.RouteCollector{}
	svg := render.RenderCompositeWithVisibility(root, doc.Theme, doc.Canvas, nil, rc, true)
	if len(rc.Errors) > 0 || len(rc.Routes) != len(root.Connectors) || !strings.Contains(svg, `data-part-id="slab"`) {
		t.Fatalf("incomplete mixed scene: %v", rc.Errors)
	}
	for _, r := range rc.Routes {
		if r.Drawing == nil || r.Drawing.Spatial == nil || r.Drawing.Spatial.Mode != "depth" {
			t.Fatalf("mixed scene fallback: %+v", r.Drawing)
		}
	}
	if err := os.MkdirAll("tmp/model-rounded-spatial", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("tmp/model-rounded-spatial/mixed.svg", []byte(svg), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestModelPrismSpatialCornerAndMixedScene(t *testing.T) {
	parts := []iso25d.CompositePart{{ID: "gateway", Shape: "hexprism", Opts: iso25d.ConvertOpts{Width: 100, Depth: 100, Height: 40}}}
	s := routing.PrepareConnectorSpatial(parts)
	if s.Reason != "" || len(s.Boxes) != 1 || !s.Boxes[0].HasExactVolume() {
		t.Fatal("prism unsupported", s.Reason)
	}
	for _, tc := range []struct {
		x, y float64
		hits int
	}{{1, 1, 0}, {50, 50, 1}, {99, 50, 0}, {80, 50, 1}} {
		route := [][3]float64{{tc.x, tc.y, -10}, {tc.x, tc.y, 50}}
		result := routing.SubmittedConnectorCollisions(collisionDrawing(route), s.Boxes)
		if result.Status != "complete" || len(result.Intervals) != tc.hits {
			t.Fatalf("prism corner %g,%g: %+v", tc.x, tc.y, result)
		}
	}
	doc := portableModelDocument(t)
	doc.Canvas = &iso.Canvas{DepthSort: true, Background: "#ffffff"}
	if err := iso.ResolveModelAssets(doc); err != nil {
		t.Fatal(err)
	}
	r := 30.
	doc.Scene().Parts = append(doc.Scene().Parts,
		&iso.CompositePart{ID: "slab", Shape: "rectangle", Geom: &iso.Geom{W: 200, D: 160, H: 20}, Offset: &iso.WorldPoint{WX: 100, WY: 400}, Style: &iso.Style{Effects: &iso.Effects{CornerRadius: &r}}},
		&iso.CompositePart{ID: "prism_gateway", Shape: "hexprism", Geom: &iso.Geom{W: 100, D: 100, H: 40}, Offset: &iso.WorldPoint{WX: 400, WY: 400}})
	rc := &render.RouteCollector{}
	svg := render.RenderCompositeWithVisibility(doc.Scene(), doc.Theme, doc.Canvas, nil, rc, true)
	if len(rc.Errors) != 0 || len(rc.Routes) != len(doc.Scene().Connectors) {
		t.Fatal("mixed scene incomplete", rc.Errors)
	}
	for _, r := range rc.Routes {
		if r.Drawing == nil || r.Drawing.Spatial == nil || r.Drawing.Spatial.Mode != "depth" {
			t.Fatal("mixed scene fallback", r.Drawing)
		}
	}
	if err := os.MkdirAll("tmp/model-rounded-spatial", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("tmp/model-rounded-spatial/mixed-prism.svg", []byte(svg), 0644); err != nil {
		t.Fatal(err)
	}
}

// A view ray through a cut-away corner must stay clear even though it enters
// the broad-phase box. The route through the central solid must be clipped.
func TestModelRoundedSpatialVisibilityUsesCutAwayCorner(t *testing.T) {
	scene := routing.PrepareConnectorSpatial([]iso25d.CompositePart{{ID: "rounded", Shape: "rectangle", Opts: iso25d.ConvertOpts{Width: 100, Depth: 100, Height: 40, CornerRadius: 30, Stroke: "none"}}})
	if scene.Reason != "" {
		t.Fatal(scene.Reason)
	}
	// XY=(1,99) remains outside the cylinder-like corner along the camera ray.
	for _, tc := range []struct {
		name   string
		a, b   [3]float64
		hidden bool
	}{
		{"empty corner", [3]float64{0, 98, -1}, [3]float64{2, 100, -1}, false},
		{"behind solid", [3]float64{49, 49, 10}, [3]float64{51, 51, 10}, true},
		{"above solid", [3]float64{49, 49, 80}, [3]float64{51, 51, 80}, false},
	} {
		line := spatialTestLine(tc.a, tc.b)
		spans := routing.SpatialDepthSpans([]routing.SpatialLine{line}, scene.Surfaces)
		hidden := false
		for _, s := range spans {
			if len(s.Occluders) > 0 && s.T0 < .5 && s.T1 > .5 {
				hidden = true
			}
		}
		if hidden != tc.hidden {
			t.Fatalf("%s depth mismatch %+v", tc.name, spans)
		}
	}
}
