package integration_test

import (
	"encoding/json"
	"fmt"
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
)

func TestConnectorTextConflictShortfallIndependentOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261012, 67867967))
	hits := 0
	for trial := 0; trial < 1200; trial++ {
		scale := math.Pow(10, float64(trial%5)-2)
		x, y := rng.Float64()*100*scale, rng.Float64()*100*scale
		box := geometry.ScreenRect{X0: x, Y0: y, X1: x + (5+rng.Float64()*40)*scale, Y1: y + (5+rng.Float64()*40)*scale}
		o := geometry.ScreenRect{X0: x + (rng.Float64()-.5)*100*scale, Y0: y + (rng.Float64()-.5)*100*scale, X1: 0, Y1: 0}
		o.X1 = o.X0 + 30*scale
		o.Y1 = o.Y0 + 20*scale
		stroke := routing.ConnectorTextStroke{A: [2]float64{x + (rng.Float64()-.5)*100*scale, y + (rng.Float64()-.5)*100*scale}, B: [2]float64{x + (rng.Float64()-.5)*100*scale, y + (rng.Float64()-.5)*100*scale}, Radius: 2 * scale}
		if trial%11 == 0 {
			stroke.B = stroke.A
		}
		for _, kind := range []string{"rect", "stroke"} {
			collidesWith := func(b geometry.ScreenRect) bool { return geometry.Collides(b, []geometry.ScreenRect{o}) }
			depth := routing.ConnectorTextRectShortfall(box, o)
			if kind == "stroke" {
				depth = routing.ConnectorTextStrokeShortfall(box, stroke)
				collidesWith = func(b geometry.ScreenRect) bool {
					return routing.ConnectorTextStrokeHits(b, []routing.ConnectorTextStroke{stroke})
				}
			}
			if !collidesWith(box) {
				if depth != 0 {
					t.Fatal("non-collision has positive depth")
				}
				continue
			}
			hits++
			// Independently move the actual rectangle, testing the original
			// slab/AABB predicates. A convex forbidden region contains a square
			// iff all four corners are inside, so bisection over these four
			// translations gives its L-infinity interior depth without a hull.
			escapes := func(d float64) bool {
				for _, dx := range []float64{-d, d} {
					for _, dy := range []float64{-d, d} {
						if !collidesWith(geometry.ScreenRect{X0: box.X0 + dx, Y0: box.Y0 + dy, X1: box.X1 + dx, Y1: box.Y1 + dy}) {
							return true
						}
					}
				}
				return false
			}
			lo, hi := 0., 1000*scale+20
			if !escapes(hi) {
				t.Fatal("oracle search bound")
			}
			for i := 0; i < 60; i++ {
				mid := (lo + hi) / 2
				if escapes(mid) {
					hi = mid
				} else {
					lo = mid
				}
			}
			if math.Abs(depth-hi) > 1e-7*math.Max(1, scale) {
				t.Fatalf("trial %d %s depth=%g oracle=%g", trial, kind, depth, hi)
			}
		}
	}
	if hits < 500 {
		t.Fatal("insufficient intersection coverage")
	}
	t.Logf("2400 oracle comparisons, %d penetrating cases", hits)
}

func TestConnectorTextConflictIdentityAndObservation(t *testing.T) {
	record := func(index int, clear bool) routing.ConnectorLabelRecord {
		status := "blocked"
		if clear {
			status = "clear-within-scope"
		}
		return routing.ConnectorLabelRecord{ConnectorIndex: index, Label: routing.ConnectorLabel{Rect: [4]float64{20, 20, 40, 20}, Typography: &routing.ConnectorTypography{Placement: status}}}
	}
	records := []routing.ConnectorLabelRecord{record(7, false), record(8, true)}
	targets := []routing.ConnectorTextRectTarget{routing.ConnectorTextBodyTarget("node", 0, geometry.ScreenRect{X0: 25, Y0: 25, X1: 50, Y1: 45}), {Kind: "arrow", Index: 7, Rect: geometry.ScreenRect{X0: 30, Y0: 20, X1: 40, Y1: 30}}, {Kind: "label", Index: 4, Rect: geometry.ScreenRect{X0: 30, Y0: 20, X1: 40, Y1: 30}}}
	strokes := []routing.ConnectorTextStroke{{Owner: 7, A: [2]float64{0, 30}, B: [2]float64{80, 30}, Radius: 1}, {Owner: 0, A: [2]float64{0, 30}, B: [2]float64{40, 30}, Radius: 1}, {Owner: 0, A: [2]float64{40, 30}, B: [2]float64{80, 30}, Radius: 1}}
	routing.ObserveConnectorTextConflicts(records, targets, strokes)
	got := records[0].Label.Typography.Conflicts
	if len(got) != 5 || len(records[1].Label.Typography.Conflicts) != 0 {
		t.Fatal("wrong counterpart count or clear certificate changed")
	}
	encoded, _ := json.Marshal(records)
	if !strings.Contains(string(encoded), `"connector_index":0`) || !strings.Contains(string(encoded), `"part_index":0`) {
		t.Fatal("zero counterpart identity omitted")
	}
	for _, c := range got {
		if c.ClearanceShortfall <= 0 {
			t.Fatal("nonpositive conflict")
		}
		if c.Kind == "route" && *c.ConnectorIndex != 0 {
			t.Fatal("own route counted or peer identity lost")
		}
	}
	routing.ObserveConnectorTextConflicts(records, targets, strokes)
	second, _ := json.Marshal(records)
	if string(encoded) != string(second) {
		t.Fatal("observation not deterministic/idempotent")
	}
	records[0].Label.Typography.Placement = "clear-within-scope"
	routing.ObserveConnectorTextConflicts(records, targets, strokes)
	if len(records[0].Label.Typography.Conflicts) != 0 {
		t.Fatal("stale conflict retained")
	}
}

func connectorConflictRegressionDoc(severity bool) *model.Document {
	points := [][2]float64{{160, 320}, {0, 160}, {640, 80}, {400, 0}, {80, 640}, {400, 80}, {480, 0}, {400, 640}}
	if severity {
		points = [][2]float64{{160, 160}, {400, 560}, {240, 160}, {480, 160}, {160, 320}, {80, 640}, {560, 480}, {320, 480}}
	}
	n := &model.Node{Shape: "composite"}
	for i, p := range points {
		n.Parts = append(n.Parts, &model.CompositePart{ID: fmt.Sprintf("n%d", i), Shape: "rectangle", Geom: &model.Geom{W: 80, D: 60, H: 20}, Offset: &model.WorldPoint{WX: p[0], WY: p[1]}})
	}
	n.Parts[0].Label = "Unmeasured"
	for i := 0; i < 4; i++ {
		n.Connectors = append(n.Connectors, &model.Connector{From: fmt.Sprintf("n%d", i*2), To: fmt.Sprintf("n%d", i*2+1), Routing: "orthogonal", Arrow: "triangle", Label: "long request", LabelFontSize: 16, LabelFontFamily: "Source Sans Pro"})
	}
	return pinIsoFixtureFaces(&model.Document{Nodes: map[string]*model.Node{"scene": n}})
}

func TestRoutingRepairPreservesBlockedLabelCounterpartsAndSeverity(t *testing.T) {
	for _, severity := range []bool{false, true} {
		t.Run(fmt.Sprint(severity), func(t *testing.T) {
			doc := connectorConflictRegressionDoc(severity)
			n := doc.Scene()
			before := quality.VisualDefects{}
			routing.AddConnectorTextConflictDefects(before, render.RenderSceneObserved(doc, true).ConnectorLabels)
			key := quality.VisualDefect{Kind: "connector-label-body", A: "n2", Edge: 1}
			if severity {
				key = quality.VisualDefect{Kind: "connector-label-body", A: "n1", Edge: 3}
			}
			if before[key] <= 0 {
				t.Fatalf("regression fixture lost: %v", before)
			}
			saved, _ := json.Marshal(doc)
			cost := diagnostics.Readability(doc).Cost
			changed := editing.RepairRouting(doc, n)
			after := quality.VisualDefects{}
			routing.AddConnectorTextConflictDefects(after, render.RenderSceneObserved(doc, true).ConnectorLabels)
			if !after.NoWorseThan(before) {
				t.Fatalf("already-blocked label worsened: before=%v after=%v", before, after)
			}
			if changed && diagnostics.Readability(doc).Cost >= cost {
				t.Fatal("no strict routing improvement")
			}
			if !changed {
				now, _ := json.Marshal(doc)
				if string(saved) != string(now) {
					t.Fatal("rejected routing candidate modified input")
				}
			}
		})
	}
}

func TestConnectorTextConflictSceneAndReport(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		doc := connectorTextTestDoc(t, projection, "straight")
		doc.Scene().Connectors[0].Label = strings.Repeat(strings.Repeat("W", 80)+"\n", 8)
		doc.Scene().Connectors[0].LabelFontSize = 40
		saved, _ := json.Marshal(doc)
		preview := render.RenderScene(doc)
		scene, report := engine.RenderSceneWithReport(doc)
		if preview.SVG != scene.SVG || len(preview.ConnectorLabels) != len(scene.ConnectorLabels) {
			t.Fatal("diagnostics changed submitted scene")
		}
		for i, record := range scene.ConnectorLabels {
			if len(preview.ConnectorLabels[i].Label.Typography.Conflicts) != 0 {
				t.Fatal("preview eagerly collected detailed conflicts")
			}
			without := record
			typography := *record.Label.Typography
			typography.Conflicts = nil
			without.Label.Typography = &typography
			if !reflect.DeepEqual(without, preview.ConnectorLabels[i]) {
				t.Fatal("diagnostic request changed label geometry/status")
			}
		}
		if scene.SVG != render.RenderWithCanvas(doc.Scene(), doc.Theme, doc.Canvas, doc.Annotations) {
			t.Fatal("collection changed SVG")
		}
		if !reflect.DeepEqual(scene.ConnectorLabels, report.ConnectorLabels) {
			t.Fatal("report rebuilt conflict geometry")
		}
		after, _ := json.Marshal(doc)
		if string(saved) != string(after) {
			t.Fatal("report changed input")
		}
		found := false
		for _, r := range report.ConnectorLabels {
			if r.Label.Typography.Placement == "blocked" {
				if len(r.Label.Typography.Conflicts) == 0 {
					t.Fatal("blocked fixture has no counterparts")
				}
				found = true
			}
		}
		if !found {
			t.Fatal("fixture not blocked")
		}
	}
}

func TestConnectorTextConflictParallelAndLegacyIdentity(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		for _, legacy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", projection, legacy), func(t *testing.T) {
				doc := connectorTextTestDoc(t, projection, "straight")
				n := doc.Scene()
				n.Parts = n.Parts[:2]
				peer := *n.Connectors[0]
				peer.Label = ""
				peer.LabelFontFamily = ""
				if legacy {
					peer.Label = "legacy"
				}
				n.Connectors = []*model.Connector{n.Connectors[0], &peer}
				labels := render.RenderSceneObserved(doc, true).ConnectorLabels
				if len(labels) != 1 || labels[0].ConnectorIndex != 0 || labels[0].Label.Typography.Placement != "blocked" {
					t.Fatal("parallel route fixture changed")
				}
				route, label := false, false
				for _, c := range labels[0].Label.Typography.Conflicts {
					if c.Kind == "route" {
						if *c.ConnectorIndex != 1 {
							t.Fatal("own route counted")
						}
						route = true
					}
					if c.Kind == "label" {
						if *c.ConnectorIndex != 1 {
							t.Fatal("legacy peer identity lost")
						}
						label = true
					}
				}
				if !route || label != legacy {
					t.Fatalf("route=%v legacy=%v", route, label)
				}
			})
		}
	}
}

func TestConnectorTextConflictCollinearSubdivision(t *testing.T) {
	box := geometry.ScreenRect{X0: -50, Y0: -10, X1: 50, Y1: 10}
	whole := []routing.ConnectorTextStroke{{Owner: 1, A: [2]float64{-100, -100}, B: [2]float64{100, 100}, Radius: 2}}
	pieces := []routing.ConnectorTextStroke{{Owner: 1, A: [2]float64{-100, -100}, B: [2]float64{0, 0}, Radius: 2}, {Owner: 1, A: [2]float64{0, 0}, B: [2]float64{100, 100}, Radius: 2}}
	merged := routing.ConnectorTextConflictStrokes(pieces)
	if len(merged) != 1 || !reflect.DeepEqual(merged, whole) || routing.ConnectorTextStrokeShortfall(box, merged[0]) != routing.ConnectorTextStrokeShortfall(box, whole[0]) {
		t.Fatal("straight waypoint changes severity")
	}
	pieces[1].Owner = 2
	if len(routing.ConnectorTextConflictStrokes(pieces)) != 2 {
		t.Fatal("parallel identities merged")
	}
	pieces[1].Owner = 1
	pieces[1].Radius = 3
	if len(routing.ConnectorTextConflictStrokes(pieces)) != 2 {
		t.Fatal("different stroke widths merged")
	}
	pieces[1].Radius = 2
	pieces[1].A = [2]float64{1, 1}
	if len(routing.ConnectorTextConflictStrokes(pieces)) != 2 {
		t.Fatal("gap filled")
	}
	pieces[1].A = [2]float64{0, 0}
	pieces[1].B = [2]float64{100, 100.001}
	if len(routing.ConnectorTextConflictStrokes(pieces)) != 2 {
		t.Fatal("bend erased")
	}
	if pieces[0].B != ([2]float64{0, 0}) {
		t.Fatal("source strokes mutated")
	}
	points := []routing.ConnectorTextStroke{{Owner: 1, A: [2]float64{0, 0}, B: [2]float64{0, 0}, Radius: 2}, {Owner: 1, A: [2]float64{0, 100}, B: [2]float64{0, 100}, Radius: 2}}
	if len(routing.ConnectorTextConflictStrokes(points)) != 2 {
		t.Fatal("distinct point strokes merged")
	}
}

func BenchmarkConnectorTextConflictDiagnostics(b *testing.B) {
	for _, count := range []int{16, 64} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			doc := connectorTextDenseSearchScene(count)
			render.RenderSceneObserved(doc, true)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				render.RenderSceneObserved(doc, true)
			}
		})
	}
}
