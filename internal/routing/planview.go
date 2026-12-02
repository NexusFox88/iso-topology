package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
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
