package diagnostics_test

import (
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// Two parallel semantic edges take different physical routes. Moving the
// obstacle transfers the tunnel from one edge to the other: total counts are
// unchanged, but accepting it would damage a previously clear connection.
func TestVisualDefectsPreserveParallelEdgeIdentity(t *testing.T) {
	edges := []scene.PlanEdge{
		{Ci: 4, From: geometry.PlanRect{Id: "a"}, To: geometry.PlanRect{Id: "b"}, Pts: [][2]float64{{0, 10}, {100, 10}}},
		{Ci: 7, From: geometry.PlanRect{Id: "a"}, To: geometry.PlanRect{Id: "b"}, Pts: [][2]float64{{0, 50}, {100, 50}}},
	}
	obstacle := geometry.PlanRect{Id: "obstacle", X: 40, Y: 0, W: 20, D: 20, H: 80}
	before, after := quality.VisualDefects{}, quality.VisualDefects{}
	b := quality.EvalGeomWithDefects([]geometry.PlanRect{obstacle}, edges, before)
	obstacle.Y = 40
	a := quality.EvalGeomWithDefects([]geometry.PlanRect{obstacle}, edges, after)
	if b.EdgesThroughNodes != 1 || a.EdgesThroughNodes != 1 {
		t.Fatalf("fixture must preserve one tunnel: before %d, after %d", b.EdgesThroughNodes, a.EdgesThroughNodes)
	}
	if before[quality.VisualDefect{Kind: "tunnel", Edge: 4, A: "obstacle"}] != 1 || after[quality.VisualDefect{Kind: "tunnel", Edge: 7, A: "obstacle"}] != 1 {
		t.Fatalf("parallel edges lost their identities: before %v, after %v", before, after)
	}
	if after.NoWorseThan(before) {
		t.Fatal("a new tunnel on another parallel edge must be rejected")
	}
	if !before.NoWorseThan(before) || !(quality.VisualDefects{}).NoWorseThan(before) {
		t.Fatal("unchanged or cleared defects must remain admissible")
	}
}

func TestVisualDefectsPreserveCrossingPairIdentity(t *testing.T) {
	edges := []scene.PlanEdge{
		{Ci: 0, From: geometry.PlanRect{Id: "a"}, To: geometry.PlanRect{Id: "b"}, Pts: [][2]float64{{0, 10}, {100, 10}}},
		{Ci: 1, From: geometry.PlanRect{Id: "c"}, To: geometry.PlanRect{Id: "d"}, Pts: [][2]float64{{40, 0}, {40, 20}}},
		{Ci: 2, From: geometry.PlanRect{Id: "e"}, To: geometry.PlanRect{Id: "f"}, Pts: [][2]float64{{60, 40}, {60, 60}}},
	}
	before, after := quality.VisualDefects{}, quality.VisualDefects{}
	b := quality.EvalGeomWithDefects(nil, edges, before)
	edges[0].Pts = [][2]float64{{0, 50}, {100, 50}}
	a := quality.EvalGeomWithDefects(nil, edges, after)
	if b.Crossings != 1 || a.Crossings != 1 {
		t.Fatalf("fixture must preserve one crossing: before %d, after %d", b.Crossings, a.Crossings)
	}
	if after.NoWorseThan(before) {
		t.Fatal("clearing one crossing cannot pay for a different crossing")
	}
}
