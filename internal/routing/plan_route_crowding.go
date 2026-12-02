package routing

import (
	"math"
	"slices"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

const planRouteCrowdingScope = "submitted-stroke-envelope,triangle-marker,clearance-6,opaque-leaf-core-mask,shared-dock-12-plus-clearance"

type planCrowdingInk struct {
	stroke, arrow geometry.ScreenRegion
	box           geometry.OccRect
	points        [][2]float64
}

func PlanCrowdingRect(r geometry.ScreenRect) [][2]float64 {
	return [][2]float64{{r.X0, r.Y0}, {r.X1, r.Y0}, {r.X1, r.Y1}, {r.X0, r.Y1}}
}

func planCrowdingEnvelope(points [][2]float64, radius float64) [][2]float64 {
	var corners [][2]float64
	for _, p := range points {
		corners = append(corners, [2]float64{p[0] - radius, p[1] - radius}, [2]float64{p[0] + radius, p[1] - radius}, [2]float64{p[0] + radius, p[1] + radius}, [2]float64{p[0] - radius, p[1] + radius})
	}
	return geometry.ConvexHull(corners)
}

func planCrowdingGeometry(e scene.PlanEdge, ox, oy float64) planCrowdingInk {
	out := planCrowdingInk{points: PlanRouteScreenPoints(e, ox, oy)}
	for _, s := range ConnectorTextConflictStrokes(ConnectorTextStrokes(e.Ci, out.points, false, PlanRouteWidth(e.C))) {
		out.stroke = append(out.stroke, planCrowdingEnvelope([][2]float64{s.A, s.B}, s.Radius+3))
	}
	if e.C.Arrow != "none" && len(out.points) >= 2 {
		b := out.points[len(out.points)-1]
		for i := len(out.points) - 2; i >= 0; i-- {
			a := out.points[i]
			dx, dy := b[0]-a[0], b[1]-a[1]
			l := math.Hypot(dx, dy)
			if l == 0 {
				continue
			}
			_, _, sw, _ := style.PlanEdgeStyle(e.C)
			dx, dy = dx/l*.9*geometry.SvgCoord(sw), dy/l*.9*geometry.SvgCoord(sw)
			var triangle [][2]float64
			for _, v := range [][2]float64{{-8.5, -5}, {1.5, 0}, {-8.5, 5}} {
				triangle = append(triangle, [2]float64{b[0] + v[0]*dx - v[1]*dy, b[1] + v[0]*dy + v[1]*dx})
			}
			out.arrow = geometry.ScreenRegion{planCrowdingEnvelope(triangle, 3)}
			break
		}
	}
	out.box = geometry.RegionBounds(append(slices.Clone(out.stroke), out.arrow...))
	return out
}

func ObservePlanRouteCrowding(rects []geometry.PlanRect, edges []scene.PlanEdge, ox, oy float64) *quality.PlanRouteCrowding {
	out := &quality.PlanRouteCrowding{Scope: planRouteCrowdingScope, Status: "complete", Conflicts: []quality.PlanRouteConflict{}}
	if len(edges) < 2 {
		return out
	}
	// Limits apply to the entire observation. Incomplete observations never
	// authorize a candidate; reports explicitly retain unresolved status.
	work, pairs, primitives := 1_000_000, 262144, 8192
	var cores geometry.ScreenRegion
	for _, r := range rects {
		if core, ok := planOpaqueCore(r, ox, oy); ok && !r.Container {
			if !geometry.ConnectorFinite(core.X0) || !geometry.ConnectorFinite(core.Y0) || !geometry.ConnectorFinite(core.X1) || !geometry.ConnectorFinite(core.Y1) {
				out.Status, out.Reason = "unresolved", "non-finite opaque core"
				return out
			}
			cores = append(cores, PlanCrowdingRect(core))
		}
	}
	ink := make([]planCrowdingInk, len(edges))
	for i, e := range edges {
		primitives -= len(e.Pts) + 1
		if primitives < 0 {
			out.Status, out.Reason = "unresolved", "scene route primitive budget"
			return out
		}
		if e.C == nil || len(e.Pts) < 2 || len(e.Pts) > 512 {
			out.Status, out.Reason = "unresolved", "missing route or route segment budget"
			return out
		}
		for _, p := range e.Pts {
			if !geometry.ConnectorFinite(p[0]+ox) || !geometry.ConnectorFinite(p[1]+oy) || !geometry.ConnectorFinite(PlanRouteWidth(e.C)) {
				out.Status, out.Reason = "unresolved", "non-finite submitted geometry"
				return out
			}
		}
		ink[i] = planCrowdingGeometry(e, ox, oy)
		for _, region := range []geometry.ScreenRegion{ink[i].stroke, ink[i].arrow} {
			for _, poly := range region {
				if !geometry.ConnectorFinite(geometry.PolygonSignedArea(poly)) {
					out.Status, out.Reason = "unresolved", "clearance envelope exceeds numeric range"
					return out
				}
				for _, p := range poly {
					if !geometry.ConnectorFinite(p[0]) || !geometry.ConnectorFinite(p[1]) {
						out.Status, out.Reason = "unresolved", "non-finite clearance envelope"
						return out
					}
				}
			}
		}
	}
	for i, a := range edges {
		for j := i + 1; j < len(edges); j++ {
			pairs--
			if pairs < 0 {
				out.Status, out.Reason = "unresolved", "route pair budget"
				return out
			}
			if !geometry.PainterBoundsMeet(ink[i].box, ink[j].box) {
				continue
			}
			b := edges[j]
			masks := slices.Clone(cores)
			// Distinct parallel semantic edges joining the same node pair must
			// remain distinguishable, even when their entire path is short.
			samePair := a.From.Id == b.From.Id && a.To.Id == b.To.Id || a.From.Id == b.To.Id && a.To.Id == b.From.Id
			if !samePair {
				radius := 12 + (PlanRouteWidth(a.C)+PlanRouteWidth(b.C))/2 + 6
				for ai, ownerA := range []string{a.From.Id, a.To.Id} {
					for bi, ownerB := range []string{b.From.Id, b.To.Id} {
						pa, pb := ink[i].points[ai*(len(ink[i].points)-1)], ink[j].points[bi*(len(ink[j].points)-1)]
						if ownerA != "" && ownerA == ownerB && pa == pb {
							masks = append(masks, PlanCrowdingRect(geometry.ScreenRect{X0: pa[0] - radius, Y0: pa[1] - radius, X1: pa[0] + radius, Y1: pa[1] + radius}))
						}
					}
				}
			}
			for _, pair := range []struct {
				kind string
				a, b geometry.ScreenRegion
			}{{"stroke-stroke", ink[i].stroke, ink[j].stroke}, {"stroke-arrow", ink[i].stroke, ink[j].arrow}, {"arrow-stroke", ink[i].arrow, ink[j].stroke}, {"arrow-arrow", ink[i].arrow, ink[j].arrow}} {
				region, ok := planCrowdingIntersection(pair.a, pair.b, masks, &work)
				if !ok {
					out.Status, out.Reason = "unresolved", "clearance intersection budget"
					return out
				}
				if area := geometry.RegionArea(region); area > 1e-7 {
					box := geometry.RegionBounds(region)
					out.Conflicts = append(out.Conflicts, quality.PlanRouteConflict{ConnectorIndex: a.Ci, PeerIndex: b.Ci, Kind: pair.kind, Bounds: typography.ScreenLabelRect{X: box.X0, Y: box.Y0, Width: box.X1 - box.X0, Height: box.Y1 - box.Y0}, Area: area})
				}
			}
		}
	}
	return out
}

func planCrowdingIntersection(a, b, masks geometry.ScreenRegion, work *int) (geometry.ScreenRegion, bool) {
	var out geometry.ScreenRegion
	for _, x := range a {
		for _, y := range b {
			*work--
			if *work < 0 {
				return nil, false
			}
			if !geometry.SpatialBoundsOverlap(x, y) {
				continue
			}
			poly, ok := geometry.PainterIntersection(x, y, work)
			if !ok {
				return nil, false
			}
			if len(poly) == 0 {
				continue
			}
			pieces := geometry.ScreenRegion{poly}
			for _, mask := range masks {
				var next geometry.ScreenRegion
				changed := false
				for i, p := range pieces {
					*work -= len(p) * len(mask)
					if *work < 0 {
						return nil, false
					}
					if geometry.SpatialBoundsOverlap(p, mask) {
						if !changed {
							next = append(next, pieces[:i]...)
							changed = true
						}
						next = append(next, geometry.SpatialSubtract(p, mask)...)
					} else if changed {
						next = append(next, p)
					}
				}
				if changed {
					pieces = next
				}
				if len(pieces) > 256 {
					return nil, false
				}
			}
			out = append(out, pieces...)
			if len(out) > 256 {
				return nil, false
			}
		}
	}
	return out, true
}

func PlanCrowdingDefects(c *quality.PlanRouteCrowding) quality.VisualDefects {
	d := quality.VisualDefects{}
	if c.Status != "complete" {
		d[quality.VisualDefect{Kind: "plan-route-clearance-unresolved"}] = 1
	}
	for _, conflict := range c.Conflicts {
		d[quality.VisualDefect{Kind: "plan-route-" + conflict.Kind, Edge: conflict.ConnectorIndex, Peer: conflict.PeerIndex}] = conflict.Area
	}
	return d
}
