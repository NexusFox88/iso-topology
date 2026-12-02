package routing

import (
	"math"
	"slices"
	"sort"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/style"
)

// Run only after the existing title/route search. Successful arrangements keep
// their routes; a still-blocked title can use the free lanes beside other
// Strokes and unused positions on an automatic endpoint's face. No shared-node
// exemption is needed: each accepted route clears every other stroke/arrow.
func refinePlanRouteLanes(rects []geometry.PlanRect, edges []scene.PlanEdge, before PlanContentLayout, ox, oy float64) ([]scene.PlanEdge, *PlanContentLayout) {
	if len(edges) < 2 {
		return edges, &before
	}
	// These are whole-scene budgets, independent of the original search. Cheap
	// geometric rejects must not consume the expensive content-layout budget.
	probes, layouts := 128, 8
	for i, e := range edges {
		if probes == 0 || layouts == 0 {
			break
		}
		if !planRouteAutomatic(e) || IsFixedPortRef(e.C.From) || IsFixedPortRef(e.C.To) || !planRouteBlocksTitle(before, e.Ci) {
			continue
		}
		oldDefects, blocked := PlanRouteContentDefects(before)
		oldContacts := PlanRouteTitleContacts(before, e.Ci)
		for _, pts := range planRouteLaneCandidates(e, edges, rects, before, ox, oy) {
			if probes == 0 || layouts == 0 {
				break
			}
			probes--
			if slices.Equal(pts, e.Pts) || !PlanAttachmentsValid(pts, e.From, e.To) {
				continue
			}
			cand := e
			cand.Pts, cand.Refined = pts, true
			if !e.Refined {
				cand.FramePts = e.Pts
			}
			if !PlanRouteSurfaceClear(cand, rects, edges, ox, oy) || !PlanRouteLaneBordersClear(cand, rects, ox, oy) {
				continue
			}
			layouts--
			trial := slices.Clone(edges)
			trial[i] = cand
			after := ResolvePlanContent(rects, trial, ox, oy, true)
			defects, count := PlanRouteContentDefects(after)
			if count <= blocked && PlanRouteTitleContacts(after, e.Ci) < oldContacts && defects.NoWorseThan(oldDefects) && planRoutePreservesClear(before, after, e.Ci) {
				edges, before = trial, after
				break // candidates are ordered by bends, length, then port motion
			}
		}
	}
	return edges, &before
}

// Crossing an enclosure boundary is meaningful; running alongside its outline
// without a reading gap looks like a merged/broken border. The existing body
// guard deliberately allows enclosure crossings, so check parallel runs here.
func PlanRouteLaneBordersClear(e scene.PlanEdge, rects []geometry.PlanRect, ox, oy float64) bool {
	points := PlanRouteScreenPoints(e, ox, oy)
	arrow, hasArrow := planRouteArrow(e, points)
	for _, r := range rects {
		if !r.Container || r.Id == e.From.Id || r.Id == e.To.Id {
			continue
		}
		x, y := geometry.SvgCoord(r.X+ox), geometry.SvgCoord(r.Y+oy)
		w, h := geometry.SvgCoord(r.W), geometry.SvgCoord(r.D)
		corners := [][2]float64{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x, y}}
		borders := ConnectorTextStrokes(-1, corners, false, style.PlanLineW(r))
		for _, border := range borders {
			if hasArrow && ConnectorTextStrokeShortfall(arrow, border) > 0 {
				return false
			}
			for _, s := range ConnectorTextStrokes(e.Ci, points, false, PlanRouteWidth(e.C)) {
				if (s.A[0] == s.B[0]) == (border.A[0] == border.B[0]) && ConnectorTextStrokeShortfall(planStrokeBox(s), border) > 0 {
					return false
				}
			}
		}
	}
	return true
}

// Two edges can obstruct the same title. Removing either obstruction is real
// progress even while the other keeps the title blocked. Require an eliminated
// (title, edge, primitive-kind) contact, not an aggregate score improvement.
func PlanRouteTitleContacts(content PlanContentLayout, edge int) int {
	count := 0
	for _, text := range content.Texts {
		if p := text.Record.Placement; p != nil {
			for _, c := range p.Conflicts {
				if (c.Kind == "route" || c.Kind == "arrow") && c.ConnectorIndex != nil && *c.ConnectorIndex == edge {
					count++
				}
			}
		}
	}
	return count
}

func planRouteLaneCandidates(e scene.PlanEdge, edges []scene.PlanEdge, rects []geometry.PlanRect, content PlanContentLayout, ox, oy float64) [][][2]float64 {
	const maxHints = 32
	var hints [2][]float64
	add := func(axis int, v float64) {
		if len(hints[axis]) < maxHints && !slices.Contains(hints[axis], v) {
			hints[axis] = append(hints[axis], v)
		}
	}
	gap := PlanRouteWidth(e.C)/2 + 6.2
	lead := math.Max(12, planRouteLead(e.C))
	for axis := range hints {
		for _, r := range []geometry.PlanRect{e.From, e.To} {
			lo, hi := r.X, r.X+r.W
			if axis == 1 {
				lo, hi = r.Y, r.Y+r.D
			}
			add(axis, lo-lead)
			add(axis, hi+lead)
		}
	}
	// Actual stroke envelopes supply lanes missed by node-only routing. Include
	// both sides, regardless of ownership: nearby edges can have distinct ends.
	for _, other := range edges {
		if other.Ci == e.Ci {
			continue
		}
		clearance := gap + PlanRouteWidth(other.C)/2
		for _, p := range other.Pts {
			for axis := range hints {
				add(axis, p[axis]-clearance)
				add(axis, p[axis]+clearance)
			}
		}
	}
	for _, t := range content.Texts {
		if p := t.Record.Placement; p == nil || p.Status != "blocked" {
			continue
		}
		for _, b := range t.InkRects() {
			add(0, b.X0-ox-gap)
			add(0, b.X1-ox+gap)
			add(1, b.Y0-oy-gap)
			add(1, b.Y1-oy+gap)
		}
	}
	for _, r := range rects {
		add(0, r.X-gap-1)
		add(0, r.X+r.W+gap+1)
		add(1, r.Y-gap-1)
		add(1, r.Y+r.D+gap+1)
	}
	var out [][][2]float64
	for axis, channels := range hints {
		aSlots := planRouteFaceSlots(e.From, axis, e, edges)
		bSlots := planRouteFaceSlots(e.To, axis, e, edges)
		face := func(r geometry.PlanRect, channel float64) (float64, bool) {
			lo, hi := r.X, r.X+r.W
			if axis == 1 {
				lo, hi = r.Y, r.Y+r.D
			}
			if channel <= lo-lead {
				return lo, true
			}
			return hi, channel >= hi+lead
		}
		for _, channel := range channels {
			fa, okA := face(e.From, channel)
			fb, okB := face(e.To, channel)
			if !okA || !okB {
				continue
			}
			for _, sa := range aSlots {
				for _, sb := range bSlots {
					a, b := [2]float64{}, [2]float64{}
					a[axis], a[1-axis], b[axis], b[1-axis] = fa, sa, fb, sb
					p, q := a, b
					p[axis], q[axis] = channel, channel
					// Equal transverse positions would double back along one line.
					if p == q {
						continue
					}
					out = append(out, [][2]float64{a, p, q, b})
				}
			}
		}
	}
	motion := func(p [][2]float64) float64 {
		a, b := e.Pts[0], e.Pts[len(e.Pts)-1]
		return math.Hypot(p[0][0]-a[0], p[0][1]-a[1]) + math.Hypot(p[3][0]-b[0], p[3][1]-b[1])
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := geometry.PlanLen(out[i]), geometry.PlanLen(out[j])
		return a < b || a == b && motion(out[i]) < motion(out[j])
	})
	return out
}

// Slots stay away from rounded corners. Positions adjacent to occupied docks
// use the complete casing widths plus a reading gap; final geometry is still
// checked against every stroke and arrow, including shared-endpoint edges.
func planRouteFaceSlots(r geometry.PlanRect, axis int, e scene.PlanEdge, edges []scene.PlanEdge) []float64 {
	lo, hi := r.Y, r.Y+r.D
	if axis == 1 {
		lo, hi = r.X, r.X+r.W
	}
	center := (lo + hi) / 2
	inset := 6 + PlanRouteWidth(e.C)/2
	lo, hi = lo+inset, hi-inset
	if lo > hi {
		return nil // not enough straight contour to dock safely
	}
	out := []float64{center}
	add := func(v float64) {
		if len(out) < 5 && v >= lo && v <= hi && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	for _, other := range edges {
		if other.Ci == e.Ci || len(other.Pts) < 2 {
			continue
		}
		gap := (PlanRouteWidth(e.C)+PlanRouteWidth(other.C))/2 + 6.2
		for end, owner := range []string{other.From.Id, other.To.Id} {
			if owner == r.Id {
				p := other.Pts[end*(len(other.Pts)-1)][1-axis]
				add(p - gap)
				add(p + gap)
			}
		}
	}
	add(lo)
	add(hi)
	return out
}
