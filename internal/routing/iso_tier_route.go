package routing

import (
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"math"
	"sort"
)

// simplifyTieredIso compares complete 3-D routes, including both risers, against
// their submitted projected silhouettes. A clear floor route alone does not
// prove that its vertical approach is outside a raised endpoint or sibling.
func (r *IsoRouter) simplifyTieredIso(ci int, c *model.Connector, original IsoPath, a, b scene.PartInfo, collect bool) IsoPath {
	tx, ty, z := r.Anchors.Tx, r.Anchors.Ty, math.Min(a.OffWZ, b.OffWZ)
	source, target := PartBodyRegion(a, tx, ty), PartBodyRegion(b, tx, ty)
	clip := func(p [][2]float64) [][2]float64 {
		return ClipRouteStartRegion(ClipRouteEndRegion(p, target, 2), source, 1)
	}
	ids := make([]string, 0, len(r.Anchors.ByID))
	for id := range r.Anchors.ByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var paint []ConnectorPaintPart
	var obstacles []geometry.PlanRect
	for _, id := range ids {
		p := r.Anchors.ByID[id]
		if p.IsSubstrate {
			continue
		}
		region := PartBodyRegion(p, tx, ty)
		paint = append(paint, ConnectorPaintPart{Id: id, Region: region})
		if id == c.From || id == c.To {
			continue
		}
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, poly := range region {
			for _, v := range poly {
				x, y := geometry.IsoUnproject(v[0]-tx, v[1]-ty, z)
				x0 = math.Min(x0, x)
				y0 = math.Min(y0, y)
				x1 = math.Max(x1, x)
				y1 = math.Max(y1, y)
			}
		}
		obstacles = append(obstacles, geometry.PlanRect{Id: id, X: x0 - 4, Y: y0 - 4, Z: z, W: x1 - x0 + 8, D: y1 - y0 + 8, H: geometry.PlanThinH + 1})
	}
	for i, region := range r.captionRegions {
		id := fmt.Sprintf("caption:%d", i)
		paint = append(paint, ConnectorPaintPart{Id: id, Region: region})
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, poly := range region {
			for _, v := range poly {
				x, y := geometry.IsoUnproject(v[0]-tx, v[1]-ty, z)
				x0 = math.Min(x0, x)
				y0 = math.Min(y0, y)
				x1 = math.Max(x1, x)
				y1 = math.Max(y1, y)
			}
		}
		obstacles = append(obstacles, geometry.PlanRect{Id: id, X: x0 - 4, Y: y0 - 4, Z: z, W: x1 - x0 + 8, D: y1 - y0 + 8, H: geometry.PlanThinH + 1})
	}
	prepared := prepareCoverage(paint)
	hidden := func(points [][2]float64) float64 {
		sum := 0.0
		for _, s := range observePreparedCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, prepared).Spans {
			if len(s.OpaqueParts) > 0 {
				p, q := points[s.Segment], points[s.Segment+1]
				sum += math.Hypot(q[0]-p[0], q[1]-p[1]) * (s.T1 - s.T0)
			}
		}
		return sum
	}
	bestVisible := clip(append([][2]float64(nil), original.Points...))
	bestHidden := hidden(bestVisible)
	// Preserve already-clear cross-tier routes. Avoid speculative restyling.
	if bestHidden < 1 {
		return original
	}
	others := append([][][2]float64(nil), r.placedVisible...)
	bestCost := isoSimpleCrowding(bestVisible, others)
	bestBends, bestLength := isoSimpleMeasure(bestVisible)
	best := original
	var worldOthers [][][2]float64
	for _, line := range others {
		var points [][2]float64
		for _, p := range line {
			x, y := geometry.IsoUnproject(p[0]-tx, p[1]-ty, z)
			points = append(points, [2]float64{x, y})
		}
		worldOthers = append(worldOthers, points)
	}
	centers := func(p scene.PartInfo) [3]float64 { return [3]float64{p.OffWX + p.W/2, p.OffWY + p.D/2, p.OffWZ} }
	sc, tc := centers(a), centers(b)
	directions := [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for _, margin := range []float64{32, 64, 112} {
		for _, sd := range directions {
			for _, td := range directions {
				sx, sy := sc[0]+sd[0]*(a.W/2+margin), sc[1]+sd[1]*(a.D/2+margin)
				ex, ey := tc[0]+td[0]*(b.W/2+margin), tc[1]+td[1]*(b.D/2+margin)
				middle := routeWithClearance(RouterAnchor{ID: c.From, X: sx, Y: sy, DX: sd[0], DY: sd[1], Z: z}, RouterAnchor{ID: c.To, X: ex, Y: ey, DX: td[0], DY: td[1], Z: z}, obstacles, worldOthers, true)
				if len(middle) < 2 {
					continue
				}
				world := [][3]float64{sc, {sx, sy, sc[2]}, {sx, sy, z}}
				for _, p := range middle {
					world = append(world, [3]float64{p[0], p[1], z})
				}
				world = append(world, [3]float64{ex, ey, z}, [3]float64{ex, ey, tc[2]}, tc)
				var compact [][3]float64
				for _, p := range world {
					if len(compact) == 0 || p != compact[len(compact)-1] {
						compact = append(compact, p)
					}
				}
				world = compact
				var points, xy [][2]float64
				for _, p := range world {
					x, y := geometry.ProjectIso(p[0], p[1], p[2])
					points = append(points, [2]float64{x + tx, y + ty})
					xy = append(xy, [2]float64{p[0], p[1]})
				}
				visible := clip(append([][2]float64(nil), points...))
				if len(visible) < 2 {
					continue
				}
				h := hidden(visible)
				crowding := isoSimpleCrowding(visible, others)
				bends, length := isoSimpleMeasure(visible)
				if h > bestHidden+.01 || h >= bestHidden-.01 && (crowding > bestCost+.01 || crowding >= bestCost-.01 && (bends > bestBends || bends == bestBends && length >= bestLength)) {
					continue
				}
				best = IsoPath{Points: points, RouteScreen: points, RouteWorld: xy}
				if collect {
					best.World3D = world
				}
				bestHidden, bestCost, bestBends, bestLength = h, crowding, bends, length
				if h < .01 && crowding < .01 && bends <= 6 {
					return best
				}
			}
		}
	}
	return best
}
