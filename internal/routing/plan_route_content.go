package routing

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// Author-authored bends, waypoints, straight lines and legacy anchors are not
// routing hints. A fixed contour port is supported without moving either end.
func planRouteAutomatic(e scene.PlanEdge) bool {
	c := e.C
	if c == nil || e.From.Id == e.To.Id || c.Bend != nil || c.Elbow != "" || len(c.Waypoints) > 0 || len(c.Waypoints3D) > 0 {
		return false
	}
	if c.Routing != "" && c.Routing != "orthogonal" && c.Routing != "orthogonal2" {
		return false
	}
	for _, ref := range []string{c.From, c.To} {
		if strings.Contains(ref, ".") && !IsFixedPortRef(ref) {
			return false
		}
	}
	return true
}

// Title translation is cheaper and preserves every existing route. Only its
// Unresolved route/arrow conflicts trigger this second, bounded search. Every
// candidate is checked as a complete content arrangement before submission.
func RefinePlanRoutes(rects []geometry.PlanRect, edges []scene.PlanEdge, canvas *model.Canvas) []scene.PlanEdge {
	return RefinePlanRoutesWithBudget(rects, edges, canvas, 32)
}

func RefinePlanRoutesWithBudget(rects []geometry.PlanRect, edges []scene.PlanEdge, canvas *model.Canvas, budget int) []scene.PlanEdge {
	ox, oy, _, _ := PlanFrame(rects, edges, canvas)
	edges, _ = RefinePlanRoutesContent(rects, edges, ox, oy, budget)
	return edges
}

// The accepted whole-scene content is already the final layout. Return it to
// consumers rather than discarding it and shaping/searching everything again.
// A nil content means no observation was needed, not an empty text layer.
func RefinePlanRoutesContent(rects []geometry.PlanRect, edges []scene.PlanEdge, ox, oy float64, budget int) ([]scene.PlanEdge, *PlanContentLayout) {
	if budget <= 0 || len(rects) == 0 || len(edges) == 0 {
		return edges, nil
	}
	known, automatic := false, false
	for _, r := range rects {
		known = known || r.Family != "" && r.Label != ""
	}
	for _, e := range edges {
		automatic = automatic || planRouteAutomatic(e)
	}
	if !known || !automatic {
		return edges, nil
	}
	before := ResolvePlanContent(rects, edges, ox, oy, true)
	for i, r := range rects {
		if r.Label != "" && before.Texts[i].Font == nil {
			return edges, &before // unknown ink cannot certify another route's safety
		}
	}
	if len(before.Pills) > 0 {
		return edges, &before
	}
	out := slices.Clone(edges)
	for i, e := range out {
		if budget <= 0 {
			break
		}
		if !planRouteAutomatic(e) || !planRouteBlocksTitle(before, e.Ci) {
			continue
		}
		oldDefects, blocked := PlanRouteContentDefects(before)
		best, bestContent, bestBlocked := e, before, blocked
		bestCost := math.Inf(1)
		for _, pts := range planContentRouteCandidates(e, rects, before, ox, oy) {
			if budget <= 0 {
				break
			}
			budget--
			if slices.Equal(pts, e.Pts) || !PlanAttachmentsValid(pts, e.From, e.To) {
				continue
			}
			cand := e
			cand.Pts, cand.Refined = pts, true
			cand.FramePts = e.Pts
			if !PlanRouteSurfaceClear(cand, rects, out, ox, oy) {
				continue
			}
			trial := slices.Clone(out)
			trial[i] = cand
			after := ResolvePlanContent(rects, trial, ox, oy, true)
			defects, count := PlanRouteContentDefects(after)
			if count >= blocked || !defects.NoWorseThan(oldDefects) || !planRoutePreservesClear(before, after, e.Ci) {
				continue
			}
			cost := float64(geometry.PlanBends(pts))*1000 + geometry.PlanLen(pts)
			if count < bestBlocked || count == bestBlocked && cost < bestCost {
				best, bestContent, bestBlocked, bestCost = cand, after, count, cost
			}
		}
		if best.Refined {
			out[i], before = best, bestContent
		}
	}
	return refinePlanRouteLanes(rects, out, before, ox, oy)
}

func planRouteBlocksTitle(content PlanContentLayout, edge int) bool {
	for _, t := range content.Texts {
		if p := t.Record.Placement; p != nil && p.Status == "blocked" {
			for _, c := range p.Conflicts {
				if (c.Kind == "route" || c.Kind == "arrow") && c.ConnectorIndex != nil && *c.ConnectorIndex == edge {
					return true
				}
			}
		}
	}
	return false
}

// Reuse the final label observer without formatting SVG or re-entering a
// scene renderer (which would recursively call this router).
func PlanRouteContentDefects(content PlanContentLayout) (quality.VisualDefects, int) {
	d := quality.VisualDefects{}
	AddPlanTitlePlacementDefects(d, content.Texts)
	blocked := 0
	for _, t := range content.Texts {
		if p := t.Record.Placement; p != nil && p.Status == "blocked" {
			blocked++
		}
	}
	var records []ConnectorLabelRecord
	for i, req := range content.Requests {
		p := content.Placements[i]
		state := "clear-within-scope"
		if !p.Clear {
			state = "blocked"
			d[quality.VisualDefect{Kind: "connector-label-blocked", Edge: req.Index}] = 1
		}
		records = append(records, ConnectorLabelRecord{req.Index, ConnectorLabel{
			Rect:       [4]float64{p.Box.X0, p.Box.Y0, p.Box.X1 - p.Box.X0, p.Box.Y1 - p.Box.Y0},
			Typography: &ConnectorTypography{Placement: state},
		}})
	}
	ObserveConnectorTextConflicts(records, slices.Clone(content.Targets), content.Strokes)
	AddConnectorTextConflictDefects(d, records)
	return d, blocked
}

func planRoutePreservesClear(before, after PlanContentLayout, changedEdge int) bool {
	for i, t := range before.Texts {
		if p := t.Record.Placement; p != nil && p.Status == "clear-within-scope" {
			u := after.Texts[i]
			if len(t.Record.Lines) != len(u.Record.Lines) {
				return false
			}
			for j, l := range t.Record.Lines {
				m := u.Record.Lines[j]
				if l.Text != m.Text || l.X != m.X || l.Baseline != m.Baseline {
					return false
				}
			}
		}
	}
	for i, p := range before.Placements {
		q := after.Placements[i]
		if p.Clear && (!q.Clear || before.Requests[i].Index != changedEdge && p.Box != q.Box) {
			return false
		}
	}
	return true
}

func PlanRouteWidth(c *model.Connector) float64 {
	_, _, w, dash := style.PlanEdgeStyle(c)
	if dash == "" {
		w += 3
	}
	return geometry.SvgCoord(w)
}

// The marker's rear is 8.5 viewBox units behind its reference point, scaled
// by markerHeight/viewBoxHeight and the serialized stroke width. Keep it off
// the preceding elbow, including casing and a six-unit reading gap.
func planRouteLead(c *model.Connector) float64 {
	if c.Arrow == "none" {
		return 12
	}
	_, _, sw, _ := style.PlanEdgeStyle(c)
	return math.Max(12, 8.5*.9*geometry.SvgCoord(sw)+PlanRouteWidth(c)/2+6.1)
}

func PlanRouteScreenPoints(e scene.PlanEdge, ox, oy float64) [][2]float64 {
	out := make([][2]float64, len(e.Pts))
	for i, p := range e.Pts {
		out[i] = [2]float64{geometry.SvgCoord(p[0] + ox), geometry.SvgCoord(p[1] + oy)}
	}
	return out
}

func planRouteArrow(e scene.PlanEdge, points [][2]float64) (geometry.ScreenRect, bool) {
	if e.C.Arrow == "none" || len(points) == 0 {
		return geometry.ScreenRect{}, false
	}
	_, _, sw, _ := style.PlanEdgeStyle(e.C)
	p := points[len(points)-1]
	r := math.Hypot(8.5, 5)*.9*geometry.SvgCoord(sw) + .03
	return geometry.ScreenRect{X0: p[0] - r, Y0: p[1] - r, X1: p[0] + r, Y1: p[1] + r}, true
}

func planStrokeBox(s ConnectorTextStroke) geometry.ScreenRect {
	return geometry.ScreenRect{X0: math.Min(s.A[0], s.B[0]), Y0: math.Min(s.A[1], s.B[1]), X1: math.Max(s.A[0], s.B[0]), Y1: math.Max(s.A[1], s.B[1])}.Inflate(s.Radius)
}

// A rerouted edge must clear ALL unrelated leaf footprints (even another z
// floor), strokes and arrows. This deliberately declines congested shared-port
// hubs: common ownership alone must not exempt a long coincident segment.
// Only the edge's own source/target contacts and own arrow are exempt.
func PlanRouteSurfaceClear(e scene.PlanEdge, rects []geometry.PlanRect, edges []scene.PlanEdge, ox, oy float64) bool {
	return planRouteSurfaceClear(e, rects, edges, ox, oy, false)
}

func planRouteSurfaceClear(e scene.PlanEdge, rects []geometry.PlanRect, edges []scene.PlanEdge, ox, oy float64, shortenedSpine bool) bool {
	if geometry.RouteHitsRect(e.Pts, e.From) || geometry.RouteHitsRect(e.Pts, e.To) {
		return false // no re-entry through an endpoint after its outward lead
	}
	points := PlanRouteScreenPoints(e, ox, oy)
	strokes := ConnectorTextConflictStrokes(ConnectorTextStrokes(e.Ci, points, false, PlanRouteWidth(e.C)))
	arrow, hasArrow := planRouteArrow(e, points)
	if hasArrow && len(points) > 2 {
		a, b := points[len(points)-2], points[len(points)-1]
		if math.Hypot(a[0]-b[0], a[1]-b[1]) < planRouteLead(e.C)-.01 {
			return false
		}
	}
	for _, r := range rects {
		if r.Container && r.Id != e.From.Id && r.Id != e.To.Id {
			continue
		}
		x, y := geometry.SvgCoord(r.X+ox), geometry.SvgCoord(r.Y+oy)
		body := geometry.ScreenRect{X0: x, Y0: y, X1: x + geometry.SvgCoord(r.W), Y1: y + geometry.SvgCoord(r.D)}.Inflate(style.PlanLineW(r) / 2)
		for i, s := range strokes {
			if r.Id == e.From.Id && i == 0 || r.Id == e.To.Id && i == len(strokes)-1 {
				continue // only the actual terminal segment may dock here
			}
			if ConnectorTextStrokeShortfall(body, s) > 0 {
				return false
			}
		}
		if hasArrow && r.Id != e.To.Id && ConnectorTextRectShortfall(body, arrow) > 0 {
			return false
		}
	}
	for _, other := range edges {
		if other.Ci == e.Ci {
			continue
		}
		p := PlanRouteScreenPoints(other, ox, oy)
		otherStrokes := ConnectorTextStrokes(other.Ci, p, false, PlanRouteWidth(other.C))
		otherArrow, otherHasArrow := planRouteArrow(other, p)
		for _, s := range strokes {
			box := planStrokeBox(s) // candidate segments are orthogonal
			for _, o := range otherStrokes {
				if ConnectorTextStrokeShortfall(box, o) > 0 {
					// Moving two docks inward only shortens the middle leg.
					// Its existing proper crossings stay fixed in both axes.
					if shortenedSpine && s.A == points[1] && s.B == points[2] {
						if _, ok := geometry.SegInt(s.A, s.B, o.A, o.B); ok {
							continue
						}
					}
					return false
				}
			}
			if otherHasArrow && ConnectorTextRectShortfall(box, otherArrow) > 0 {
				return false
			}
		}
		if hasArrow {
			for _, s := range otherStrokes {
				if ConnectorTextStrokeShortfall(arrow, s) > 0 {
					return false
				}
			}
			if otherHasArrow && ConnectorTextRectShortfall(arrow, otherArrow) > 0 {
				if !shortenedSpine {
					return false
				}
				// Two arrows on the same face can fit even when their full
				// rotation envelopes intersect. Use the actual marker bounds
				// including the six-unit gap from the crowding evaluator.
				a, b := planCrowdingGeometry(e, ox, oy).arrow, planCrowdingGeometry(other, ox, oy).arrow
				if len(a) != 1 || len(b) != 1 || geometry.SpatialBoundsOverlap(a[0], b[0]) {
					return false
				}
			}
		}
	}
	for i, s := range strokes {
		for j := i + 2; j < len(strokes); j++ {
			if ConnectorTextStrokeShortfall(planStrokeBox(s), strokes[j]) > 0 {
				return false
			}
		}
	}
	return true
}

func planContentRouteCandidates(e scene.PlanEdge, rects []geometry.PlanRect, content PlanContentLayout, ox, oy float64) [][][2]float64 {
	gap := PlanRouteWidth(e.C)/2 + 6.1
	var xs, ys []float64
	leadLength := planRouteLead(e.C)
	for _, r := range []geometry.PlanRect{e.From, e.To} {
		xs = append(xs, r.X-leadLength, r.X+r.W+leadLength)
		ys = append(ys, r.Y-leadLength, r.Y+r.D+leadLength)
	}
	for i, t := range content.Texts {
		if len(xs) >= 128 || len(ys) >= 128 {
			break
		}
		if p := t.Record.Placement; p == nil || p.Status != "blocked" {
			continue
		}
		for _, b := range t.InkRects() {
			if len(xs) >= 124 || len(ys) >= 124 {
				break
			}
			xs = append(xs, b.X0-ox-gap, b.X1-ox+gap)
			ys = append(ys, b.Y0-oy-gap, b.Y1-oy+gap)
		}
		r := rects[i]
		xs = append(xs, r.X-gap, r.X+r.W+gap)
		ys = append(ys, r.Y-gap, r.Y+r.D+gap)
	}
	// The nearest node-side corridors supplement title boundaries. Limit hint
	// growth independently of the global full-candidate evaluation budget.
	for _, r := range rects {
		if len(xs) >= 128 || len(ys) >= 128 {
			break
		}
		if !r.Container {
			xs = append(xs, r.X-gap-1, r.X+r.W+gap+1)
			ys = append(ys, r.Y-gap-1, r.Y+r.D+gap+1)
		}
	}
	var out [][][2]float64
	fixed := IsFixedPortRef(e.C.From) || IsFixedPortRef(e.C.To)
	if !fixed {
		out = PlanRouteCandidates(e.From, e.To)
	}
	for axis, channels := range [][]float64{xs, ys} {
		for _, channel := range channels {
			if !fixed {
				a, b := [2]float64{e.From.X + e.From.W/2, e.From.Y + e.From.D/2}, [2]float64{e.To.X + e.To.W/2, e.To.Y + e.To.D/2}
				loA, hiA, loB, hiB := e.From.X, e.From.X+e.From.W, e.To.X, e.To.X+e.To.W
				if axis == 1 {
					loA, hiA, loB, hiB = e.From.Y, e.From.Y+e.From.D, e.To.Y, e.To.Y+e.To.D
				}
				side := func(lo, hi float64) (float64, bool) {
					if channel < lo-6 {
						return lo, true
					}
					return hi, channel > hi+6
				}
				var okA, okB bool
				a[axis], okA = side(loA, hiA)
				b[axis], okB = side(loB, hiB)
				if okA && okB {
					p, q := a, b
					p[axis], q[axis] = channel, channel
					out = append(out, [][2]float64{a, p, q, b})
				}
				continue
			}
			// Both old endpoints and their outward directions stay fixed.
			a, b := e.Pts[0], e.Pts[len(e.Pts)-1]
			lead := func(r geometry.PlanRect, p [2]float64) [2]float64 {
				q := p
				distance := math.Max(24, leadLength)
				switch {
				case p[0] == r.X:
					q[0] -= distance
				case p[0] == r.X+r.W:
					q[0] += distance
				case p[1] == r.Y:
					q[1] -= distance
				default:
					q[1] += distance
				}
				return q
			}
			p, q := lead(e.From, a), lead(e.To, b)
			x, y := p, q
			x[axis], y[axis] = channel, channel
			out = append(out, [][2]float64{a, p, x, y, q, b})
		}
	}
	// Deduplicate and strip zero/collinear subdivisions before scoring. A
	// reversal is not removed: it must fail the endpoint/body/self checks.
	unique := out[:0]
	for _, pts := range out {
		p := make([][2]float64, 0, len(pts))
		for _, v := range pts {
			if len(p) > 0 && p[len(p)-1] == v {
				continue
			}
			if len(p) >= 2 {
				a, b := p[len(p)-2], p[len(p)-1]
				if (b[0]-a[0])*(v[1]-b[1]) == (b[1]-a[1])*(v[0]-b[0]) && (b[0]-a[0])*(v[0]-b[0])+(b[1]-a[1])*(v[1]-b[1]) >= 0 {
					p = p[:len(p)-1]
				}
			}
			p = append(p, v)
		}
		if !slices.ContainsFunc(unique, func(q [][2]float64) bool { return slices.Equal(p, q) }) {
			unique = append(unique, p)
		}
	}
	sort.SliceStable(unique, func(i, j int) bool {
		a, b := geometry.PlanBends(unique[i]), geometry.PlanBends(unique[j])
		return a < b || a == b && geometry.PlanLen(unique[i]) < geometry.PlanLen(unique[j])
	})
	return unique
}
