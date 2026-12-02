package integration_test

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	rand "math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/engine"
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	routingpkg "github.com/MarkovWangRR/iso-topology/internal/routing"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

func planRouteContentTestDoc(kind string) *model.Document {
	doc := planPlacementTestDoc()
	if kind == "vertical" {
		doc.Scene().Parts[1].Offset = &model.WorldPoint{WX: 40, WY: -60}
		doc.Scene().Parts[2].Offset = &model.WorldPoint{WX: 40, WY: 200}
	} else {
		doc.Scene().Parts[0].Parts[0].Offset.WY = 30
	}
	return doc
}

func TestPlanContentRoutingClearsResidualTitles(t *testing.T) {
	for _, kind := range []string{"vertical", "tight"} {
		for _, weight := range []string{"400", "600", "700"} {
			for _, routing := range []string{"", "orthogonal", "orthogonal2"} {
				t.Run(kind+weight+routing, func(t *testing.T) {
					doc := planRouteContentTestDoc(kind)
					doc.Scene().Parts[0].Style.Text.Weight = weight
					doc.Scene().Connectors[0].Routing = routing
					source, _ := json.Marshal(doc)
					r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
					ox, oy, _, _ := routingpkg.PlanFrame(r, old, doc.Canvas)
					before := routingpkg.ResolvePlanContent(r, old, ox, oy, true)
					if before.Texts[0].Record.Placement.Status != "blocked" {
						t.Fatal("fixture does not exercise an unresolved title")
					}
					_, _, edges := render.BuildPlanModel(doc.Scene(), doc.Theme, doc.Canvas)
					if slices.Equal(old[0].Pts, edges[0].Pts) {
						t.Fatal("automatic route did not clear the residual")
					}
					scene, report := engine.RenderSceneWithReport(doc)
					p := scene.PlanLabels[0]
					if p.Placement.Status != "clear-within-scope" || len(p.Placement.Conflicts) != 0 {
						t.Fatalf("routed title remains blocked: %+v", p)
					}
					initial := before.Texts[0].Record
					if p.Text != initial.Text || p.FontHash != initial.FontHash || p.FontSize != initial.FontSize || p.Budget != initial.Budget || p.Status != initial.Status {
						t.Fatal("route repair changed title content, metrics or budget")
					}
					path := render.PlanPathStr(edges[0].Pts, func(x float64) float64 { return x + ox }, func(y float64) float64 { return y + oy })
					if !strings.Contains(scene.SVG, `d="`+path+`"`) || render.RenderScene(doc).SVG != scene.SVG || !reflect.DeepEqual(scene.PlanLabels, report.PlanLabels) {
						t.Fatal("renderer and reported resolved route/content disagree")
					}
					if q := diagnostics.EvaluatePlan(doc.Scene(), doc.Theme, doc.Canvas); q.EdgesThroughNodes != 0 || q.Crossings != 0 || q.TotalEdgeLen != geometry.PlanLen(edges[0].Pts) {
						t.Fatal("evaluator did not consume submitted detour")
					}
					got, _ := json.Marshal(doc)
					if string(got) != string(source) {
						t.Fatal("renderer changed author input")
					}
				})
			}
		}
	}
}

func TestPlanContentRoutingPreservesAuthorConstraints(t *testing.T) {
	for _, mode := range []string{"straight", "bend", "waypoints", "waypoints3d", "elbow", "legacy-anchor", "unknown-title", "unknown-pill", "clean"} {
		t.Run(mode, func(t *testing.T) {
			doc := planRouteContentTestDoc("tight")
			c := doc.Scene().Connectors[0]
			switch mode {
			case "straight":
				c.Routing = "straight"
			case "bend":
				c.Bend = &model.WorldPoint{WY: 4}
			case "waypoints":
				c.Waypoints = []model.WorldPoint{{WX: 10, WY: 20}}
			case "waypoints3d":
				c.Waypoints3D = []model.WorldPoint{{WX: 10, WY: 20}}
			case "elbow":
				c.Elbow = "xFirst"
			case "legacy-anchor":
				c.From = "from.right"
			case "unknown-title":
				doc.Scene().Parts[1].Label = "Unknown"
			case "unknown-pill":
				c.Label = "request"
			case "clean":
				doc = planPlacementTestDoc()
			}
			r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
			if got := routingpkg.RefinePlanRoutes(r, old, doc.Canvas); !reflect.DeepEqual(got, old) {
				t.Fatal("automatic search changed protected or already-clear route")
			}
		})
	}
	doc := planRouteContentTestDoc("tight")
	r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
	if got := routingpkg.RefinePlanRoutesWithBudget(r, old, doc.Canvas, 0); !reflect.DeepEqual(got, old) {
		t.Fatal("exhausted budget changed route")
	}
}

func TestPlanContentRoutingKeepsFixedPorts(t *testing.T) {
	for _, kind := range []string{"tight", "vertical"} {
		doc := planRouteContentTestDoc(kind)
		c := doc.Scene().Connectors[0]
		c.From, c.To = "from.port-right", "to.port-left"
		if kind == "vertical" {
			c.From, c.To = "from.port-front", "to.port-back"
		}
		r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
		got := routingpkg.RefinePlanRoutes(r, old, doc.Canvas)
		if !got[0].Refined {
			t.Fatalf("%s fixed-port residual was not exercised", kind)
		}
		a, b := old[0].Pts, got[0].Pts
		if a[0] != b[0] || a[len(a)-1] != b[len(b)-1] || !routingpkg.PlanAttachmentsValid(b, r[2], r[3]) {
			t.Fatal("fixed endpoint or outward attachment changed")
		}
	}
}

func TestPlanContentRoutingRetainsFrameAndExportMargin(t *testing.T) {
	doc := planRouteContentTestDoc("tight")
	doc.Canvas.Padding = 1
	c := doc.Scene().Connectors[0]
	c.From, c.To = "from.port-right", "to.port-left"
	for _, p := range doc.Scene().Parts {
		if p.Offset == nil {
			p.Offset = &model.WorldPoint{}
		}
		p.Offset.WX += .127
		p.Offset.WY -= .234
	}
	r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
	ox, oy, w, h := routingpkg.PlanFrame(r, old, doc.Canvas)
	got := routingpkg.RefinePlanRoutes(r, old, doc.Canvas)
	if !got[0].Refined {
		t.Fatal("fixture did not exercise a detour")
	}
	x, y, w2, h2 := routingpkg.PlanFrame(r, got, doc.Canvas)
	if x != ox || y != oy || w != w2 || h != h2 {
		t.Fatal("fixed-port detour changed the origin used by its clearance proof")
	}
	scene := render.RenderScene(doc)
	var root struct {
		ViewBox string `xml:"viewBox,attr"`
	}
	if err := xml.Unmarshal([]byte(scene.SVG), &root); err != nil {
		t.Fatal(err)
	}
	vx, vy, vw, vh, err := svgdoc.ParseViewBox(root.ViewBox)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range routingpkg.PlanRouteScreenPoints(got[0], ox, oy) {
		margin := 16 + routingpkg.PlanRouteWidth(c)/2
		if p[0]-margin < vx-.01 || p[1]-margin < vy-.01 || p[0]+margin > vx+vw+.01 || p[1]+margin > vy+vh+.01 {
			t.Fatal("export clips accepted route casing or its margin")
		}
	}
}

func TestPlanContentRoutingArrowFitsTerminalLeg(t *testing.T) {
	for _, kind := range []string{"tight", "vertical"} {
		for _, width := range []float64{2.4, 5} {
			doc := planRouteContentTestDoc(kind)
			c := doc.Scene().Connectors[0]
			c.Arrow = "triangle"
			c.Stroke = &model.Stroke{Width: &width}
			r, _, old := render.BuildPlanModelBase(doc.Scene(), doc.Theme, doc.Canvas, true)
			got := routingpkg.RefinePlanRoutes(r, old, doc.Canvas)
			if !got[0].Refined {
				t.Fatalf("%s width %g did not exercise a detour", kind, width)
			}
			ox, oy, _, _ := routingpkg.PlanFrame(r, got, doc.Canvas)
			p := routingpkg.PlanRouteScreenPoints(got[0], ox, oy)
			a, b := p[len(p)-2], p[len(p)-1]
			// Independent marker geometry: the marker's rear vertex must
			// remain beyond the last elbow plus casing and a reading gap.
			length := math.Hypot(a[0]-b[0], a[1]-b[1])
			rear := 8.5 * .9 * width
			if length < rear+(width+3)/2+6 {
				t.Fatalf("arrow extends past its last elbow: length %g, rear %g", length, rear)
			}
		}
	}
}

func TestPlanContentRoutingRejectsSurfaceGrazes(t *testing.T) {
	from := geometry.PlanRect{Id: "from", X: 0, Y: 0, W: 20, D: 20, H: 20}
	to := geometry.PlanRect{Id: "to", X: 120, Y: 0, W: 20, D: 20, H: 20}
	edge := scenepkg.PlanEdge{Ci: 0, C: &model.Connector{Arrow: "none", Routing: "orthogonal"}, From: from, To: to, Pts: [][2]float64{{20, 10}, {120, 10}}}
	for _, kind := range []string{"body-casing", "other-floor", "route-casing", "route-touch", "arrow", "endpoint-reentry"} {
		t.Run(kind, func(t *testing.T) {
			e := edge
			r := []geometry.PlanRect{from, to}
			others := []scenepkg.PlanEdge{e}
			switch kind {
			case "body-casing", "other-floor":
				body := geometry.PlanRect{Id: "near", X: 40, Y: 13, W: 20, D: 20, H: 20}
				if kind == "other-floor" {
					body.Z = 1000
				}
				if geometry.RouteHitsRect(e.Pts, body) {
					t.Fatal("fixture is a centerline tunnel instead of a casing graze")
				}
				r = append(r, body)
			case "route-casing":
				others = append(others, scenepkg.PlanEdge{Ci: 1, C: &model.Connector{Arrow: "none"}, Pts: [][2]float64{{40, 15}, {80, 15}}})
			case "route-touch":
				others = append(others, scenepkg.PlanEdge{Ci: 1, C: &model.Connector{Arrow: "none"}, Pts: [][2]float64{{60, -20}, {60, 10}}})
			case "arrow":
				others = append(others, scenepkg.PlanEdge{Ci: 1, C: &model.Connector{}, Pts: [][2]float64{{60, 60}, {60, 30}}})
			case "endpoint-reentry":
				e.Pts = [][2]float64{{20, 10}, {30, 10}, {30, -2}, {-10, -2}, {-10, 30}, {110, 30}, {110, 10}, {120, 10}}
			}
			if routingpkg.PlanRouteSurfaceClear(e, r, others, 28, 28) {
				t.Fatal("accepted a visible overlap or insufficient clearance")
			}
		})
	}
}

func TestPlanContentRoutingDoesNotTransferDefects(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261012, 18821))
	moves := 0
	for trial := 0; trial < 72; trial++ {
		doc := planRouteContentTestDoc([]string{"tight", "vertical"}[trial%2])
		scene := doc.Scene()
		w := 1 + rng.Float64()*10
		scene.Connectors[0].Stroke = &model.Stroke{Width: &w}
		if trial%3 == 0 {
			scene.Connectors[0].Label, scene.Connectors[0].LabelFontFamily = "request", "Source Sans Pro"
		}
		for i := 0; i < 3; i++ {
			scene.Parts = append(scene.Parts, &model.CompositePart{ID: fmt.Sprint("obstacle-", i), Shape: "rectangle", Geom: &model.Geom{W: 8 + rng.Float64()*20, D: 10 + rng.Float64()*20, H: 20}, Offset: &model.WorldPoint{WX: rng.Float64()*430 - 80, WY: rng.Float64()*280 - 60}})
		}
		if trial%4 == 0 {
			scene.Connectors = append(scene.Connectors, &model.Connector{From: "obstacle-0", To: "obstacle-1", Routing: "straight", Arrow: "none", Label: "peer", LabelFontFamily: "Source Sans Pro"})
		}
		r, _, old := render.BuildPlanModelBase(scene, doc.Theme, doc.Canvas, true)
		ox, oy, _, _ := routingpkg.PlanFrame(r, old, doc.Canvas)
		before := routingpkg.ResolvePlanContent(r, old, ox, oy, true)
		got := routingpkg.RefinePlanRoutes(r, old, doc.Canvas)
		after := routingpkg.ResolvePlanContent(r, got, ox, oy, true)
		bd, bc := routingpkg.PlanRouteContentDefects(before)
		ad, ac := routingpkg.PlanRouteContentDefects(after)
		var leaves []geometry.PlanRect
		for _, x := range r {
			if !x.Container {
				leaves = append(leaves, x)
			}
		}
		quality.EvalGeomWithDefects(leaves, old, bd)
		quality.EvalGeomWithDefects(leaves, got, ad)
		if !ad.NoWorseThan(bd) || ac > bc {
			t.Fatalf("trial %d introduced or deepened another object's defect", trial)
		}
		if got[0].Refined {
			moves++
			if ac >= bc && routingpkg.PlanRouteTitleContacts(after, 0) >= routingpkg.PlanRouteTitleContacts(before, 0) {
				t.Fatal("changed route without eliminating a title/route conflict")
			}
			// Independent rectangle check of the submitted orthogonal stroke,
			// including its full casing and six-unit reading gap.
			radius := routingpkg.PlanRouteWidth(got[0].C) / 2
			p := routingpkg.PlanRouteScreenPoints(got[0], ox, oy)
			for _, body := range r {
				if body.Container || body.Id == got[0].From.Id || body.Id == got[0].To.Id {
					continue
				}
				bx, by := geometry.SvgCoord(body.X+ox), geometry.SvgCoord(body.Y+oy)
				pad := radius + 6 + style.PlanLineW(body)/2
				for i := 1; i < len(p); i++ {
					a, b := p[i-1], p[i]
					if math.Max(a[0], b[0])+pad > bx && math.Min(a[0], b[0])-pad < bx+geometry.SvgCoord(body.W) && math.Max(a[1], b[1])+pad > by && math.Min(a[1], b[1])-pad < by+geometry.SvgCoord(body.D) {
						t.Fatalf("trial %d submitted a route inside another footprint's clearance", trial)
					}
				}
			}
		}
		if !reflect.DeepEqual(got, routingpkg.RefinePlanRoutes(r, old, doc.Canvas)) {
			t.Fatal("route selection is nondeterministic")
		}
	}
	if moves < 12 {
		t.Fatalf("only %d trials exercised accepted routes", moves)
	}
	t.Logf("accepted %d of 72 scenes", moves)
}
