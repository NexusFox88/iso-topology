package routing

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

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
