package integration_test

import (
	"encoding/json"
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
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
)

func planLaneTestDoc(arrow bool) *model.Document {
	d := planRouteContentTestDoc("tight")
	n := d.Scene()
	for _, p := range n.Parts[1:] {
		p.Geom.D = 30
	}
	y := 100.0
	if arrow {
		y = -120
		n.Connectors[0].Arrow = "triangle"
	}
	n.Parts = append(n.Parts, &model.CompositePart{ID: "peer", Shape: "rectangle", Geom: &model.Geom{W: 30, D: 30, H: 20}, Offset: &model.WorldPoint{WX: 300, WY: y}})
	n.Connectors = append(n.Connectors, &model.Connector{From: "from", To: "peer", Routing: "orthogonal", Arrow: n.Connectors[0].Arrow})
	return d
}

func TestPlanRouteLanesClearSharedSource(t *testing.T) {
	for _, arrow := range []bool{false, true} {
		for _, weight := range []string{"400", "600", "700"} {
			t.Run(fmt.Sprint(arrow, weight), func(t *testing.T) {
				d := planLaneTestDoc(arrow)
				d.Scene().Parts[0].Style.Text.Weight = weight
				input, _ := json.Marshal(d)
				r, _, old := render.BuildPlanModelBase(d.Scene(), d.Theme, d.Canvas, true)
				ox, oy, _, _ := routing.PlanFrame(r, old, d.Canvas)
				before := routing.ResolvePlanContent(r, old, ox, oy, true)
				if routing.PlanRouteTitleContacts(before, 0) == 0 || routing.PlanRouteTitleContacts(before, 1) == 0 {
					t.Fatal("fixture must obstruct the title with both edges")
				}
				_, _, got := render.BuildPlanModel(d.Scene(), d.Theme, d.Canvas)
				after := routing.ResolvePlanContent(r, got, ox, oy, true)
				if after.Texts[0].Record.Placement.Status != "clear-within-scope" {
					t.Fatal("shared-source title remains blocked")
				}
				for i, e := range got {
					if slices.Equal(e.Pts, old[i].Pts) || !routing.PlanAttachmentsValid(e.Pts, e.From, e.To) || !routing.PlanRouteSurfaceClear(e, r, got, ox, oy) || !routing.PlanRouteLaneBordersClear(e, r, ox, oy) {
						t.Fatal("fan-out did not submit two independently clear attachments")
					}
				}
				bd, _ := routing.PlanRouteContentDefects(before)
				ad, _ := routing.PlanRouteContentDefects(after)
				if !ad.NoWorseThan(bd) {
					t.Fatal("fan-out transferred a text defect")
				}
				scene, report := engine.RenderSceneWithReport(d)
				if !reflect.DeepEqual(scene.PlanLabels, report.PlanLabels) || render.RenderSceneWithInteraction(d).SVG != scene.SVG {
					t.Fatal("preview/report disagree with the final layout")
				}
				for _, e := range got {
					path := render.PlanPathStr(e.Pts, func(x float64) float64 { return x + ox }, func(y float64) float64 { return y + oy })
					if !strings.Contains(scene.SVG, `d="`+path+`"`) {
						t.Fatal("route certificate does not describe the emitted path")
					}
				}
				if score := diagnostics.EvaluatePlan(d.Scene(), d.Theme, d.Canvas); score.EdgesThroughNodes != 0 || score.Crossings != 0 {
					t.Fatal("route repair introduced a topology defect")
				}
				output, _ := json.Marshal(d)
				if string(input) != string(output) {
					t.Fatal("fan-out changed author input")
				}
			})
		}
	}
}

func TestPlanRouteLanesRespectConstraints(t *testing.T) {
	for _, kind := range []string{"fixed", "straight", "elbow", "waypoint", "legacy-anchor", "unknown-title", "unknown-pill", "exhausted"} {
		t.Run(kind, func(t *testing.T) {
			d := planLaneTestDoc(false)
			budget := 32
			for _, c := range d.Scene().Connectors {
				switch kind {
				case "fixed":
					c.From += ".port-right"
					c.To += ".port-left"
				case "straight":
					c.Routing = "straight"
				case "elbow":
					c.Elbow = "xFirst"
				case "waypoint":
					c.Waypoints = []model.WorldPoint{{WX: 10, WY: 20}}
				case "legacy-anchor":
					c.From += ".right"
				case "unknown-title":
					d.Scene().Parts[1].Label = "unmeasured"
				case "unknown-pill":
					c.Label = "request"
				case "exhausted":
					budget = 0
				}
			}
			r, _, old := render.BuildPlanModelBase(d.Scene(), d.Theme, d.Canvas, true)
			got := routing.RefinePlanRoutesWithBudget(r, old, d.Canvas, budget)
			if !reflect.DeepEqual(got, old) {
				t.Fatal("changed a protected or uncertifiable hub")
			}
		})
	}
}

func TestPlanRouteLanesKeepResidualVisible(t *testing.T) {
	d := planRouteContentTestDoc("vertical")
	n := d.Scene()
	for _, p := range n.Parts[1:] {
		p.Geom.W, p.Geom.D = 50, 50
	}
	n.Parts = append(n.Parts,
		&model.CompositePart{ID: "peer-source", Shape: "rectangle", Geom: &model.Geom{W: 30, D: 30, H: 20}, Offset: &model.WorldPoint{WX: 200, WY: -60}},
		&model.CompositePart{ID: "peer", Shape: "rectangle", Geom: &model.Geom{W: 30, D: 30, H: 20}, Offset: &model.WorldPoint{WX: 200, WY: 200}})
	n.Connectors[0].Arrow = "triangle"
	n.Connectors = append(n.Connectors, &model.Connector{From: "peer-source", To: "peer", Arrow: "triangle", Routing: "orthogonal"})
	r, _, old := render.BuildPlanModelBase(n, d.Theme, d.Canvas, true)
	ox, oy, _, _ := routing.PlanFrame(r, old, d.Canvas)
	before := routing.ResolvePlanContent(r, old, ox, oy, true)
	got := routing.RefinePlanRoutes(r, old, d.Canvas)
	after := routing.ResolvePlanContent(r, got, ox, oy, true)
	bd, bc := routing.PlanRouteContentDefects(before)
	ad, ac := routing.PlanRouteContentDefects(after)
	if bc != 1 || ac != 1 || !ad.NoWorseThan(bd) || routing.PlanRouteTitleContacts(before, 0) == 0 || routing.PlanRouteTitleContacts(after, 0) != 0 || routing.PlanRouteTitleContacts(after, 1) == 0 {
		t.Fatal("did not eliminate one counterpart while retaining the unresolved peer")
	}
	scene, report := engine.RenderSceneWithReport(d)
	if scene.PlanLabels[0].Placement.Status != "blocked" || !reflect.DeepEqual(scene.PlanLabels, report.PlanLabels) {
		t.Fatal("partial progress incorrectly certified the title as clear")
	}
}

func TestPlanRouteLaneBorderClearance(t *testing.T) {
	r := []geometry.PlanRect{{Id: "group", Container: true, X: 0, Y: 0, W: 270, D: 160}}
	for _, tc := range []struct {
		name string
		pts  [][2]float64
		want bool
	}{
		{"parallel-graze", [][2]float64{{-40, 10}, {-40, -2}, {310, -2}, {310, 10}}, false},
		{"parallel-gap", [][2]float64{{-40, 10}, {-40, -12}, {310, -12}, {310, 10}}, true},
		{"crossing", [][2]float64{{-40, 100}, {310, 100}}, true},
	} {
		e := scenepkg.PlanEdge{C: &model.Connector{Arrow: "none"}, Pts: tc.pts}
		if routing.PlanRouteLaneBordersClear(e, r, 28.127, 28.234) != tc.want {
			t.Fatalf("%s: enclosure clearance policy incorrect", tc.name)
		}
	}
}

func TestPlanRouteLanesDoNotTransferDefects(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261012, 29107))
	moves := 0
	for trial := 0; trial < 96; trial++ {
		d := planLaneTestDoc(trial%2 == 0)
		for _, p := range d.Scene().Parts[1:] {
			p.Offset.WX += rng.Float64()*6 - 3
			p.Offset.WY += rng.Float64()*6 - 3
			p.Geom.W += rng.Float64() * 20
			p.Geom.D += rng.Float64() * 20
		}
		for i, c := range d.Scene().Connectors {
			w := 1 + rng.Float64()*5
			c.Stroke = &model.Stroke{Width: &w}
			if trial%3 == 0 {
				c.Label, c.LabelFontFamily = fmt.Sprint("edge ", i), "Source Sans Pro"
			}
			if trial%5 == 0 {
				c.Stroke.Dash = "dashed"
			}
		}
		r, _, old := render.BuildPlanModelBase(d.Scene(), d.Theme, d.Canvas, true)
		ox, oy, _, _ := routing.PlanFrame(r, old, d.Canvas)
		before := routing.ResolvePlanContent(r, old, ox, oy, true)
		got := routing.RefinePlanRoutes(r, old, d.Canvas)
		after := routing.ResolvePlanContent(r, got, ox, oy, true)
		bd, bc := routing.PlanRouteContentDefects(before)
		ad, ac := routing.PlanRouteContentDefects(after)
		var leaves []geometry.PlanRect
		for _, r := range r {
			if !r.Container {
				leaves = append(leaves, r)
			}
		}
		quality.EvalGeomWithDefects(leaves, old, bd)
		quality.EvalGeomWithDefects(leaves, got, ad)
		if ac > bc || !ad.NoWorseThan(bd) {
			t.Fatalf("trial %d transferred or deepened a defect", trial)
		}
		for i, e := range got {
			if slices.Equal(e.Pts, old[i].Pts) {
				continue
			}
			moves++
			if !routing.PlanRouteSurfaceClear(e, r, got, ox, oy) {
				t.Fatalf("trial %d has unsafe route %d", trial, i)
			}
			// An independent L-infinity segment-distance check includes every
			// pair, including edges with the same source, full casing and gap.
			for j, peer := range got {
				if i == j {
					continue
				}
				for a := 1; a < len(e.Pts); a++ {
					for b := 1; b < len(peer.Pts); b++ {
						x, y, p, q := e.Pts[a-1], e.Pts[a], peer.Pts[b-1], peer.Pts[b]
						dx := math.Max(math.Min(x[0], y[0])-math.Max(p[0], q[0]), math.Min(p[0], q[0])-math.Max(x[0], y[0]))
						dy := math.Max(math.Min(x[1], y[1])-math.Max(p[1], q[1]), math.Min(p[1], q[1])-math.Max(x[1], y[1]))
						gap := (routing.PlanRouteWidth(e.C)+routing.PlanRouteWidth(peer.C))/2 + 6
						if math.Max(dx, dy) < gap-.02 {
							t.Fatalf("trial %d route %d/%d violates independent clearance", trial, i, j)
						}
					}
				}
			}
		}
	}
	if moves < 20 {
		t.Fatalf("insufficient accepted arrangements: %d", moves)
	}
}
