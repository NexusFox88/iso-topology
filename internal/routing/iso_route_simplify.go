package routing

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// simplifyAutomaticIso jointly chooses automatic docking and a short orthogonal
// path. Candidates are checked in the final projected body geometry, rather
// than assuming that a clear world footprint implies a visible screen stroke.
// Authored anchors and height transitions retain the original route contract.
func (r *IsoRouter) simplifyAutomaticIso(ci int, c *model.Connector, original IsoPath, collect bool) IsoPath {
	if (c.Routing != "orthogonal" && c.Routing != "orthogonal2") || strings.Contains(c.From, ".") || strings.Contains(c.To, ".") || c.Bend != nil || c.Elbow != "" || len(c.Waypoints) > 0 || len(c.Waypoints3D) > 0 {
		return original
	}
	a, okA := r.Anchors.ByID[c.From]
	b, okB := r.Anchors.ByID[c.To]
	if !okA || !okB || a.IsSubstrate || b.IsSubstrate || c.From == c.To {
		return original
	}
	if math.Abs(a.OffWZ-b.OffWZ) > .01 {
		if !r.grouped {
			return original
		}
		return r.simplifyTieredIso(ci, c, original, a, b, collect)
	}
	tx, ty, z := r.Anchors.Tx, r.Anchors.Ty, a.OffWZ

	source, target := PartBodyRegion(a, tx, ty), PartBodyRegion(b, tx, ty)
	if len(source) == 0 || len(target) == 0 {
		return original
	}
	project := func(p [2]float64) [2]float64 {
		x, y := geometry.ProjectIso(p[0], p[1], z)
		return [2]float64{x + tx, y + ty}
	}
	center := func(region geometry.ScreenRegion) [2]float64 {
		bounds := geometry.RegionBounds(region)
		x, y := geometry.IsoUnproject((bounds.X0+bounds.X1)/2-tx, (bounds.Y0+bounds.Y1)/2-ty, z)
		return [2]float64{x, y}
	}
	sc, tc := center(source), center(target)
	width := 2.0
	if c.Stroke != nil && c.Stroke.Width != nil {
		width = math.Max(width, *c.Stroke.Width)
	}
	var paint []ConnectorPaintPart
	// Stable reduction; coverage uses polygon intervals, not sample points.
	for _, p := range r.Anchors.ByID {
		if !p.IsSubstrate {
			region := PartBodyRegion(p, tx, ty)
			if p.Id != c.From && p.Id != c.To {
				for i, poly := range region {
					region[i] = planCrowdingEnvelope(poly, width/2+1)
				}
			}
			paint = append(paint, ConnectorPaintPart{Id: p.Id, Region: region})
		}
	}
	coverageParts := prepareCoverage(paint)
	var captionPaint []ConnectorPaintPart
	for i, region := range r.captionRegions {
		expanded := make(geometry.ScreenRegion, len(region))
		for j, poly := range region {
			expanded[j] = planCrowdingEnvelope(poly, width/2+2)
		}
		captionPaint = append(captionPaint, ConnectorPaintPart{Id: fmt.Sprintf("caption:%d", i), Region: expanded})
	}
	captionParts := prepareCoverage(captionPaint)
	captionCost := func(points [][2]float64) float64 {
		cost := 0.0
		for _, span := range observePreparedCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, captionParts).Spans {
			if len(span.OpaqueParts) > 0 {
				a, b := points[span.Segment], points[span.Segment+1]
				cost += math.Hypot(b[0]-a[0], b[1]-a[1]) * (span.T1 - span.T0)
			}
		}
		return cost
	}
	clip := func(points [][2]float64) [][2]float64 {
		points = ClipRouteEndRegion(points, target, 2)
		return ClipRouteStartRegion(points, source, 1)
	}
	clear := func(points [][2]float64) bool {
		if len(points) < 2 {
			return false
		}
		coverage := observePreparedCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, coverageParts)
		for _, s := range coverage.Spans {
			if len(s.OpaqueParts) > 0 && s.T1-s.T0 > 1e-5 {
				return false
			}
		}
		return true
	}
	bestVisible := clip(append([][2]float64(nil), original.Points...))
	best := original
	bestClear := clear(bestVisible)
	initialClear := bestClear
	if c.Routing == "orthogonal2" && initialClear {
		return original
	}
	preferCrowding := r.grouped || ci < len(r.reciprocal) && r.reciprocal[ci]
	bestCaption := captionCost(bestVisible)
	bestBends, bestLength := isoSimpleMeasure(bestVisible)
	others := append([][][2]float64(nil), r.placedVisible...)
	others = append(others, r.referenceVisible[min(ci+1, len(r.referenceVisible)):]...)
	_, crosses := isoSimpleCrowdingDetails(bestVisible, r.placedVisible)
	preferCrowding = preferCrowding || crosses
	baseCrowding := make([]float64, len(others))
	bestCrowding := 0.0
	initialLength := bestLength
	initialBends := bestBends
	initialTunnels := RouteTunnels(original.RouteWorld, c.From, c.To, z, r.obstacles)

	for i, route := range others {
		baseCrowding[i] = isoSimpleCrowding(bestVisible, [][][2]float64{route})
		bestCrowding += baseCrowding[i]
	}
	consider := func(world [][2]float64) {
		world = isoSimpleCompact(world)
		if len(world) < 2 || !source.ContainsEndpoint(project(world[0])) || !target.ContainsEndpoint(project(world[len(world)-1])) {
			return
		}
		if r.grouped && RouteTunnels(world, c.From, c.To, z, r.obstacles) > initialTunnels {
			return
		}
		screen := make([][2]float64, len(world))
		for i, p := range world {
			screen[i] = project(p)
		}
		visible := clip(screen)
		bends, length := isoSimpleMeasure(visible)
		if length < 8 {
			return
		}
		if !clear(visible) {
			return
		}
		crowding := 0.0
		for i, route := range others {
			cost := isoSimpleCrowding(visible, [][][2]float64{route})
			if (!r.grouped || initialClear || i < len(r.placedVisible)) && cost > baseCrowding[i]+.01 {
				return
			}
			crowding += cost
		}
		caption := captionCost(visible)
		if bestClear {
			if caption > bestCaption+.01 || preferCrowding && crowding > bestCrowding+.01 {
				return
			}
			if caption >= bestCaption-.01 && (!preferCrowding || crowding >= bestCrowding-.01) {
				if bends > bestBends || bends == bestBends && length >= bestLength-4 {
					return
				}
			} else if bends > max(6, initialBends+2) || length > initialLength*2+128 {
				return
			}
		}
		// A tiny segment under an arrow is not an improvement over a longer route.
		segments := []int{1, len(visible) - 1}
		if !r.grouped {
			segments = nil
			for i := 1; i < len(visible); i++ {
				segments = append(segments, i)
			}
		}
		for _, i := range segments {
			if math.Hypot(visible[i][0]-visible[i-1][0], visible[i][1]-visible[i-1][1]) < 8 {
				return
			}
		}
		best = IsoPath{Points: screen, RouteScreen: screen, RouteWorld: world}
		if collect {
			for _, p := range world {
				best.World3D = append(best.World3D, [3]float64{p[0], p[1], z})
			}
		}
		bestBends, bestLength, bestClear = bends, length, true
		bestCrowding = crowding
		bestCaption = caption
	}
	// Shared-axis corridors provide straight routes even when face centres differ.
	for axis := 0; axis < 2; axis++ {
		for _, t := range []float64{.5, 0, 1, .25, .75} {
			s, e := sc, tc
			v := sc[axis] + t*(tc[axis]-sc[axis])
			s[axis], e[axis] = v, v
			consider([][2]float64{s, e})
		}
	}
	// Move automatic docking within each body's silhouette. The small fixed
	// candidate set is independent of image resolution and graph size.
	offsets := [][2]float64{{0, 0}, {-.2, 0}, {.2, 0}, {0, -.2}, {0, .2}}
	for _, so := range offsets {
		for _, to := range offsets {
			s := [2]float64{sc[0] + so[0]*a.W, sc[1] + so[1]*a.D}
			e := [2]float64{tc[0] + to[0]*b.W, tc[1] + to[1]*b.D}
			consider([][2]float64{s, {e[0], s[1]}, e})
			consider([][2]float64{s, {s[0], e[1]}, e})
		}
	}

	// A route that crosses a body needs an escape lane before it needs fewer
	// bends. Offer bounded two-bend detours along actual obstacle margins.
	// A bounded detour can also remove a crossing; bend minimization must not
	// trap an otherwise clear route in an avoidable intersection.
	if !initialClear || preferCrowding && (!bestClear || bestCrowding > .01 || bestCaption > .01) {
		ids := make([]string, 0, len(r.Anchors.ByID))
		for id := range r.Anchors.ByID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			p := r.Anchors.ByID[id]
			if p.IsSubstrate || id == c.From || id == c.To {
				continue
			}
			for _, x := range []float64{p.OffWX - 24, p.OffWX + p.W + 24} {
				consider([][2]float64{sc, {x, sc[1]}, {x, tc[1]}, tc})
			}
			for _, y := range []float64{p.OffWY - 24, p.OffWY + p.D + 24} {
				consider([][2]float64{sc, {sc[0], y}, {tc[0], y}, tc})
			}
		}
	}
	// Search the remaining orthogonal corridor only when the bounded short
	// alternatives leave a real obstruction or conflict. Projected envelopes
	// account for tall bodies rather than relying on ground footprints alone.
	if (preferCrowding || c.Routing == "orthogonal2") && (!bestClear || bestCrowding > .01 || bestCaption > .01) {
		var obstacles []geometry.PlanRect
		ids := make([]string, 0, len(r.Anchors.ByID))
		for id := range r.Anchors.ByID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			p := r.Anchors.ByID[id]
			if p.IsSubstrate || id == c.From || id == c.To {
				continue
			}
			x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, poly := range PartBodyRegion(p, tx, ty) {
				for _, v := range poly {
					x, y := geometry.IsoUnproject(v[0]-tx, v[1]-ty, z)
					x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
				}
			}
			if !math.IsInf(x0, 1) {
				obstacles = append(obstacles, geometry.PlanRect{Id: id, X: x0, Y: y0, Z: z, W: x1 - x0, D: y1 - y0, H: geometry.PlanThinH + 1})
			}
		}
		for i, region := range r.captionRegions {
			x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, poly := range region {
				for _, v := range poly {
					x, y := geometry.IsoUnproject(v[0]-tx, v[1]-ty, z)
					x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
				}
			}
			if !math.IsInf(x0, 1) {
				obstacles = append(obstacles, geometry.PlanRect{Id: fmt.Sprintf("caption:%d", i), X: x0 - 6, Y: y0 - 6, Z: z, W: x1 - x0 + 12, D: y1 - y0 + 12, H: geometry.PlanThinH + 1})
			}
		}
		worldOthers := make([][][2]float64, 0, len(others))
		for _, line := range others {
			var w [][2]float64
			for _, p := range line {
				x, y := geometry.IsoUnproject(p[0]-tx, p[1]-ty, z)
				w = append(w, [2]float64{x, y})
			}
			worldOthers = append(worldOthers, w)
		}

		dx, dy := 1., 1.
		if tc[0] < sc[0] {
			dx = -1
		}
		if tc[1] < sc[1] {
			dy = -1
		}
		for _, sd := range [][2]float64{{dx, 0}, {0, dy}} {
			for _, td := range [][2]float64{{-dx, 0}, {0, -dy}} {
				consider(routeWithClearance(RouterAnchor{ID: c.From, X: sc[0], Y: sc[1], DX: sd[0], DY: sd[1], Z: z}, RouterAnchor{ID: c.To, X: tc[0], Y: tc[1], DX: td[0], DY: td[1], Z: z}, obstacles, worldOthers, true))
			}
		}
	}
	return best
}

func isoSimpleCompact(points [][2]float64) [][2]float64 {
	out := make([][2]float64, 0, len(points))
	for _, p := range points {
		if len(out) > 0 && math.Hypot(p[0]-out[len(out)-1][0], p[1]-out[len(out)-1][1]) < .01 {
			continue
		}
		for len(out) >= 2 {
			a, b := out[len(out)-2], out[len(out)-1]
			u, v := [2]float64{b[0] - a[0], b[1] - a[1]}, [2]float64{p[0] - b[0], p[1] - b[1]}
			if math.Abs(u[0]*v[1]-u[1]*v[0]) > .01 || u[0]*v[0]+u[1]*v[1] < 0 {
				break
			}
			out = out[:len(out)-1]
		}
		out = append(out, p)
	}
	return out
}
func isoSimpleMeasure(points [][2]float64) (int, float64) {
	points = isoSimpleCompact(points)
	length := 0.0
	for i := 1; i < len(points); i++ {
		length += math.Hypot(points[i][0]-points[i-1][0], points[i][1]-points[i-1][1])
	}
	return max(0, len(points)-2), length
}

// Penalize transverse crossings and long near-parallel overlap, including the
// close lanes that can make two distinct relationships look like one wire.
func isoSimpleCrowding(points [][2]float64, placed [][][2]float64) float64 {
	cost, _ := isoSimpleCrowdingDetails(points, placed)
	return cost
}

func isoSimpleCrowdingDetails(points [][2]float64, placed [][][2]float64) (float64, bool) {
	cost := 0.0
	crosses := false
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		if length < .01 {
			continue
		}
		for _, route := range placed {
			for j := 1; j < len(route); j++ {
				c, d := route[j-1], route[j]
				ex, ey := d[0]-c[0], d[1]-c[1]
				other := math.Hypot(ex, ey)
				if other < .01 {
					continue
				}
				den := dx*ey - dy*ex
				if math.Abs(den) > .01 {
					t := ((c[0]-a[0])*ey - (c[1]-a[1])*ex) / den
					u := ((c[0]-a[0])*dy - (c[1]-a[1])*dx) / den
					if t > .01 && t < .99 && u > .01 && u < .99 {
						cost += 100
						crosses = true
					}
				}
				if math.Abs(dx*ex+dy*ey)/(length*other) > .98 && math.Abs((c[0]-a[0])*dy-(c[1]-a[1])*dx)/length < 10 {
					p, q := ((c[0]-a[0])*dx+(c[1]-a[1])*dy)/length, ((d[0]-a[0])*dx+(d[1]-a[1])*dy)/length
					overlap := math.Min(length, math.Max(p, q)) - math.Max(0, math.Min(p, q))
					if overlap > 12 {
						cost += overlap
					}
				}
			}
		}
	}
	return cost, crosses
}

// Curve control polygons are not their visible strokes. Use a fine bounded
// flattening for crowding comparisons with mixed straight/curved diagrams.
func isoVisiblePolyline(points [][2]float64, curved bool) [][2]float64 {
	if curved && len(points) == 3 {
		q := geometry.Quadratic{points[0], points[1], points[2]}
		samples := q.Samples(.1)
		out := make([][2]float64, len(samples))
		for i, s := range samples {
			out[i] = s.P
		}
		return out
	}
	return append([][2]float64(nil), points...)
}
