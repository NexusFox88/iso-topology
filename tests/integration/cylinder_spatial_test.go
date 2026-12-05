package integration_test

import (
	"math"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// Analytic viewing-ray/circle intersection; independent of production volume
// intervals, projected facets, depth planes and polygon clipping.
func cylinderRayFront(p [2]float64, shift [3]float64, w, d, h float64) (float64, bool) {
	x, y := p[1]+p[0]/math.Sqrt(3)-shift[0]-w/2, p[1]-p[0]/math.Sqrt(3)-shift[1]-d/2
	radius := w / math.Sqrt(6)
	disc := 2*radius*radius - (x-y)*(x-y)
	if disc < 0 {
		return 0, false
	}
	lo, hi := (-(x+y)-math.Sqrt(disc))/2, (-(x+y)+math.Sqrt(disc))/2
	lo, hi = math.Max(lo, shift[2]), math.Min(hi, shift[2]+h)
	return 2*p[1] + 3*hi, lo <= hi
}

func TestSpatialCylinderDepthAgainstAnalyticRay(t *testing.T) {
	visible, hidden := 0, 0
	for _, shift := range [][3]float64{{}, {10000, -20000, 3000}} {
		const w, d, h = 120., 40., 64.
		scene := routing.PrepareConnectorSpatial([]iso25d.CompositePart{{ID: "store", Shape: "cylinder", OffWX: shift[0], OffWY: shift[1], OffWZ: shift[2], Opts: iso25d.ConvertOpts{Width: w, Depth: d, Height: h, Stroke: "none"}}})
		if scene.Reason != "" || scene.SurfaceError <= 0 || scene.SurfaceError > .005 {
			t.Fatalf("unsupported cylinder: %+v", scene)
		}
		for _, height := range []float64{-10, 20, 60, 100} {
			a, b := [3]float64{-80, -25, height}, [3]float64{210, 65, height + 20}
			for k := range shift {
				a[k] += shift[k]
				b[k] += shift[k]
			}
			line := spatialTestLine(a, b)
			region, ok := routing.SpatialVisibleRegion([]routing.SpatialLine{line}, scene.Surfaces, 2)
			if !ok {
				t.Fatal("cylinder exhausted visibility budget")
			}
			dx, dy := line.B[0]-line.A[0], line.B[1]-line.A[1]
			length := math.Hypot(dx, dy)
			for j := 0; j < 151; j++ {
				u := (float64(j) + .317) / 151
				depth := line.Da + u*(line.Db-line.Da)
				for _, across := range []float64{-1.7, 0, 1.7} {
					p := [2]float64{line.A[0] + u*dx - across*dy/length, line.A[1] + u*dy + across*dx/length}
					front, hit := cylinderRayFront(p, shift, w, d, h)
					// Skip only samples inside the declared curve-error boundary band.
					stable := true
					want := !hit || front <= depth+.0001
					for _, delta := range [][2]float64{{-.03, 0}, {.03, 0}, {0, -.03}, {0, .03}} {
						f, v := cylinderRayFront([2]float64{p[0] + delta[0], p[1] + delta[1]}, shift, w, d, h)
						if (!v || f <= depth+.0001) != want {
							stable = false
						}
					}
					if !stable {
						continue
					}
					if got := spatialOracleContains(p, region); got != want {
						t.Fatalf("shift=%v z=%g point=%v visible=%v want %v", shift, height, p, got, want)
					}
					if want {
						visible++
					} else {
						hidden++
					}
				}
			}
		}
	}
	if visible < 100 || hidden < 100 {
		t.Fatalf("insufficient ray coverage %d/%d", visible, hidden)
	}
}

func TestSpatialCylinderCollisionAndAnnotations(t *testing.T) {
	for _, shape := range []string{"cylinder", "queue", "stored_data"} {
		parts := []iso25d.CompositePart{
			{ID: "store", Shape: shape, Opts: iso25d.ConvertOpts{Width: 120, Depth: 40, Height: 64}},
			{ID: "store", Shape: "iso_text", Opts: iso25d.ConvertOpts{Label: "Store caption"}},
			{ID: "title", Shape: "title", Opts: iso25d.ConvertOpts{Label: "Architecture"}},
		}
		scene := routing.PrepareConnectorSpatial(parts)
		if scene.Reason != "" || len(scene.Boxes) != 3 || !scene.Boxes[1].NonSolid || !scene.Boxes[2].NonSolid {
			t.Fatalf("annotation is a solid: %+v", scene)
		}
		for _, tc := range []struct {
			x, y float64
			hits int
		}{{60, 20, 1}, {60, -20, 1}, {13, -27, 0}, {107, 67, 0}} {
			line := [][3]float64{{tc.x, tc.y, -10}, {tc.x, tc.y, 80}}
			report := routing.SubmittedConnectorCollisions(collisionDrawing(line), scene.Boxes)
			penetrations, err := routing.SpatialPenetrationsChecked(line, scene.Boxes)
			if report.Status != "complete" || len(report.Intervals) != tc.hits || err != nil || len(penetrations) != tc.hits {
				t.Fatalf("%s %g,%g got %+v / %+v %v", shape, tc.x, tc.y, report, penetrations, err)
			}
		}
	}
}

func TestModelCylinderAndCaptionSpatialComposition(t *testing.T) {
	doc := portableModelDocument(t)
	doc.Canvas = &iso.Canvas{DepthSort: true, Background: "#ffffff"}
	if err := iso.ResolveModelAssets(doc); err != nil {
		t.Fatal(err)
	}
	doc.Scene().Parts = append(doc.Scene().Parts,
		&iso.CompositePart{ID: "store", Shape: "cylinder", Geom: &iso.Geom{W: 120, D: 80, H: 64}, Offset: &iso.WorldPoint{WX: 400, WY: 400}},
		&iso.CompositePart{ID: "caption", Shape: "iso_text", Label: "Store caption", Offset: &iso.WorldPoint{WX: 400, WY: 400, WZ: 90}},
	)
	rc := &render.RouteCollector{}
	svg := render.RenderCompositeWithVisibility(doc.Scene(), doc.Theme, doc.Canvas, nil, rc, true)
	if len(rc.Errors) > 0 || len(rc.Routes) != len(doc.Scene().Connectors) {
		t.Fatal(rc.Errors)
	}
	for _, r := range rc.Routes {
		if r.Drawing == nil || r.Drawing.Spatial == nil || r.Drawing.Spatial.Mode != "depth" {
			t.Fatalf("mixed composition failed %+v", r.Drawing)
		}
	}
	caption := strings.Index(svg, `data-part-id="caption"`)
	if caption < 0 || caption < strings.LastIndex(svg, `data-connector="`) {
		t.Fatal("caption must stay above connectors")
	}
}
