package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// CaptionRegions returns read-only projected title ink in the same viewport as the paths.
func (r *IsoRouter) CaptionRegions() []geometry.ScreenRegion { return r.captionRegions }

// IsoRouter owns one render pass's anchor promotion, fan-out channels, and
// previously placed world routes. Resolve connectors in authored order; never
// reuse this state across scenes or edit requests. No SVG is read or emitted.
type IsoRouter struct {
	negotiated                             []IsoPath
	negotiatedSearchBudget                 *routeSearchBudget
	negotiatedPreserveCorners              bool
	negotiatedWorld                        [][3]float64
	negotiatedAuto                         []bool
	negotiatedShifts                       [][2]float64
	Negotiation                            *RoutingReport
	Anchors                                *AnchorResolver
	From, To                               []string
	obstacles                              []geometry.PlanRect
	collinear                              []bool
	reciprocal                             []bool
	srcCount, tgtCount, srcIndex, tgtIndex map[string]int
	placedRoutes                           [][][2]float64
	placedVisible                          [][][2]float64
	referenceVisible                       [][][2]float64
	captionRegions                         []geometry.ScreenRegion
	disableSimplify                        bool
	grouped                                bool
}

func NewIsoRouter(conns []*model.Connector, infos []scene.PartInfo, sceneParts []*model.CompositePart) *IsoRouter {
	return NewIsoRouterForCanvas(conns, infos, sceneParts, nil)
}

func NewIsoRouterForCanvas(conns []*model.Connector, infos []scene.PartInfo, sceneParts []*model.CompositePart, canvas *model.Canvas) *IsoRouter {
	tx, ty := scene.PartsScreenOrigin(infos)

	byID := map[string]scene.PartInfo{}
	for _, p := range infos {
		if p.Id != "" {
			byID[p.Id] = p
		}
	}

	// P2 — obstacle footprints for routing avoidance: every non-substrate part
	// as a world rect, so the default elbow pick can prefer the staircase that
	// doesn't tunnel an unrelated node. Reuses the scorecard's planRect kernel
	// (routeTunnels), so the router and the evaluator judge tunnelling alike.
	var obstacles []geometry.PlanRect
	for _, p := range infos {
		if p.Id == "" || p.IsSubstrate {
			continue
		}
		obstacles = append(obstacles, geometry.PlanRect{Id: p.Id, X: p.OffWX, Y: p.OffWY, Z: p.OffWZ, W: p.W, D: p.D, H: p.H})
	}
	// Fix 1 — recursive obstacle expansion: also add grandchildren of boundary
	// containers. The flat infos loop above skips substrates (group slabs), so
	// it may already include the nested parts; this explicit walk guarantees
	// coverage even when a child uses pre-lowering geometry (Geom) rather than
	// the opts.* dims that infos records.
	for _, sp := range sceneParts {
		if sp == nil || !model.IsContainerShape(sp.Shape) {
			continue
		}
		ox, oy, oz := 0.0, 0.0, 0.0
		if sp.Offset != nil {
			ox, oy, oz = sp.Offset.WX, sp.Offset.WY, sp.Offset.WZ
		}
		collectDescendantObstacles(sp.Parts, ox, oy, oz, &obstacles)
	}

	// Fix 2 — cross-hierarchy anchor promotion: build a map from nested-part ID
	// to its scene-level ancestor ID. When a connector endpoint is a nested part
	// and the other endpoint lives outside that same container, the anchor is
	// promoted to the container's face so the route exits the boundary cleanly
	// rather than crossing siblings inside it.
	parentOf := map[string]string{} // nested ID → scene-level container ID
	var walkParent func(parts []*model.CompositePart, ancestorID string)
	walkParent = func(parts []*model.CompositePart, ancestorID string) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if p.ID != "" && ancestorID != "" {
				parentOf[p.ID] = ancestorID
			}
			if model.IsContainerShape(p.Shape) {
				// children of this container get this container's ID as ancestor
				// (only if this container itself is a direct scene child; deeper
				// nesting keeps pointing to the scene-level ancestor)
				aid := ancestorID
				if aid == "" {
					aid = p.ID
				}
				walkParent(p.Parts, aid)
			} else {
				walkParent(p.Parts, ancestorID)
			}
		}
	}
	// Walk scene-level parts; top-level containers become the anchor ancestors.
	for _, sp := range sceneParts {
		if sp == nil {
			continue
		}
		if model.IsContainerShape(sp.Shape) {
			walkParent(sp.Parts, sp.ID)
		}
	}

	ar := &AnchorResolver{
		ByID: byID, Tx: tx, Ty: ty, ParentOf: parentOf,
		servicePorts: canvas != nil && canvas.IconMode != "",
	}

	// v1.6.2 fan-out: count how many orthogonal connectors share each
	// (partID, side) so the per-connector pass can stagger their stubs
	// along the face's tangent and stop them overlapping on the first
	// 24-unit lead-out. Source-side and target-side are bucketed
	// separately — a single anchor may legitimately host both incoming
	// and outgoing channels.
	//
	// v1.6.7 collinear immunity: a connector whose source and target
	// already lie on a single iso axis (so the L collapses to a single
	// segment) does NOT participate in fan-out — shifting it along the
	// tangent would break the collinearity and force a useless kink.
	// Only the genuinely-overlapping subset of edges per anchor needs
	// to be staggered.
	isCollinearConn := make([]bool, len(conns))
	srcSideCount := map[string]int{}
	tgtSideCount := map[string]int{}
	effFrom := make([]string, len(conns))
	effTo := make([]string, len(conns))
	for i, c := range conns {
		// A group is a visual substrate, not a proxy endpoint. Keep the named
		// child attached when a route crosses a group boundary; callers that
		// want a group-to-group relation can name those groups explicitly.
		effFrom[i] = ar.Auto(c.From, c.To)
		effTo[i] = ar.Auto(c.To, c.From)
	}
	if ar.servicePorts && canvas.Routing != "negotiated" {
		ar.separateServiceSides(conns, effFrom, effTo)
	}
	for i, c := range conns {
		if c.Routing != "orthogonal" && c.Routing != "orthogonal2" {
			continue
		}
		sWX, sWY, _, ok1 := ar.World(effFrom[i])
		tWX, tWY, _, ok2 := ar.World(effTo[i])
		if !ok1 || !ok2 {
			continue
		}
		sdx, sdy := ar.Exit(effFrom[i])
		tdx, tdy := ar.Exit(effTo[i])
		// Ground-hugging route: silhouette refinement uses each endpoint's
		// own offWZ so sphere/cloud/prism anchors are computed at the height
		// where the face actually exists. The route plane (min of the two) is
		// only needed in the main routing pass below.
		srcZi, tgtZi := ar.BaseZ(effFrom[i]), ar.BaseZ(effTo[i])
		sWX, sWY = ar.RefineSilhouette(effFrom[i], sWX, sWY, srcZi)
		tWX, tWY = ar.RefineSilhouette(effTo[i], tWX, tWY, tgtZi)

		// Collinear iff face normals oppose AND perpendicular distance
		// is zero (within a small tolerance — refinement and fan-out
		// could otherwise nudge things by a fraction).
		const tol = 0.5
		collinear := false
		if sdx == -tdx && sdy == -tdy {
			if math.Abs(sdx) > math.Abs(sdy) {
				if math.Abs(sWY-tWY) < tol {
					collinear = true
				}
			} else if math.Abs(sdy) > math.Abs(sdx) {
				if math.Abs(sWX-tWX) < tol {
					collinear = true
				}
			}
		}
		isCollinearConn[i] = collinear
		if !collinear {
			if !IsFixedPortRef(effFrom[i]) {
				srcSideCount[ar.SideKey(effFrom[i])]++
			}
			if !IsFixedPortRef(effTo[i]) {
				tgtSideCount[ar.SideKey(effTo[i])]++
			}
		}
	}
	srcSideIdx := map[string]int{}
	tgtSideIdx := map[string]int{}

	r := &IsoRouter{Anchors: ar, From: effFrom, To: effTo, obstacles: obstacles,
		collinear: isCollinearConn, srcCount: srcSideCount, tgtCount: tgtSideCount,
		srcIndex: srcSideIdx, tgtIndex: tgtSideIdx}

	// Opposing relationships need separate readable lanes even without groups.
	r.reciprocal = make([]bool, len(conns))
	for i, c := range conns {
		for j, other := range conns {
			if i != j && c.From == other.To && c.To == other.From {
				r.reciprocal[i] = true
				break
			}
		}
	}

	for _, p := range infos {
		r.grouped = r.grouped || p.IsSubstrate
		if len(p.CaptionRegion) > 0 {
			var region geometry.ScreenRegion
			for _, poly := range p.CaptionRegion {
				copy := make([][2]float64, len(poly))
				for i, v := range poly {
					copy[i] = [2]float64{v[0] + tx, v[1] + ty}
				}
				region = append(region, copy)
			}
			r.captionRegions = append(r.captionRegions, region)
		}
	}

	// Bound candidate work for unusually large diagrams; their existing router
	// and explicit repair remain available.
	if len(conns) > 128 || len(infos) > 128 {
		r.disableSimplify = true
		return r
	}
	// Evaluate unchanged future routes too: simplifying an early connector must
	// not buy a new crossing with a later semantic edge.
	baseline := *r
	baseline.disableSimplify = true
	baseline.srcIndex, baseline.tgtIndex = map[string]int{}, map[string]int{}
	for i, c := range conns {
		path, _ := baseline.Resolve(i, c, false, false)
		r.referenceVisible = append(r.referenceVisible, isoVisiblePolyline(path.Points, path.Curved))
	}
	return r
}

// collectDescendantObstacles recursively walks the CompositePart subtree and
// appends every named descendant as a planRect obstacle. baseX/Y/Z are the
// absolute world offsets of the parent (already accumulated from ancestors).
// This supplements the flat infos-based obstacle set so that grandchildren of
// boundary containers are seen by the elbow picker even when the boundary
// itself was lowered to a substrate (and thus skipped in the primary loop).
func collectDescendantObstacles(parts []*model.CompositePart, baseX, baseY, baseZ float64, obstacles *[]geometry.PlanRect) {
	for _, p := range parts {
		if p == nil || p.ID == "" {
			continue
		}
		ox, oy, oz := baseX, baseY, baseZ
		if p.Offset != nil {
			ox += p.Offset.WX
			oy += p.Offset.WY
			oz += p.Offset.WZ
		}
		w, d, h := 140.0, 140.0, 80.0
		if p.Geom != nil {
			if p.Geom.W > 0 {
				w = p.Geom.W
			}
			if p.Geom.D > 0 {
				d = p.Geom.D
			}
			if p.Geom.H > 0 {
				h = p.Geom.H
			}
		}
		*obstacles = append(*obstacles, geometry.PlanRect{Id: p.ID, X: ox, Y: oy, Z: oz, W: w, D: d, H: h})
		collectDescendantObstacles(p.Parts, ox, oy, oz, obstacles)
	}
}
