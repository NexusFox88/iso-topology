package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
	"sort"
)

// repairProjectedSearch preserves authored face anchors while making the
// searched middle corridor avoid projected silhouettes, not only footprints.
// Height transitions retain their existing 3-D route contract.
func (r *IsoRouter) repairProjectedSearch(path [][2]float64, from, to RouterAnchor, fixedFrom, fixedTo bool) [][2]float64 {
	if len(path) < 2 || math.Abs(from.Z-to.Z) > .01 {
		return path
	}
	var paint []ConnectorPaintPart
	var obstacles []geometry.PlanRect
	ids := make([]string, 0, len(r.Anchors.ByID))
	for id := range r.Anchors.ByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := r.Anchors.ByID[id]
		if p.IsSubstrate || id == from.ID && !fixedFrom || id == to.ID && !fixedTo {
			continue
		}
		region := PartBodyRegion(p, r.Anchors.Tx, r.Anchors.Ty)
		paint = append(paint, ConnectorPaintPart{Id: id, Region: region})
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, poly := range region {
			for _, v := range poly {
				x, y := geometry.IsoUnproject(v[0]-r.Anchors.Tx, v[1]-r.Anchors.Ty, from.Z)
				x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
			}
		}
		if !math.IsInf(x0, 1) {
			// An ulp of noise at a corridor boundary can change the winner
			// of a tie and force later wires around an unrelated device.
			x0, y0 = routingCoordinate(x0), routingCoordinate(y0)
			x1, y1 = routingCoordinate(x1), routingCoordinate(y1)
			obstacles = append(obstacles, geometry.PlanRect{Id: id, X: x0, Y: y0, Z: from.Z, W: x1 - x0, D: y1 - y0, H: geometry.PlanThinH + 1})
		}
	}
	coverage := prepareCoverage(paint)
	hidden := func(world [][2]float64) float64 {
		points := make([][2]float64, len(world))
		for i, p := range world {
			x, y := geometry.ProjectIso(p[0], p[1], from.Z)
			points[i] = [2]float64{x + r.Anchors.Tx, y + r.Anchors.Ty}
		}
		total := 0.
		for _, s := range observePreparedCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, coverage).Spans {
			if len(s.OpaqueParts) > 0 {
				a, b := points[s.Segment], points[s.Segment+1]
				total += math.Hypot(a[0]-b[0], a[1]-b[1]) * (s.T1 - s.T0)
			}
		}
		return total
	}
	if hidden(path) <= 1 {
		return path
	}
	// Both stubs are already outside the visible contour at fixed ports.
	// The searched middle must not pass back through either tile.
	candidate := searchCorridor(from, to, obstacles, r.placedRoutes, true, nil, true)
	if len(candidate) > 1 && hidden(candidate) < 1 && RouteTunnels(candidate, from.ID, to.ID, from.Z, r.obstacles) <= RouteTunnels(path, from.ID, to.ID, from.Z, r.obstacles) {
		return candidate
	}
	return path
}
