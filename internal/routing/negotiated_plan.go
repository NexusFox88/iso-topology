package routing

import (
	"math"
	"reflect"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func NegotiatePlan(rects []geometry.PlanRect, edges []scene.PlanEdge, canvas *model.Canvas) ([]scene.PlanEdge, *RoutingReport) {
	if canvas == nil || canvas.Routing != "negotiated" {
		return edges, nil
	}
	if len(edges) > 64 || len(rects) > 128 {
		return edges, &RoutingReport{Policy: "negotiated", Status: "budget-exhausted", Budget: negotiatedWorkLimit, Exhausted: true}
	}
	conns := make([]*model.Connector, len(edges))
	for i, e := range edges {
		conns[i] = e.C
	}
	keys := RouteKeys(conns)
	fingerprint := planRoutingIdentity(conns, rects, canvas)
	frozen := len(model.CanvasRoutePreferences(canvas)) > 0
	for i, c := range conns {
		if automaticNegotiated(c) {
			p, ok := model.CanvasRoutePreferences(canvas)[keys[i]]
			frozen = frozen && ok && model.ValidRoutePreference(p) && p.Projection == "top" && p.SceneHash == replayHash(fingerprint, p)
		}
	}
	reqs := make([]negotiatedRequest, len(edges))
	paths := make([][][][2]float64, len(edges))
	var boxes []geometry.ScreenRect
	for _, r := range rects {
		if !r.Container {
			boxes = append(boxes, geometry.ScreenRect{X0: r.X, Y0: r.Y, X1: r.X + r.W, Y1: r.Y + r.D})
		}
	}
	for i, e := range edges {
		paths[i] = [][][2]float64{e.Pts}
		add := func(p [][2]float64) {
			if len(p) < 2 || !PlanAttachmentsValid(p, e.From, e.To) {
				return
			}
			for _, q := range paths[i] {
				if reflect.DeepEqual(q, p) {
					return
				}
			}
			paths[i] = append(paths[i], p)
		}
		if automaticNegotiated(e.C) && !frozen {
			for _, p := range PlanRouteCandidates(e.From, e.To) {
				add(p)
			}
			add(AvoidingPlanRoute(e.From, e.To, rects))
			// Finite independent lane alternatives inside both endpoint faces.
			for _, shift := range []float64{-16, -8, 8, 16} {
				p := append([][2]float64(nil), e.Pts...)
				if len(p) < 2 {
					continue
				}
				axis := 0
				if math.Abs(p[1][0]-p[0][0]) > math.Abs(p[1][1]-p[0][1]) {
					axis = 1
				}
				for j := range p {
					p[j][axis] += shift
				}
				add(p)
			}
		}
		pref, has := model.CanvasRoutePreferences(canvas)[keys[i]]
		has = has && pref.Projection == "top" && pref.From == e.C.From && pref.To == e.C.To && model.ValidRoutePreference(pref) && validReplay(pref)
		var saved [][2]float64
		if has {
			for _, p := range pref.World {
				saved = append(saved, [2]float64{p[0], p[1]})
			}
			if automaticNegotiated(e.C) {
				add(saved)
			}
		}
		reqs[i] = negotiatedRequest{Width: routeWidth(e.C), Saved: has, Frozen: frozen}
		var corridorBodies []geometry.ScreenRegion
		for _, r := range rects {
			if !r.Container && r.Id != e.From.Id && r.Id != e.To.Id {
				corridorBodies = append(corridorBodies, geometry.ScreenRegion{{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W, r.Y + r.D}, {r.X, r.Y + r.D}}})
			}
		}
		for _, p := range paths[i] {
			c := negotiatedCandidate{Points: p, Bends: geometry.PlanBends(p), Length: geometry.PlanLen(p), Preferred: has && reflect.DeepEqual(saved, p)}
			c.Corridors = candidateCorridors(p, (routeWidth(e.C)+8)*readingRouteScale(canvas, boxes), corridorBodies)
			for _, r := range rects {
				if !r.Container && r.Id != e.From.Id && r.Id != e.To.Id && geometry.RouteHitsRect(p, r) {
					c.Physical++
				}
			}
			if e.C.Label != "" {
				block := LayoutConnectorText(e.C, 13)
				_, _, clear := ConnectorTextPosition(p, false, block.Width, block.Height, boxes)
				if !clear {
					c.Labels++
				}
			}
			reqs[i].Candidates = append(reqs[i].Candidates, c)
		}
	}
	selected, report := solveWithLabels(reqs, func(choice []int) []int {
		out := append([]scene.PlanEdge(nil), edges...)
		for i, k := range choice {
			out[i].Pts = paths[i][k]
			out[i].FramePts = paths[i][k]
			out[i].Refined = true
		}
		content := ResolvePlanContent(rects, out, 0, 0, false)
		var failures []int
		for i, p := range content.Placements {
			if !p.Clear {
				ci := content.Requests[i].Index
				for j, e := range out {
					if e.Ci == ci {
						failures = append(failures, j)
					}
				}
			}
		}
		return failures
	})
	out := append([]scene.PlanEdge(nil), edges...)
	for i, k := range selected {
		out[i].Pts = paths[i][k]
		out[i].FramePts = paths[i][k]
		out[i].Refined = true
	}
	report.Corridors = corridorReport(reqs, selected)
	report.Preferences = map[string]model.RoutePreference{}
	for i, e := range out {
		if !automaticNegotiated(e.C) {
			continue
		}
		p := model.RoutePreference{SceneHash: fingerprint, From: e.C.From, To: e.C.To, Projection: "top"}
		for _, v := range e.Pts {
			p.World = append(p.World, [3]float64{v[0], v[1], 0})
		}
		p.SceneHash = replayHash(fingerprint, p)
		report.Preferences[keys[i]] = p
	}
	return out, report
}
