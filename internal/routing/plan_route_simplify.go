package routing

import (
	"math"
	"slices"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// SimplifyPlanRoutes removes needless elbows after clearance and text repair.
// A simpler route must preserve the already accepted whole-scene content.
// Explicitly authored ports, elbows, bends and waypoints are never moved.
func SimplifyPlanRoutes(rects []geometry.PlanRect, edges []scene.PlanEdge, content *PlanContentLayout, ox, oy float64) ([]scene.PlanEdge, *PlanContentLayout) {
	out := append([]scene.PlanEdge(nil), edges...)
	budget, probes := 32, 2048
	for pass := 0; pass < 3; pass++ {
		changed := false
		for i, e := range out {
			if !planRouteAutomatic(e) || IsFixedPortRef(e.C.From) || IsFixedPortRef(e.C.To) {
				continue
			}
			candidates := planSimpleRouteCandidates(e, out)
			sort.SliceStable(candidates, func(a, b int) bool { return planSimpleLess(e, candidates[a], candidates[b]) })
			for _, pts := range candidates {
				if !planSimpleLess(e, pts, e.Pts) {
					continue
				}
				if !PlanAttachmentsValid(pts, e.From, e.To) {
					continue
				}
				candidate := e
				candidate.Pts = pts
				if probes == 0 {
					return out, content
				}
				probes--
				if !PlanRouteSurfaceClear(candidate, rects, out, ox, oy) || !PlanRouteLaneBordersClear(candidate, rects, ox, oy) {
					continue
				}
				if budget == 0 {
					return out, content
				}
				budget--
				if content == nil {
					v := ResolvePlanContent(rects, out, ox, oy, true)
					content = &v
				}
				before, _ := PlanRouteContentDefects(*content)
				trial := append([]scene.PlanEdge(nil), out...)
				trial[i] = candidate
				after := ResolvePlanContent(rects, trial, ox, oy, true)
				defects, _ := PlanRouteContentDefects(after)
				if !defects.NoWorseThan(before) || !planRoutePreservesClear(*content, after, e.Ci) {
					continue
				}
				candidate.Refined = true
				if !e.Refined {
					candidate.FramePts = e.Pts
				}
				out[i], content = candidate, &after
				changed = true
				break
			}
		}
		if !changed {
			break
		}
	}
	return out, content
}

// Automatic plan endpoints may slide along a face. Requiring both endpoints
// to be face midpoints turns harmless size/position differences into two
// elbows. Try a shared straight corridor and adjacent-face L routes first;
// the same attachment and obstacle scoring still decides whether they are safe.
// Keep these candidates out of the isometric/world routing fallback, whose
// ports have already been selected in three dimensions.
func planSimpleRouteCandidates(e scene.PlanEdge, edges []scene.PlanEdge) [][][2]float64 {
	fr, to := e.From, e.To
	const inset = 12.0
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
	var out [][][2]float64
	// Keep the arrow away from rounded corners. Tiny faces use their middle
	// half rather than losing all possible ports to the normal inset.
	fx, tx := math.Min(inset, fr.W/4), math.Min(inset, to.W/4)
	fy, ty := math.Min(inset, fr.D/4), math.Min(inset, to.D/4)
	if lo, hi := math.Max(fr.Y+fy, to.Y+ty), math.Min(fr.Y+fr.D-fy, to.Y+to.D-ty); lo <= hi {
		y := math.Max(lo, math.Min(hi, (fcy+tcy)/2))
		for _, channel := range []float64{y, lo, hi} {
			out = append(out, [][2]float64{{sx, channel}, {ex, channel}})
		}
	}
	if lo, hi := math.Max(fr.X+fx, to.X+tx), math.Min(fr.X+fr.W-fx, to.X+to.W-tx); lo <= hi {
		x := math.Max(lo, math.Min(hi, (fcx+tcx)/2))
		for _, channel := range []float64{x, lo, hi} {
			out = append(out, [][2]float64{{channel, sy}, {channel, ey}})
		}
	}
	for _, y := range planSimpleFaceSlots(fr, 0, e, edges) {
		for _, x := range planSimpleFaceSlots(to, 1, e, edges) {
			out = append(out, [][2]float64{{sx, y}, {x, y}, {x, ey}})
		}
	}
	for _, x := range planSimpleFaceSlots(fr, 1, e, edges) {
		for _, y := range planSimpleFaceSlots(to, 0, e, edges) {
			out = append(out, [][2]float64{{x, sy}, {x, y}, {ex, y}})
		}
	}

	return out
}

// Spread candidates across the entire available face, not just a cluster next
// to its center. Arrow footprints need more separation than stroke widths.
func planSimpleFaceSlots(r geometry.PlanRect, axis int, e scene.PlanEdge, edges []scene.PlanEdge) []float64 {
	lo, hi := r.Y, r.Y+r.D
	if axis == 1 {
		lo, hi = r.X, r.X+r.W
	}
	inset := math.Min(12, (hi-lo)/4)
	lo, hi = lo+inset, hi-inset
	out := []float64{(lo + hi) / 2, lo, hi, (3*lo + hi) / 4, (lo + 3*hi) / 4}
	for _, other := range edges {
		if other.Ci == e.Ci || len(other.Pts) < 2 {
			continue
		}
		gap := math.Max(planRouteLead(e.C), planRouteLead(other.C)) * 2
		for end, owner := range []string{other.From.Id, other.To.Id} {
			if owner != r.Id {
				continue
			}
			v := other.Pts[end*(len(other.Pts)-1)][1-axis]
			for _, x := range []float64{v - gap, v + gap} {
				if x >= lo && x <= hi && len(out) < 9 && !slices.Contains(out, x) {
					out = append(out, x)
				}
			}
		}
	}
	return out
}

func planSimpleLess(e scene.PlanEdge, a, b [][2]float64) bool {
	ba, bb := geometry.PlanBends(a), geometry.PlanBends(b)
	if ba != bb {
		return ba < bb
	}
	la, lb := geometry.PlanLen(a), geometry.PlanLen(b)
	if math.Abs(la-lb) > .01 {
		return la < lb
	}
	// Equal-length straight lanes should settle toward face centers once other
	// routes have moved, instead of retaining an arbitrary near-corner dock.
	offset := func(p [][2]float64) float64 {
		total := 0.0
		for i, r := range []geometry.PlanRect{e.From, e.To} {
			v := p[i*(len(p)-1)]
			if math.Abs(v[0]-r.X) < .01 || math.Abs(v[0]-r.X-r.W) < .01 {
				total += math.Abs(v[1] - r.Y - r.D/2)
			} else {
				total += math.Abs(v[0] - r.X - r.W/2)
			}
		}
		return total
	}
	return offset(a) < offset(b)-.01
}
