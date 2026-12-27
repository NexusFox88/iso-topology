package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// PlanRouteCandidates enumerates the orthogonal 2-bend routes between two
// footprints: an x-first and a y-first staircase, each with the cross leg at
// the midpoint OR flush against the target. The selector scores these and keeps
// the cheapest; the baseline planRoute is just the dominant-axis midpoint pick.
func PlanRouteCandidates(fr, to geometry.PlanRect) [][][2]float64 {
	fcx, fcy := fr.X+fr.W/2, fr.Y+fr.D/2
	tcx, tcy := to.X+to.W/2, to.Y+to.D/2
	sx, ex := fr.X+fr.W, to.X
	if tcx < fcx {
		sx, ex = fr.X, to.X+to.W
	}
	sy, ey := fr.Y+fr.D, to.Y
	if tcy < fcy {
		sy, ey = fr.Y, to.Y+to.D
	}
	var c [][][2]float64
	for _, mx := range []float64{(sx + ex) / 2, ex} { // x-first staircases
		c = append(c, [][2]float64{{sx, fcy}, {mx, fcy}, {mx, tcy}, {ex, tcy}})
	}
	for _, my := range []float64{(sy + ey) / 2, ey} { // y-first staircases
		c = append(c, [][2]float64{{fcx, sy}, {fcx, my}, {tcx, my}, {tcx, ey}})
	}
	// Outward U-routes keep a real lead at both ports when the midpoint
	// channels collapse or an obstacle blocks the direct corridor. In
	// particular, equal-height nodes cannot safely detour along their own
	// top/bottom borders using a zero-length terminal leg.
	const lead = 12.0
	for _, side := range []int{-1, 1} {
		fy, ty, channel := fr.Y, to.Y, math.Min(fr.Y, to.Y)-lead
		if side > 0 {
			fy, ty, channel = fr.Y+fr.D, to.Y+to.D, math.Max(fr.Y+fr.D, to.Y+to.D)+lead
		}
		c = append(c, [][2]float64{{fcx, fy}, {fcx, channel}, {tcx, channel}, {tcx, ty}})
		fx, tx, channel := fr.X, to.X, math.Min(fr.X, to.X)-lead
		if side > 0 {
			fx, tx, channel = fr.X+fr.W, to.X+to.W, math.Max(fr.X+fr.W, to.X+to.W)+lead
		}
		c = append(c, [][2]float64{{fx, fcy}, {channel, fcy}, {channel, tcy}, {tx, tcy}})
	}
	return c
}

// A route must leave and enter a face transversely. A zero terminal leg in a
// flush candidate can otherwise win the bend score while placing the arrow
// along the target's border, which visually loses the connection entirely.
func PlanAttachmentsValid(pts [][2]float64, fr, to geometry.PlanRect) bool {
	if len(pts) < 2 {
		return false
	}
	outward := func(r geometry.PlanRect, p, q [2]float64) bool {
		const eps = 1e-7
		dx, dy := q[0]-p[0], q[1]-p[1]
		if math.Abs(p[0]-r.X) < eps {
			return dx < -eps && math.Abs(dy) < eps
		}
		if math.Abs(p[0]-(r.X+r.W)) < eps {
			return dx > eps && math.Abs(dy) < eps
		}
		if math.Abs(p[1]-r.Y) < eps {
			return dy < -eps && math.Abs(dx) < eps
		}
		if math.Abs(p[1]-(r.Y+r.D)) < eps {
			return dy > eps && math.Abs(dx) < eps
		}
		return false
	}
	i, j := 1, len(pts)-2
	for i < len(pts) && pts[i] == pts[0] {
		i++
	}
	for j >= 0 && pts[j] == pts[len(pts)-1] {
		j--
	}
	return i < len(pts) && j >= 0 && outward(fr, pts[0], pts[i]) && outward(to, pts[len(pts)-1], pts[j])
}

// RouteCost is the per-edge slice of the scorecard: tunnelling a node is worst,
// then crossing an existing edge, then bends, then a small length tiebreak.
func RouteCost(pts [][2]float64, fr, to geometry.PlanRect, nodes []geometry.PlanRect, placed [][][2]float64) float64 {
	cost := 0.0
	ez := geometry.EdgeZLevel(fr, to)
	for _, r := range nodes {
		if r.Id == fr.Id || r.Id == to.Id || r.H <= geometry.PlanThinH ||
			!geometry.SameFloor(ez, r) || geometry.EnclosesBoth(r, fr, to) {
			continue
		}
		if geometry.RouteHitsRect(pts, r) {
			cost += 1000
		}
	}
	for _, pl := range placed {
		for a := 1; a < len(pts); a++ {
			for b := 1; b < len(pl); b++ {
				if _, ok := geometry.SegInt(pts[a-1], pts[a], pl[b-1], pl[b]); ok {
					cost += 100
				}
			}
		}
	}
	cost += 3 * float64(geometry.PlanBends(pts))
	cost += 0.01 * geometry.PlanLen(pts)
	return cost
}

// PlanEndpoints resolves connector ownership in authored order. An
// isometric observation already has routes, but needs these same footprints.
func PlanEndpoints(n *model.Node, rects []geometry.PlanRect) (byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	byID = map[string]geometry.PlanRect{}
	for _, r := range rects {
		if r.Id != "" {
			byID[r.Id] = r
		}
	}
	for ci, c := range n.Connectors {
		if c == nil {
			continue
		}
		fr, okF := byID[model.ConnectorTarget(c.From)]
		to, okT := byID[model.ConnectorTarget(c.To)]
		// Plan collapses the displayed stack, but replica references still
		// connect to that footprint instead of silently losing the edge.
		if !okF {
			fr, okF = byID[scene.StackBase(model.ConnectorTarget(c.From))]
		}
		if !okT {
			to, okT = byID[scene.StackBase(model.ConnectorTarget(c.To))]
		}
		if !okF || !okT {
			continue // dangling endpoint — Validate already flags it
		}
		// Local copy keeps authored 3D geometry intact during plan edits.
		if len(c.PlanWaypoints) > 0 {
			copy := *c
			copy.Waypoints3D = c.PlanWaypoints
			c = &copy
		}
		edges = append(edges, scene.PlanEdge{Ci: ci, C: c, From: fr, To: to})
	}
	return
}

func RoutePlanGeometry(n *model.Node, rects []geometry.PlanRect, optimize bool) (byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	byID, edges = PlanEndpoints(n, rects)
	var leaves []geometry.PlanRect
	for _, r := range rects {
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	var placed [][][2]float64
	for i := range edges {
		c, fr, to := edges[i].C, edges[i].From, edges[i].To
		var pts [][2]float64
		switch {
		case len(c.Waypoints3D) > 0 && (c.Routing == "orthogonal" || c.Routing == "orthogonal2"):
			a, b := PlanConnectionPort(fr, to, c.From), PlanConnectionPort(to, fr, c.To)
			path := [][3]float64{{a.WX, a.WY, 0}}
			for _, wp := range c.Waypoints3D {
				path = append(path, [3]float64{wp.WX, wp.WY, 0})
			}
			path = append(path, [3]float64{b.WX, b.WY, 0})
			for _, p := range OrthogonalThread3D(path) {
				pts = append(pts, [2]float64{p[0], p[1]})
			}
		case IsFixedPortRef(c.From) || IsFixedPortRef(c.To):
			pts = PlanFixedPortRoute(fr, to, c, leaves, placed)
		case c.Routing == "straight":
			// A straight connector renders as a direct line, so it must be
			// SCORED as one — not the orthogonal staircase the router would pick.
			// Otherwise two crossing straight diagonals (or a line tunnelling a
			// node) read as clean, because the staircase avoids what the straight
			// line does not.
			pts = [][2]float64{
				{fr.X + fr.W/2, fr.Y + fr.D/2},
				{to.X + to.W/2, to.Y + to.D/2},
			}
		case optimize:
			pts = SelectRoute(fr, to, leaves, placed)
		default:
			pts = planRoute(fr, to)
		}
		placed = append(placed, pts)
		edges[i].Pts = pts
	}
	return
}

// SelectRoute picks the candidate route with the lowest scorecard cost given
// the node obstacles and the routes already placed this pass.
func SelectRoute(fr, to geometry.PlanRect, nodes []geometry.PlanRect, placed [][][2]float64) [][2]float64 {
	best := planRoute(fr, to)
	bestCost := math.Inf(1)
	if PlanAttachmentsValid(best, fr, to) {
		bestCost = RouteCost(best, fr, to, nodes, placed)
	}
	for _, cand := range PlanRouteCandidates(fr, to) {
		if !PlanAttachmentsValid(cand, fr, to) {
			continue
		}
		if cost := RouteCost(cand, fr, to, nodes, placed); cost < bestCost {
			best, bestCost = cand, cost
		}
	}
	return best
}

// planRoute builds an orthogonal route between two footprints along the
// dominant axis and returns its corner points in WORLD coords, source→target.
// Both the renderer and the layout evaluator read these same points, so the
// metrics measure exactly what is drawn.
func planRoute(fr, to geometry.PlanRect) [][2]float64 {
	fcx, fcy := fr.X+fr.W/2, fr.Y+fr.D/2
	tcx, tcy := to.X+to.W/2, to.Y+to.D/2
	if math.Abs(tcx-fcx) >= math.Abs(tcy-fcy) {
		// horizontal-dominant: exit left/right faces, elbow at mid-x.
		sx, ex := fr.X+fr.W, to.X
		if tcx < fcx {
			sx, ex = fr.X, to.X+to.W
		}
		midx := (sx + ex) / 2
		return [][2]float64{{sx, fcy}, {midx, fcy}, {midx, tcy}, {ex, tcy}}
	}
	// vertical-dominant: exit top/bottom faces, elbow at mid-y.
	sy, ey := fr.Y+fr.D, to.Y
	if tcy < fcy {
		sy, ey = fr.Y, to.Y+to.D
	}
	midy := (sy + ey) / 2
	return [][2]float64{{fcx, sy}, {fcx, midy}, {tcx, midy}, {tcx, ey}}
}

// RouteTunnels counts unrelated nodes a candidate world route passes through,
// reusing the scorecard kernel so the engine router (inject.go) and the
// evaluator judge tunnelling identically. routeZ is the route's world plane;
// obstacles exclude substrates already.
func RouteTunnels(pts [][2]float64, srcID, tgtID string, routeZ float64, obstacles []geometry.PlanRect) int {
	var src, tgt geometry.PlanRect
	for _, r := range obstacles {
		if r.Id == srcID {
			src = r
		}
		if r.Id == tgtID {
			tgt = r
		}
	}
	n := 0
	for _, r := range obstacles {
		if r.Id == srcID || r.Id == tgtID || r.H <= geometry.PlanThinH ||
			!geometry.SameFloor(routeZ, r) || geometry.EnclosesBoth(r, src, tgt) {
			continue
		}
		if geometry.RouteHitsRect(pts, r) {
			n++
		}
	}
	return n
}

// InflatePlanRects grows each footprint by m on every side (x/y only — z-floor
// stays) so routing keeps a visible clearance instead of grazing a face.
func InflatePlanRects(rs []geometry.PlanRect, m float64) []geometry.PlanRect {
	out := make([]geometry.PlanRect, len(rs))
	for i, r := range rs {
		out[i] = r
		out[i].X, out[i].Y = r.X-m, r.Y-m
		out[i].W, out[i].D = r.W+2*m, r.D+2*m
	}
	return out
}

// AvoidingPlanRoute returns the orthogonal route between two footprints that least
// tunnels the obstacles: the normal staircases PLUS detour candidates whose
// cross-leg runs in a clear lane just beyond the obstacle cluster (so the route
// goes AROUND it, not through it). Cost ranks by tunnelling, then bends/length.
func AvoidingPlanRoute(fr, to geometry.PlanRect, obstacles []geometry.PlanRect) [][2]float64 {
	ez := geometry.EdgeZLevel(fr, to)
	cands := PlanRouteCandidates(fr, to)

	var obs []geometry.PlanRect
	for _, r := range obstacles {
		if r.Id == fr.Id || r.Id == to.Id || r.H <= geometry.PlanThinH || !geometry.SameFloor(ez, r) || geometry.EnclosesBoth(r, fr, to) {
			continue
		}
		obs = append(obs, r)
	}
	if len(obs) > 0 {
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, r := range obs {
			minX, minY = math.Min(minX, r.X), math.Min(minY, r.Y)
			maxX, maxY = math.Max(maxX, r.X+r.W), math.Max(maxY, r.Y+r.D)
		}
		const mgn = 16.0
		fcx, fcy := fr.X+fr.W/2, fr.Y+fr.D/2
		tcx, tcy := to.X+to.W/2, to.Y+to.D/2
		// vertical detours: exit along y to a clear lane above/below, cross, return
		for _, laneY := range []float64{minY - mgn, maxY + mgn} {
			sy, ey := fr.Y, to.Y
			if laneY > fcy {
				sy = fr.Y + fr.D
			}
			if laneY > tcy {
				ey = to.Y + to.D
			}
			cands = append(cands, [][2]float64{{fcx, sy}, {fcx, laneY}, {tcx, laneY}, {tcx, ey}})
		}
		// horizontal detours: exit along x to a clear lane left/right, cross, return
		for _, laneX := range []float64{minX - mgn, maxX + mgn} {
			sx, ex := fr.X, to.X
			if laneX > fcx {
				sx = fr.X + fr.W
			}
			if laneX > tcx {
				ex = to.X + to.W
			}
			cands = append(cands, [][2]float64{{sx, fcy}, {laneX, fcy}, {laneX, tcy}, {ex, tcy}})
		}
	}

	best := cands[0]
	bestCost := RouteCost(best, fr, to, obstacles, nil)
	for _, c := range cands[1:] {
		if cost := RouteCost(c, fr, to, obstacles, nil); cost < bestCost {
			best, bestCost = c, cost
		}
	}
	return best
}
