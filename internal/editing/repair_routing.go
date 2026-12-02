package editing

import (
	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
)

// maxRoutingUpgradesPerRound caps how many connectors one repair iteration
// may upgrade, so a dense scene escalates gradually and every accepted step
// stays individually measured against the converging loop.
const maxRoutingUpgradesPerRound = 3

// RoutingDefectSum is the weighted crossing/tunnel sum the actuator
// optimizes, in readability.go's own weighting (tunnel 3, crossing 1).
func RoutingDefectSum(r diagnostics.ReadabilityReport) float64 {
	return diagnostics.WTunnel*float64(r.Tunnels) + diagnostics.WCrossing*float64(r.Crossings)
}

// RepairRouting upgrades orthogonal connectors implicated in a crossing or
// tunnel to orthogonal2, one at a time, keeping only strict improvements.
// Returns whether any connector's routing changed.
func RepairRouting(doc *model.Document, scene *model.Node) bool {
	if doc == nil || scene == nil || len(scene.Connectors) == 0 {
		return false
	}
	// Candidate screen before any (expensive) measurement: only a plain
	// orthogonal connector with no hand-authored route override (bend /
	// waypoints — a user-dragged route is the user's call, never rerouted).
	candidate := func(c *model.Connector) bool {
		return c != nil && c.Routing == "orthogonal" && c.Elbow == "" && c.Bend == nil && len(c.Waypoints) == 0 && len(c.Waypoints3D) == 0
	}
	any := false
	for _, c := range scene.Connectors {
		if candidate(c) {
			any = true
			break
		}
	}
	if !any {
		return false
	}
	before := diagnostics.Readability(doc)
	base := RoutingDefectSum(before)
	if base <= 0 {
		return false // no crossing/tunnel anywhere — nothing to repair
	}
	baseCost := before.Cost
	defectsBefore := diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
	implicated := routingDefectConnectors(scene, doc.Theme, doc.Canvas)
	changed, upgrades := false, 0
	for ci := 0; ci < len(scene.Connectors) && upgrades < maxRoutingUpgradesPerRound; ci++ {
		c := scene.Connectors[ci]
		if !candidate(c) || !implicated[ci] {
			continue
		}
		c.Routing = "orthogonal2"
		now := diagnostics.Readability(doc)
		sum := RoutingDefectSum(now)
		var nextDefects quality.VisualDefects
		if sum < base-1e-9 && now.Cost < baseCost-1e-9 {
			nextDefects = diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
		}
		if nextDefects != nil && nextDefects.NoWorseThan(defectsBefore) {
			base, baseCost = sum, now.Cost
			defectsBefore = nextDefects
			changed = true
			upgrades++
			if base <= 0 {
				break // routing-clean — stop escalating
			}
		} else {
			c.Routing = "orthogonal" // no strict win — roll back untouched
		}
	}
	return changed
}

// routingDefectConnectors returns the set of connector indices whose REAL
// rendered iso route (in-memory collector, WS-E) participates in a tunnel or
// an edge-edge crossing — the same kernel and exclusions as evalGeom, but
// attributed per connector so the actuator knows which edge to escalate.
func routingDefectConnectors(scene *model.Node, theme *model.Theme, canvas *model.Canvas) map[int]bool {
	n := scenepkg.CloneSceneForEval(scene)
	rects, _, edges := render.BuildPlanModel(n, theme, canvas)
	real := diagnostics.IsoCollectedRoutes(n, theme, canvas, false)
	for i := range edges {
		if r, ok := real[edges[i].Ci]; ok {
			edges[i].Pts = r
		}
	}
	var leaves []geometry.PlanRect
	for _, r := range rects {
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	bad := map[int]bool{}
	for _, e := range edges {
		if routing.RouteTunnels(e.Pts, e.From.Id, e.To.Id, geometry.EdgeZLevel(e.From, e.To), leaves) > 0 {
			bad[e.Ci] = true
		}
	}
	for i := 0; i < len(edges); i++ {
		for j := i + 1; j < len(edges); j++ {
			if quality.EdgesAdjacent(edges[i], edges[j]) {
				continue // shared endpoint = hub, not a crossing (evalGeom)
			}
			if routesIntersect(edges[i].Pts, edges[j].Pts) {
				bad[edges[i].Ci] = true
				bad[edges[j].Ci] = true
			}
		}
	}
	return bad
}

// routesIntersect reports whether two polyline routes properly cross
// (interior intersection, endpoints touching excluded — segInt's rule).
func routesIntersect(a, b [][2]float64) bool {
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			if _, ok := geometry.SegInt(a[i-1], a[i], b[j-1], b[j]); ok {
				return true
			}
		}
	}
	return false
}
