package quality

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// PlanEdgeIssue flags one edge that tunnels through unrelated node footprints.
type PlanEdgeIssue struct {
	From    string       `json:"from"`
	To      string       `json:"to"`
	Through []string     `json:"through"`
	Pts     [][2]float64 `json:"-"` // overlay geometry, not serialised
}

// PlanReport is the layout-quality scorecard. Lower is better for every count;
// A clean DAG layout scores Crossings=0, EdgesThroughNodes=0, BackwardEdges=0,
// NodeOverlaps=0.
type PlanReport struct {
	Nodes             int     `json:"nodes"`
	Edges             int     `json:"edges"`
	Crossings         int     `json:"crossings"`
	EdgesThroughNodes int     `json:"edges_through_nodes"`
	BackwardEdges     int     `json:"backward_edges"`
	NodeOverlaps      int     `json:"node_overlaps"`
	TotalBends        int     `json:"total_bends"`
	TotalEdgeLen      float64 `json:"total_edge_len"`
	MaxEdgeLen        float64 `json:"max_edge_len"`
	FlowAxis          string  `json:"flow_axis"` // vertical | horizontal | none

	CrossingsAt   []geometry.PlanPoint `json:"crossings_at,omitempty"`
	ProblemEdges  []PlanEdgeIssue      `json:"problem_edges,omitempty"`
	RouteCrowding *PlanRouteCrowding   `json:"route_crowding,omitempty"`
}

// EvalGeom computes the scorecard from already-resolved leaf footprints and
// routed edges — shared by EvaluatePlan and the A/B harness so both score
// identically.
func EvalGeom(leaves []geometry.PlanRect, edges []scene.PlanEdge) *PlanReport {
	return EvalGeomWithDefects(leaves, edges, nil)
}

func EvalGeomWithDefects(leaves []geometry.PlanRect, edges []scene.PlanEdge, defects VisualDefects) *PlanReport {
	rep := &PlanReport{Nodes: len(leaves), Edges: len(edges)}

	// Per-edge: length, bends, flow contribution, tunnelling through nodes.
	var sumX, sumY float64
	for _, e := range edges {
		rep.TotalBends += geometry.PlanBends(e.Pts)
		l := geometry.PlanLen(e.Pts)
		rep.TotalEdgeLen += l
		if l > rep.MaxEdgeLen {
			rep.MaxEdgeLen = l
		}
		sumX += (e.To.X + e.To.W/2) - (e.From.X + e.From.W/2)
		sumY += (e.To.Y + e.To.D/2) - (e.From.Y + e.From.D/2)

		ez := geometry.EdgeZLevel(e.From, e.To)
		var through []string
		for _, r := range leaves {
			if r.Id == e.From.Id || r.Id == e.To.Id || r.H <= geometry.PlanThinH ||
				!geometry.SameFloor(ez, r) || geometry.EnclosesBoth(r, e.From, e.To) {
				continue // self/endpoint, flat decoration, stacked on another
				// z-floor, or a shared substrate both nodes sit on — none are
				// real obstacles (the plan view just flattens the height away)
			}
			if geometry.RouteHitsRect(e.Pts, r) {
				through = append(through, r.Id)
				defects.Add(VisualDefect{Kind: "tunnel", Edge: e.Ci, A: r.Id})
			}
		}
		if len(through) > 0 {
			rep.EdgesThroughNodes++
			rep.ProblemEdges = append(rep.ProblemEdges, PlanEdgeIssue{
				From: e.From.Id, To: e.To.Id, Through: through, Pts: e.Pts,
			})
		}
	}

	// Dominant flow axis + backward (against-flow) edges. A clean DAG drawn
	// top-down/left-right should have almost none.
	dir := 0.0
	if math.Abs(sumY) >= math.Abs(sumX) && math.Abs(sumY) > 1e-6 {
		rep.FlowAxis = "vertical"
		dir = math.Copysign(1, sumY)
	} else if math.Abs(sumX) > 1e-6 {
		rep.FlowAxis = "horizontal"
		dir = math.Copysign(1, sumX)
	} else {
		rep.FlowAxis = "none"
	}
	for _, e := range edges {
		var d float64
		if rep.FlowAxis == "vertical" {
			d = (e.To.Y + e.To.D/2) - (e.From.Y + e.From.D/2)
		} else if rep.FlowAxis == "horizontal" {
			d = (e.To.X + e.To.W/2) - (e.From.X + e.From.W/2)
		}
		if dir != 0 && math.Copysign(1, d) != dir && math.Abs(d) > 1e-6 {
			rep.BackwardEdges++
		}
	}

	// Crossings between non-adjacent edges (edges meeting at a shared node are
	// not crossings — that's just a hub).
	for i := 0; i < len(edges); i++ {
		for j := i + 1; j < len(edges); j++ {
			if EdgesAdjacent(edges[i], edges[j]) {
				continue
			}
			for a := 1; a < len(edges[i].Pts); a++ {
				for b := 1; b < len(edges[j].Pts); b++ {
					if p, ok := geometry.SegInt(edges[i].Pts[a-1], edges[i].Pts[a], edges[j].Pts[b-1], edges[j].Pts[b]); ok {
						rep.Crossings++
						defects.Add(VisualDefect{Kind: "crossing", Edge: edges[i].Ci, Peer: edges[j].Ci})
						rep.CrossingsAt = append(rep.CrossingsAt, p)
					}
				}
			}
		}
	}

	// Node overlaps among leaf footprints.
	for i := 0; i < len(leaves); i++ {
		for j := i + 1; j < len(leaves); j++ {
			if geometry.RectsOverlap(leaves[i], leaves[j]) {
				rep.NodeOverlaps++
				defects.Add(NodePairDefect("leaf-overlap", leaves[i].Id, leaves[j].Id))
			}
		}
	}
	return rep
}

func EdgesAdjacent(a, b scene.PlanEdge) bool {
	return a.From.Id == b.From.Id || a.From.Id == b.To.Id ||
		a.To.Id == b.From.Id || a.To.Id == b.To.Id
}
