package integration_test

import (
	"encoding/json"
	"math"
	rand "math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

func isoCrowdingTestRoute(index int, points ...[2]float64) routing.ConnectorRoute {
	return routing.ConnectorRoute{Index: index, Drawing: &routing.ConnectorDrawing{Kind: "polyline", Points: points, StrokeWidth: 2,
		Spatial: &routing.ConnectorSpatialVisibility{Mode: "depth", ClipRegion: geometry.ScreenRegion{routing.PlanCrowdingRect(geometry.ScreenRect{X0: -1000, Y0: -1000, X1: 1000, Y1: 1000})}}}}
}

func TestIsoRouteCrowdingVisibleGeometry(t *testing.T) {
	a := isoCrowdingTestRoute(2, [2]float64{0, 0}, [2]float64{100, 0})
	for _, tc := range []struct {
		name   string
		points [][2]float64
		want   bool
	}{
		{"coincident", [][2]float64{{20, 0}, {80, 0}}, true},
		{"parallel-close", [][2]float64{{20, 7}, {80, 7}}, true},
		{"parallel-clear", [][2]float64{{20, 9}, {80, 9}}, false},
		{"transverse-crossing", [][2]float64{{50, -30}, {50, 30}}, false},
		{"diagonal-empty-corner", [][2]float64{{20, 20}, {80, 80}}, false},
		{"short-contact", [][2]float64{{98, 0}, {130, 0}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, isoCrowdingTestRoute(7, tc.points...)}, nil)
			if r.Status != "complete" || (len(r.Conflicts) > 0) != tc.want {
				t.Fatalf("unexpected observation: %+v", r)
			}
			for _, c := range r.Conflicts {
				if c.ConnectorIndex != 2 || c.PeerIndex != 7 || c.Kind != "parallel-stroke" || c.Area <= 0 {
					t.Fatalf("lost identity: %+v", c)
				}
			}
		})
	}
	b := isoCrowdingTestRoute(7, [2]float64{20, 0}, [2]float64{80, 0})
	b.Drawing.Spatial.ClipRegion = nil
	if r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil); r.Status != "complete" || len(r.Conflicts) != 0 {
		t.Fatal("hidden stroke became a visible clearance obstacle", r)
	}
	// A clip passing through the clearance halo but not through ink is hidden.
	b.Drawing.Spatial.ClipRegion = geometry.ScreenRegion{routing.PlanCrowdingRect(geometry.ScreenRect{X0: 0, Y0: 2, X1: 100, Y1: 4})}
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) != 0 {
		t.Fatal("expanded before clipping ink")
	}
	b.Drawing.Spatial.ClipRegion = geometry.ScreenRegion{routing.PlanCrowdingRect(geometry.ScreenRect{X0: 30, Y0: -10, X1: 70, Y1: 10})}
	r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil)
	// Analytic clipped rectangle [30,70] x [-1,1], expanded by three on
	// each side, is contained inside a's expanded stroke: 46 * 8 units².
	if len(r.Conflicts) != 1 || math.Abs(r.Conflicts[0].Area-368) > 1e-7 {
		t.Fatalf("wrong independently known clipped area: %+v", r)
	}
}

func TestIsoRouteCrowdingSubdivisionTranslationAndDocks(t *testing.T) {
	a := isoCrowdingTestRoute(0, [2]float64{0, 0}, [2]float64{100, 0})
	b := isoCrowdingTestRoute(1, [2]float64{20, 5}, [2]float64{80, 5})
	r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil)
	a.Drawing.Points = [][2]float64{{0, 0}, {30, 0}, {30, 0}, {70, 0}, {100, 0}}
	if q := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil); !reflect.DeepEqual(q, r) {
		t.Fatal("subdivision changed severity", q, r)
	}
	for _, d := range []*routing.ConnectorDrawing{a.Drawing, b.Drawing} {
		d.ProjectionOrigin = [2]float64{1e6, -1e6}
		for i := range d.Points {
			d.Points[i][0] += 1e6
			d.Points[i][1] -= 1e6
		}
	}
	if q := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil); len(q.Conflicts) != 1 || math.Abs(q.Conflicts[0].Area-r.Conflicts[0].Area) > 1e-5 {
		t.Fatal("root frame changed clearance", q)
	}
	attach := func(r *routing.ConnectorRoute, from, to string, z float64) {
		w := [3]float64{z, z, z}
		r.Drawing.Attachments = &routing.ConnectorAttachments{Source: routing.ConnectorEndpointAttachment{InstanceID: from, Point: r.Drawing.Points[0], World: routing.ConnectorAttachmentWorld{Status: "known", Point: &w}}, Target: routing.ConnectorEndpointAttachment{InstanceID: to}}
	}
	a = isoCrowdingTestRoute(0, [2]float64{0, 0}, [2]float64{100, 0})
	b = isoCrowdingTestRoute(1, [2]float64{0, 0}, [2]float64{12, 0}, [2]float64{12, 100})
	attach(&a, "a", "b", 0)
	attach(&b, "a", "c", 0)
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) != 0 {
		t.Fatal("normal local shared dock reported")
	}
	b.Drawing.Points[1][0] = 70
	b.Drawing.Points[2][0] = 70
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) == 0 {
		t.Fatal("shared node exempted a long overlap")
	}
	b.Drawing.Points[1][0] = 12
	b.Drawing.Points[2][0] = 12
	attach(&b, "a", "c", 10)
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) == 0 {
		t.Fatal("same projection at different depth received shared-world exemption")
	}
	attach(&b, "a", "b", 0)
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) == 0 {
		t.Fatal("parallel semantic edge exempted")
	}
}

func TestIsoRouteCrowdingArrowAndUnknown(t *testing.T) {
	a := isoCrowdingTestRoute(0, [2]float64{0, 0}, [2]float64{100, 0})
	b := isoCrowdingTestRoute(1, [2]float64{70, 12}, [2]float64{100, 12})
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) != 0 {
		t.Fatal("strokes already crowded")
	}
	a.Drawing.Arrow = [][2]float64{{100, 0}, {84, 8}, {84, -8}}
	a.Drawing.Spatial.Arrow = &routing.ConnectorArrowVisibility{ClipRegion: a.Drawing.Spatial.ClipRegion}
	r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil)
	if len(r.Conflicts) != 1 || r.Conflicts[0].Kind != "arrow-stroke" {
		t.Fatal("missed visible arrow", r)
	}
	a.Drawing.Spatial.Arrow.ClipRegion = nil
	if len(routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil).Conflicts) != 0 {
		t.Fatal("hidden arrow reported")
	}
	for _, change := range []func(*routing.ConnectorDrawing){
		func(d *routing.ConnectorDrawing) { d.Spatial.Mode = "legacy" }, func(d *routing.ConnectorDrawing) { d.Kind = "quadratic" },
		func(d *routing.ConnectorDrawing) { d.Points[0][0] = math.NaN() }, func(d *routing.ConnectorDrawing) { d.Spatial.ClipRegion[0][0][0] = math.Inf(1) },
		func(d *routing.ConnectorDrawing) { d.Points = make([][2]float64, 513) },
	} {
		c := isoCrowdingTestRoute(0, [2]float64{0, 0}, [2]float64{100, 0})
		change(c.Drawing)
		q := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{c, b}, nil)
		if q.Status != "unresolved" || q.Reason == "" || routing.IsoCrowdingDefects(q).NoWorseThan(quality.VisualDefects{}) {
			t.Fatal("unknown counted as clean", q)
		}
	}
	raw, _ := json.Marshal([]routing.ConnectorRoute{a, b})
	routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, nil)
	after, _ := json.Marshal([]routing.ConnectorRoute{a, b})
	if string(raw) != string(after) {
		t.Fatal("observer mutated submitted geometry")
	}
}

// Different levels retain the original route scaffolding, so this fixture
// still exercises the repair actuator after same-level defaults improve.
const isoCrowdingRepairFixture = `nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, geom: {w: 60, d: 60, h: 30}, offset: {wx: 560, wy: 560}}
      - {id: b, shape: rectangle, geom: {w: 60, d: 60, h: 30}, offset: {wx: 80, wz: 12}}
      - {id: c, shape: rectangle, geom: {w: 60, d: 60, h: 30}, offset: {wx: 160, wz: 24}}
      - {id: free, shape: rectangle, geom: {w: 60, d: 60, h: 30}, offset: {wx: 320, wy: 240, wz: 36}}
    connectors:
      - {from: a, to: b, routing: orthogonal, arrow: triangle}
      - {from: a, to: c, routing: orthogonal, arrow: triangle}
`

func TestIsoRouteCrowdingPublicPaintOrder(t *testing.T) {
	a := isoCrowdingTestRoute(0, [2]float64{0, 0}, [2]float64{100, 0})
	b := isoCrowdingTestRoute(1, [2]float64{20, 0}, [2]float64{80, 0})
	a.Drawing.Spatial = nil
	b.Drawing.Spatial = nil
	paint := []routing.ConnectorPaintPart{{Id: "body", Region: geometry.ScreenRegion{routing.PlanCrowdingRect(geometry.ScreenRect{X0: -20, Y0: -20, X1: 120, Y1: 20})}}}
	if r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, paint); r.Status != "complete" || len(r.Conflicts) != 0 {
		t.Fatal("later opaque fill did not hide full-width stroke", r)
	}
	a.Drawing.PaintBeforePart = 1
	b.Drawing.PaintBeforePart = 1
	if r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, paint); r.Status != "complete" || len(r.Conflicts) != 1 {
		t.Fatal("earlier body hid later stroke", r)
	}
	a.Drawing.PaintBeforePart = 0
	b.Drawing.PaintBeforePart = 0
	a.Drawing.Arrow = [][2]float64{{100, 0}, {84, 8}, {84, -8}}
	b.Drawing.Arrow = a.Drawing.Arrow
	if r := routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, paint); r.Status != "complete" || len(r.Conflicts) != 1 || r.Conflicts[0].Kind != "arrow-arrow" {
		t.Fatal("public overlay arrows incorrectly clipped by body", r)
	}
	paint[0].Uncertain = true
	if routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, paint).Status != "unresolved" {
		t.Fatal("uncertain paint counted as complete")
	}
	paint[0].Uncertain = false
	paint[0].Region = geometry.ScreenRegion{{{0, 0}, {100, 0}, {40, 40}, {100, 100}, {0, 100}}}
	if routing.ObserveIsoRouteCrowding([]routing.ConnectorRoute{a, b}, paint).Status != "unresolved" {
		t.Fatal("concavity silently replaced by convex hull")
	}
}

func TestIsoRouteCrowdingRepairAndConsumers(t *testing.T) {
	d := parseWSH(t, isoCrowdingRepairFixture)
	before, report := engine.RenderSceneWithReport(d)
	plain := render.RenderScene(d)
	if before.IsoRouteCrowding.Status != "complete" || len(before.IsoRouteCrowding.Conflicts) == 0 {
		t.Fatal("fixture must have visible crowding")
	}
	if plain.IsoRouteCrowding != nil || before.SVG != plain.SVG || !reflect.DeepEqual(before.IsoRouteCrowding, report.IsoRouteCrowding) {
		t.Fatal("diagnostics changed preview or report disagreed")
	}
	if r := diagnostics.Readability(d); r.Crossings != 0 || r.Tunnels != 0 {
		t.Fatal("fixture must expose old metric's blind spot", r)
	}
	raw, _ := json.Marshal(d)
	engine.RenderSceneWithReport(d)
	unchanged, _ := json.Marshal(d)
	if string(raw) != string(unchanged) {
		t.Fatal("observation mutated author document")
	}
	defects := diagnostics.SceneVisualDefects(d.Scene(), d.Theme, d.Canvas)
	if !editing.RepairIsoRouteCrowding(d, d.Scene()) {
		t.Fatal("automatic elbow failed to clear visible overlap")
	}
	after, report := engine.RenderSceneWithReport(d)
	if len(after.IsoRouteCrowding.Conflicts) != 0 || !diagnostics.IsoCrowdingRouteQuality(before, after) || !diagnostics.SceneVisualDefects(d.Scene(), d.Theme, d.Canvas).NoWorseThan(defects) {
		t.Fatal("repair did not preserve quality")
	}
	for _, v := range report.Defects {
		if v.Kind == "iso-route-clearance" {
			t.Fatal("stale repaired conflict")
		}
	}
	if editing.RepairIsoRouteCrowding(d, d.Scene()) {
		t.Fatal("repair was not a fixpoint")
	}
	expanded := after
	root, _ := svgdoc.FindRootSVG(expanded.SVG)
	expanded.SVG = strings.Replace(expanded.SVG, root.Tag(), svgdoc.ReplaceAttr(root.Tag(), "viewBox", "0 0 2000 2000"), 1)
	if diagnostics.IsoCrowdingRouteQuality(before, expanded) {
		t.Fatal("larger export frame counted as unchanged quality")
	}

	fresh := parseWSH(t, isoCrowdingRepairFixture)
	editing.RepairScene(fresh)
	if render.RenderScene(fresh).SVG != after.SVG {
		t.Fatal("public repair loop missed accepted route")
	}
}

func TestIsoRouteCrowdingPreservesAuthorAndUnknown(t *testing.T) {
	for _, mode := range []string{"elbow", "bend", "waypoints", "waypoints3d", "fixed", "straight", "unknown-pill", "unknown-screen"} {
		t.Run(mode, func(t *testing.T) {
			d := parseWSH(t, isoCrowdingRepairFixture)
			for _, c := range d.Scene().Connectors {
				switch mode {
				case "elbow":
					c.Elbow = "xFirst"
				case "bend":
					c.Bend = &model.WorldPoint{}
				case "waypoints":
					c.Waypoints = []model.WorldPoint{{WX: 300, WY: 200}}
				case "waypoints3d":
					c.Waypoints3D = []model.WorldPoint{{WX: 300, WY: 200, WZ: 20}}
				case "fixed":
					c.From += ".port-right"
				case "straight":
					c.Routing = "straight"
				case "unknown-pill":
					c.Label = "Unknown font"
				case "unknown-screen":
					d.Scene().Parts[0].Label = "Unbound"
					d.Scene().Parts[0].Style = &model.Style{Text: &model.Text{Orient: "screen"}}
				}
			}
			before, _ := json.Marshal(d)
			if editing.RepairIsoRouteCrowding(d, d.Scene()) {
				t.Fatal("changed constrained or unmeasured content")
			}
			after, _ := json.Marshal(d)
			if string(before) != string(after) {
				t.Fatal("rejected candidate changed source")
			}
		})
	}
}

func TestIsoRouteCrowdingRejectsMisleadingWin(t *testing.T) {
	d := parseWSH(t, isoCrowdingRepairFixture)
	for i, p := range d.Scene().Parts {
		p.Offset = &model.WorldPoint{WX: []float64{80, 480, 480, 480}[i], WY: []float64{400, 400, 480, 240}[i], WZ: float64(i * 12)}
	}
	before := render.RenderSceneObserved(d, true)
	original, _ := json.Marshal(d)
	d.Scene().Connectors[1].Elbow = "yFirst"
	after := render.RenderSceneObserved(d, true)
	if len(after.IsoRouteCrowding.Conflicts) >= len(before.IsoRouteCrowding.Conflicts) {
		t.Fatal("fixture must tempt a count-only optimizer")
	}
	if diagnostics.IsoCrowdingRouteQuality(before, after) {
		t.Fatal("accepted a much longer route with changed endpoint/arrow")
	}
	d.Scene().Connectors[1].Elbow = ""
	if editing.RepairIsoRouteCrowding(d, d.Scene()) {
		t.Fatal("accepted misleading improvement")
	}
	final, _ := json.Marshal(d)
	if string(original) != string(final) {
		t.Fatal("failed candidate leaked")
	}
}

func TestIsoRouteCrowdingPerturbationSafety(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261012, 59217))
	changed := 0
	for i := 0; i < 96; i++ {
		d := parseWSH(t, isoCrowdingRepairFixture)
		if i > 0 {
			for _, p := range d.Scene().Parts {
				p.Offset.WX += (rng.Float64() - .5) * 40
				p.Offset.WY += (rng.Float64() - .5) * 40
				p.Geom.W += rng.Float64() * 10
				p.Geom.D += rng.Float64() * 10
			}
		}
		for _, c := range d.Scene().Connectors {
			if i%3 == 1 {
				width := 2 + float64(i%5)
				c.Stroke = &model.Stroke{Width: &width, Dash: "dashed"}
			}
			if i%4 == 2 {
				c.Arrow = "none"
			}
		}
		original, _ := json.Marshal(d)
		before := render.RenderSceneObserved(d, true)
		defects := diagnostics.SceneVisualDefects(d.Scene(), d.Theme, d.Canvas)
		acted := editing.RepairIsoRouteCrowding(d, d.Scene())
		after := render.RenderSceneObserved(d, true)
		if !diagnostics.SceneVisualDefects(d.Scene(), d.Theme, d.Canvas).NoWorseThan(defects) {
			t.Fatalf("case %d worsened a defect", i)
		}
		if acted {
			changed++
			if !diagnostics.IsoCrowdingRouteQuality(before, after) || len(after.IsoRouteCrowding.Conflicts) >= len(before.IsoRouteCrowding.Conflicts) {
				t.Fatalf("case %d violated accepted quality", i)
			}
		} else {
			final, _ := json.Marshal(d)
			if string(original) != string(final) {
				t.Fatalf("case %d leaked trial", i)
			}
		}
		fresh := &model.Document{}
		if err := json.Unmarshal(original, fresh); err != nil {
			t.Fatal(err)
		}
		editing.RepairIsoRouteCrowding(fresh, fresh.Scene())
		if render.RenderScene(fresh).SVG != after.SVG || editing.RepairIsoRouteCrowding(d, d.Scene()) {
			t.Fatalf("case %d not deterministic/fixed", i)
		}
	}
	if changed == 0 {
		t.Fatal("no actual improvement exercised")
	}
}

func TestIsoRouteCrowdingCannotTradeOverlapForRemoteCrossing(t *testing.T) {
	d := parseWSH(t, isoCrowdingRepairFixture)
	for i, p := range d.Scene().Parts {
		p.Offset = &model.WorldPoint{WX: []float64{160, 320, 480, 560}[i], WY: []float64{560, 80, 80, 80}[i], WZ: float64(i * 12)}
	}
	before := render.RenderSceneObserved(d, true)
	raw, _ := json.Marshal(d)
	d.Scene().Connectors[1].Elbow = "yFirst"
	after := render.RenderSceneObserved(d, true)
	if len(after.IsoRouteCrowding.Conflicts) >= len(before.IsoRouteCrowding.Conflicts) || !diagnostics.IsoCrowdingRouteQuality(before, after) {
		t.Fatal("fixture must tempt the previous route-quality gate")
	}
	if routing.IsoCrowdingDefects(after.IsoRouteCrowding).NoWorseThan(routing.IsoCrowdingDefects(before.IsoRouteCrowding)) {
		t.Fatal("long overlap traded for a new remote X crossing")
	}
	d.Scene().Connectors[1].Elbow = ""
	if editing.RepairIsoRouteCrowding(d, d.Scene()) {
		t.Fatal("introduced a remote crossing between adjacent edges")
	}
	final, _ := json.Marshal(d)
	if string(raw) != string(final) {
		t.Fatal("rejected crossing trial leaked")
	}
}
