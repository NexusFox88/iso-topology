package routing

import (
	"slices"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// Route clearance is useful even without titles. Keep it separate from the
// title search so existing successful routes retain precedence. The final
// observation also serves the report/evaluator without another route solve.
func RefinePlanRouteCrowding(rects []geometry.PlanRect, edges []scene.PlanEdge, content *PlanContentLayout, ox, oy float64) ([]scene.PlanEdge, *PlanContentLayout, *quality.PlanRouteCrowding) {
	before := ObservePlanRouteCrowding(rects, edges, ox, oy)
	if before.Status != "complete" || len(before.Conflicts) == 0 {
		return edges, content, before
	}
	eligible := func(e scene.PlanEdge) bool {
		if !planRouteAutomatic(e) || IsFixedPortRef(e.C.From) || IsFixedPortRef(e.C.To) {
			return false
		}
		for _, c := range before.Conflicts {
			if c.ConnectorIndex == e.Ci || c.PeerIndex == e.Ci {
				return true
			}
		}
		return false
	}
	if !slices.ContainsFunc(edges, eligible) {
		return edges, content, before
	}
	if content == nil {
		v := ResolvePlanContent(rects, edges, ox, oy, true)
		content = &v
	}
	for i, r := range rects {
		if r.Label != "" && content.Texts[i].Font == nil {
			return edges, content, before
		}
	}
	if len(content.Pills) != 0 {
		return edges, content, before
	}
	probes, layouts := 128, 8
	for i, e := range edges {
		if probes == 0 || layouts == 0 {
			break
		}
		if !eligible(e) {
			continue
		}
		oldDefects, _ := PlanRouteContentDefects(*content)
		for _, pts := range planRouteLaneCandidates(e, edges, rects, *content, ox, oy) {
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
			trial := slices.Clone(edges)
			trial[i] = cand
			layouts-- // Bounds both full-scene observations and content solves
			crowding := ObservePlanRouteCrowding(rects, trial, ox, oy)
			if crowding.Status != "complete" || len(crowding.Conflicts) >= len(before.Conflicts) || !PlanCrowdingDefects(crowding).NoWorseThan(PlanCrowdingDefects(before)) {
				continue
			}
			after := ResolvePlanContent(rects, trial, ox, oy, true)
			defects, _ := PlanRouteContentDefects(after)
			if !defects.NoWorseThan(oldDefects) || !planRoutePreservesClear(*content, after, e.Ci) {
				continue
			}
			edges, content, before = trial, &after, crowding
			break
		}
	}
	return edges, content, before
}
