package integration_test

import (
	"encoding/json"
	"fmt"
	"math"
	rand "math/rand/v2"
	"reflect"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/engine"
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

func connectorJointEmptyBody() (routing.ConnectorTextBodies, bool) {
	return routing.ConnectorTextBodies{}, true
}

func TestConnectorTextJointReleasesSharedCorridor(t *testing.T) {
	var requests []routing.ConnectorTextRequest
	var obstacles []routing.ConnectorTextObstacle
	var strokes []routing.ConnectorTextStroke
	for i, y := range []float64{0, 20, 40, 200} {
		points := [][2]float64{{-100, y}, {100, y}}
		requests = append(requests, routing.ConnectorTextRequest{Index: i, Points: points, Block: typography.ScreenTextBlock{Width: 160, Height: 24}})
		obstacles = append(obstacles, routing.ConnectorTextStrokeObstacles(i, points, false, 2)...)
		strokes = append(strokes, routing.ConnectorTextStrokes(i, points, false, 2)...)
	}
	before := routing.ResolveConnectorText(requests, nil, nil, obstacles, strokes)
	if before[0].Clear || before[1].Clear || before[2].Clear || !before[3].Clear {
		t.Fatalf("fixture lost its three-way dependency: %v", before)
	}
	for repeat := 0; repeat < 2; repeat++ {
		after := append([]routing.ConnectorTextPlacement(nil), before...)
		routing.RefineConnectorTextJoint(after, requests, nil, nil, obstacles, strokes, connectorJointEmptyBody)
		if after[3] != before[3] {
			t.Fatal("moved a clear label")
		}
		for i, p := range after {
			if !p.Clear {
				t.Fatal("cooperative packing still blocked")
			}
			if p.X < -100 || p.X > 100 || p.Y != requests[i].Points[0][1] {
				t.Fatal("label left its authored route")
			}
			for j, q := range after {
				if i != j && geometry.Collides(p.Box, []geometry.ScreenRect{q.Box}) {
					t.Fatal("joint solution overlaps a peer")
				}
			}
		}
		settled := append([]routing.ConnectorTextPlacement(nil), after...)
		routing.RefineConnectorTextJoint(after, requests, nil, nil, obstacles, strokes, connectorJointEmptyBody)
		if !reflect.DeepEqual(settled, after) {
			t.Fatal("accepted solution was not stable")
		}
	}
}

func TestConnectorTextJointFiniteDomainOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261012, 1579))
	// Enumerate every combination independently, including retained blocked
	// pills. Two untouched pills may retain an old conflict; a moved one must
	// clear all peers. Check both maximum clear count and minimum displacement.
	for trial := 0; trial < 180; trial++ {
		n := 2 + trial%4
		old := make([]routing.ConnectorTextPlacement, n)
		domains := make([][]routing.ConnectorTextJointChoice, n)
		component := make([]int, n)
		for i := range old {
			component[i] = i
			x, y := rng.Float64()*100, rng.Float64()*70
			old[i] = routing.ConnectorTextPlacement{X: x, Y: y, Box: geometry.ScreenRect{X0: x - 20, Y0: y - 10, X1: x + 20, Y1: y + 10}}
			for j := 0; j < 3; j++ {
				u, v := rng.Float64()*200, rng.Float64()*120
				p := routing.ConnectorTextPlacement{X: u, Y: v, Clear: true, Box: geometry.ScreenRect{X0: u - 20, Y0: v - 10, X1: u + 20, Y1: v + 10}}
				domains[i] = append(domains[i], routing.ConnectorTextJointChoice{Placement: p, Distance: math.Hypot(u-x, v-y)})
			}
		}
		bestCount, bestDistance := 0, 0.
		choices := make([]int, n)
		combinations := 1 << (2 * n)
		for bits := 0; bits < combinations; bits++ {
			count, distance, valid := 0, 0., true
			for i := range choices {
				choices[i] = (bits >> (2 * i)) & 3
				if choices[i] < 3 {
					count++
					distance += domains[i][choices[i]].Distance
				}
			}
			for i := 0; i < n && valid; i++ {
				a := old[i].Box
				if choices[i] < 3 {
					a = domains[i][choices[i]].Placement.Box
				}
				for j := 0; j < i; j++ {
					b := old[j].Box
					if choices[j] < 3 {
						b = domains[j][choices[j]].Placement.Box
					}
					if (choices[i] < 3 || choices[j] < 3) && a.X0 < b.X1+6 && a.X1 > b.X0-6 && a.Y0 < b.Y1+6 && a.Y1 > b.Y0-6 {
						valid = false
					}
				}
			}
			if valid && (count > bestCount || count == bestCount && distance < bestDistance) {
				bestCount, bestDistance = count, distance
			}
		}
		next := append([]routing.ConnectorTextPlacement(nil), old...)
		budget := 1000000
		routing.SolveConnectorTextJointComponent(next, domains, component, &budget)
		count, distance := 0, 0.
		for i, p := range next {
			if p.Clear {
				count++
				distance += math.Hypot(p.X-old[i].X, p.Y-old[i].Y)
			} else if p != old[i] {
				t.Fatal("moved an unresolved label")
			}
		}
		if budget <= 0 || count != bestCount || math.Abs(distance-bestDistance) > 1e-8 {
			t.Fatalf("case %d got %d/%g want %d/%g budget %d", trial, count, distance, bestCount, bestDistance, budget)
		}
	}
}

func TestConnectorTextJointWholeArrangement(t *testing.T) {
	rng := rand.New(rand.NewPCG(479, 20261012))
	improved := 0
	for trial := 0; trial < 300; trial++ {
		var requests []routing.ConnectorTextRequest
		var obstacles []routing.ConnectorTextObstacle
		var strokes []routing.ConnectorTextStroke
		bodies := []geometry.ScreenRect{{X0: 120, Y0: 130, X1: 170, Y1: 150}}
		for i := 0; i < 6; i++ {
			points := [][2]float64{{rng.Float64()*400 - 200, rng.Float64() * 200}, {rng.Float64()*400 - 200, rng.Float64() * 200}}
			curved := (trial+i)%3 == 0
			if curved {
				points = append(points[:1], [2]float64{0, 250}, points[1])
			}
			requests = append(requests, routing.ConnectorTextRequest{Index: i, Points: points, Curved: curved, Block: typography.ScreenTextBlock{Width: 60 + rng.Float64()*80, Height: 18 + rng.Float64()*20}})
			obstacles = append(obstacles, routing.ConnectorTextStrokeObstacles(i, points, curved, 2)...)
			strokes = append(strokes, routing.ConnectorTextStrokes(i, points, curved, 2)...)
		}
		old := routing.ResolveConnectorText(requests, bodies, nil, obstacles, strokes)
		next := append([]routing.ConnectorTextPlacement(nil), old...)
		routing.RefineConnectorTextJoint(next, requests, bodies, nil, obstacles, strokes, connectorJointEmptyBody)
		again := append([]routing.ConnectorTextPlacement(nil), old...)
		routing.RefineConnectorTextJoint(again, requests, bodies, nil, obstacles, strokes, connectorJointEmptyBody)
		if !reflect.DeepEqual(next, again) {
			t.Fatal("nondeterministic search")
		}
		for i, p := range next {
			if old[i].Clear || !p.Clear {
				if p != old[i] {
					t.Fatal("moved a clear or unresolved pill")
				}
				continue
			}
			improved++
			if geometry.Collides(p.Box, bodies) {
				t.Fatal("candidate intersects a fixed body")
			}
			for j, peer := range next {
				if j != i && geometry.Collides(p.Box, []geometry.ScreenRect{peer.Box}) {
					t.Fatal("candidate borrows another pill's final slot")
				}
			}
			for _, stroke := range strokes {
				if stroke.Owner != i && routing.ConnectorTextStrokeHits(p.Box, []routing.ConnectorTextStroke{stroke}) {
					t.Fatal("candidate covers another submitted route")
				}
			}
		}
	}
	if improved == 0 {
		t.Fatal("random corpus never exercised joint improvement")
	}
	t.Logf("joint search improved %d labels in 300 arrangements", improved)
}

func TestConnectorTextJointRealScenesAndFallback(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		for _, unsupported := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/unknown=%v", projection, unsupported), func(t *testing.T) {
				doc := connectorTextJointScene(projection, 25, 400, 14, false, 3)
				if unsupported {
					doc.Scene().Parts[0].Label = "Unmeasured"
				}
				saved, _ := json.Marshal(doc)
				scene, report := engine.RenderSceneWithReport(doc)
				if len(scene.ConnectorLabels) != 3 || !reflect.DeepEqual(scene.ConnectorLabels, report.ConnectorLabels) || scene.SVG != render.RenderScene(doc).SVG {
					t.Fatal("render/report/preview diverged")
				}
				for _, record := range scene.ConnectorLabels {
					if (record.Label.Typography.Placement == "blocked") != unsupported {
						t.Fatal("joint placement or capability fallback lost")
					}
				}
				now, _ := json.Marshal(doc)
				if string(saved) != string(now) {
					t.Fatal("joint search changed authored data")
				}
			})
		}
	}
}

func TestConnectorTextJointBudgetAndContent(t *testing.T) {
	req := routing.ConnectorTextRequest{Points: [][2]float64{{0, 0}, {400, 0}}, Block: typography.ScreenTextBlock{Width: 80, Height: 20}}
	old := routing.ConnectorTextPlacement{X: 200, Y: 0, Clear: false, Box: routing.ConnectorTextBox(req, 200, 0)}
	if got := routing.ConnectorTextJointCandidates(req, old, nil, nil, &routing.ConnectorTextJointBudget{}); len(got) != 0 {
		t.Fatal("exhausted budget generated candidates")
	}
	for _, supported := range []bool{false, true} {
		positions := []routing.ConnectorTextPlacement{old, old}
		requests := []routing.ConnectorTextRequest{req, req}
		body := connectorBodyTestRegion([][2]float64{{-200, -200}, {600, -200}, {600, 200}, {-200, 200}})
		calls := 0
		source := func() (routing.ConnectorTextBodies, bool) { calls++; return body, supported }
		routing.RefineConnectorTextJoint(positions, requests, nil, nil, nil, nil, source)
		if calls != 1 || positions[0] != old || positions[1] != old {
			t.Fatal("unknown or filled content ignored")
		}
	}
	// Exhaustion can retain a verified partial assignment, but never an
	// unverified search prefix. Run every early stop in a dependent component.
	domains := [][]routing.ConnectorTextJointChoice{{{Placement: routing.ConnectorTextPlacement{X: 0, Y: 0, Clear: true, Box: geometry.ScreenRect{X0: -40, Y0: -10, X1: 40, Y1: 10}}, Distance: 200}}, {{Placement: routing.ConnectorTextPlacement{X: 400, Y: 0, Clear: true, Box: geometry.ScreenRect{X0: 360, Y0: -10, X1: 440, Y1: 10}}, Distance: 200}}}
	for limit := 0; limit < 30; limit++ {
		positions := []routing.ConnectorTextPlacement{old, old}
		budget := limit
		routing.SolveConnectorTextJointComponent(positions, domains, []int{0, 1}, &budget)
		if (positions[0].Clear || positions[1].Clear) && geometry.Collides(positions[0].Box, []geometry.ScreenRect{positions[1].Box}) {
			t.Fatal("exhausted search submitted an incomplete assignment")
		}
	}
}

func TestConnectorTextJointBodyBoundarySlots(t *testing.T) {
	// A body outline extends a little past the older AABB. Simply filtering
	// its interval endpoints loses these feasible cooperative assignments;
	// re-solving with submitted borders recovers the safe nearby boundaries.
	for _, c := range []struct {
		gap, length, size float64
		multiline         bool
	}{{25, 400, 18, false}, {25, 500, 22, false}, {35, 400, 18, true}, {35, 500, 22, false}, {35, 500, 22, true}, {50, 500, 22, true}} {
		t.Run(fmt.Sprintf("%g/%g/%g/%v", c.gap, c.length, c.size, c.multiline), func(t *testing.T) {
			scene := render.RenderScene(connectorTextJointScene("iso", c.gap, c.length, c.size, c.multiline, 3))
			if len(scene.ConnectorLabels) != 3 {
				t.Fatal("missing cooperative labels")
			}
			for _, record := range scene.ConnectorLabels {
				if record.Label.Typography.Placement != "clear-within-scope" {
					t.Fatal("submitted body boundary slot was lost")
				}
			}
		})
	}
}

func connectorTextJointScene(projection string, gap, length, size float64, multiline bool, count int) *model.Document {
	n := &model.Node{Shape: "composite"}
	doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}, Canvas: &model.Canvas{Projection: projection, AspectRatio: -1}}
	for i := 0; i < count; i++ {
		a, b := &model.WorldPoint{WY: float64(i) * gap}, &model.WorldPoint{WX: length, WY: float64(i) * gap}
		geom := &model.Geom{W: 40, D: 8, H: 6}
		if projection == "iso" {
			a = &model.WorldPoint{WX: float64(i) * gap, WY: float64(i) * gap}
			b = &model.WorldPoint{WX: length/1.7320508075688772 + float64(i)*gap, WY: -length/1.7320508075688772 + float64(i)*gap}
			geom = &model.Geom{W: 16, D: 8, H: 6}
		}
		from, to := fmt.Sprintf("source-%d", i), fmt.Sprintf("target-%d", i)
		n.Parts = append(n.Parts, &model.CompositePart{ID: from, Shape: "rectangle", Geom: geom, Offset: a}, &model.CompositePart{ID: to, Shape: "rectangle", Geom: geom, Offset: b})
		label := "REQUEST RESPONSE"
		if multiline {
			label = "REQUEST RESPONSE\nAV office"
		}
		n.Connectors = append(n.Connectors, &model.Connector{From: from, To: to, Routing: "straight", Arrow: "triangle", Label: label, LabelFontFamily: "Source Sans Pro", LabelFontSize: size})
	}
	return doc
}
