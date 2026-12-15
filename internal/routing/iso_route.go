package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// IsoPath separates final drawable controls from the historical pre-clip
// route observation. Only RouteWorld/RouteScreen may become data-route; sampled
// straight/Bezier observations must not introduce that attribute.
type IsoPath struct {
	preserveCorners               bool
	Points                        [][2]float64
	RouteWorld, RouteScreen       [][2]float64
	ObservedWorld, ObservedScreen [][2]float64
	World3D                       [][3]float64
	Curved                        bool
	Trace                         *ConnectorPathTrace
}

// Resolve preserves authored order, routing overrides and pre-clip collection.
// collect and trace enable observation only; they never change drawable points.
func (r *IsoRouter) Resolve(ci int, c *model.Connector, collect, trace bool) (IsoPath, bool) {
	if r.negotiated != nil {
		p := r.negotiated[ci]
		return p, len(p.Points) >= 2
	}
	ar, effFrom, effTo := r.Anchors, r.From, r.To
	tx, ty := ar.Tx, ar.Ty
	byID := ar.ByID
	// Build the polyline waypoints in screen coords.
	var pts [][2]float64
	// routeWorld/routeScreen mirror pts in WORLD (wx,wy) and pre-clip
	// SCREEN-user coords for the orthogonal route, emitted together as
	// data-route so Studio can hit-test a segment (screen) and edit it in
	// world space without re-deriving the route server-side.
	var routeWorld, routeScreen [][2]float64
	// collWorld/collScreen are the WS-E collector's counterparts for the
	// straight/bezier branches, which by contract never emit data-route:
	// keeping them separate from routeWorld/routeScreen guarantees route
	// collection can't leak a new attribute into the SVG.
	var collWorld, collScreen [][2]float64
	var world3D [][3]float64
	switch c.Routing {
	case "orthogonal", "orthogonal2":
		raw, ok := r.resolveOrthogonal(ci, c, collect)
		if !ok {
			return IsoPath{}, false
		}
		if !r.disableSimplify {
			raw = r.simplifyAutomaticIso(ci, c, raw, collect)
		}
		pts, routeWorld, routeScreen, world3D = raw.Points, raw.RouteWorld, raw.RouteScreen, raw.World3D
	case "bezier":
		// v2.1 — single quadratic curve from c.From to c.To, control
		// point sits on the perpendicular bisector ¼ of the chord's
		// length away. Produces a natural S-free arc that reads as
		// "data flow" instead of the rigid L-corner of orthogonal.
		x1, y1, ok1 := ar.Screen(c.From)
		x2, y2, ok2 := ar.Screen(c.To)
		if !ok1 || !ok2 {
			return IsoPath{}, false
		}
		dx, dy := x2-x1, y2-y1
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > 0 {
			nx, ny := -dy/dist, dx/dist
			bend := dist * 0.25
			cx, cy := (x1+x2)/2+nx*bend, (y1+y2)/2+ny*bend
			pts = [][2]float64{{x1, y1}, {cx, cy}, {x2, y2}}
		} else {
			pts = [][2]float64{{x1, y1}, {x2, y2}}
		}
		// WS-E collection: recover the drawn curve's WORLD track by
		// sampling the quadratic and inverse-projecting (pre-clip).
		if collect {
			_, _, srcZ, _ := ar.World(c.From)
			_, _, tgtZ, _ := ar.World(c.To)
			collScreen, collWorld = sampleBezierRoute(pts, srcZ, tgtZ, tx, ty)
			for i, p := range collWorld {
				t := float64(i) / float64(len(collWorld)-1)
				world3D = append(world3D, [3]float64{p[0], p[1], srcZ + t*(tgtZ-srcZ)})
			}
		}
	default: // "straight" or empty
		x1, y1, ok1 := ar.Screen(c.From)
		x2, y2, ok2 := ar.Screen(c.To)
		if !ok1 || !ok2 {
			return IsoPath{}, false
		}
		pts = [][2]float64{{x1, y1}, {x2, y2}}
		// WS-E collection: the drawn line IS the segment between the two
		// world anchors (linear projection), so record those (pre-clip).
		if collect {
			sWX, sWY, sZ, _ := ar.World(c.From)
			tWX, tWY, tZ, _ := ar.World(c.To)
			collWorld = [][2]float64{{sWX, sWY}, {tWX, tWY}}
			collScreen = [][2]float64{{x1, y1}, {x2, y2}}
			world3D = [][3]float64{{sWX, sWY, sZ}, {tWX, tWY, tZ}}
		}
	}

	// Record the finished world polyline (orthogonal family only — the
	// other routings never fill routeWorld) so later orthogonal2 routes
	// can price crossings against every edge already placed. Pre-clip
	// coords, matching the data-route frame the evaluator scores.
	if len(routeWorld) >= 2 {
		r.placedRoutes = append(r.placedRoutes, routeWorld)
	}

	curved := c.Routing == "bezier" && len(pts) == 3
	var pathTrace *ConnectorPathTrace
	if trace {
		pathTrace = NewConnectorPathTrace(pts, world3D, curved, [2]float64{tx, ty})
	}

	// v3.2.2 — terminal despike: drop a sub-7px final segment that
	// doubles back against its predecessor (stub overshoot at the
	// clipped boundary renders as a V-kink under the arrowhead).
	trimTail := func(p [][2]float64) [][2]float64 {
		for len(p) >= 3 {
			n := len(p)
			lx, ly := p[n-1][0]-p[n-2][0], p[n-1][1]-p[n-2][1]
			px, py := p[n-2][0]-p[n-3][0], p[n-2][1]-p[n-3][1]
			if math.Hypot(lx, ly) < 7 && lx*px+ly*py < 0 {
				pathTrace.ShortcutTail()
				p = append(p[:n-2], p[n-1])
				continue
			}
			break
		}
		return p
	}
	if !curved && len(c.Waypoints3D) == 0 && !r.negotiatedPreserveCorners {
		pts = trimTail(pts)
		// mirror for the start side
		pathTrace.Reverse()
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
		pts = trimTail(pts)
		pathTrace.Reverse()
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
	}

	// v3.0 — endpoint silhouette clipping: when an anchor face is
	// occluded by its own body (back/right faces under this camera),
	// the projected endpoint lands INSIDE the silhouette; the line
	// vanishes behind the part while the overlay arrowhead floats
	// disconnected on the top face. Trim both ends at the silhouette
	// boundary so line + arrow terminate visibly on the entry edge.
	if len(pts) >= 2 {
		toID, _ := ar.Parse(effTo[ci])
		fromID, _ := ar.Parse(effFrom[ci])
		// Ground-routed connectors run UNDER the bodies, so every endpoint
		// clips to the part's silhouette edge: the line emerges at the
		// boundary and is occluded where it passes behind a body — that
		// occlusion IS the 2.5D depth cue. Both ends clip (substrates too)
		// so a line never invades a face.
		if curved {
			var source, target geometry.ScreenRegion
			if p, ok := byID[fromID]; ok && !IsFixedPortRef(c.From) {
				source = PartBodyRegion(p, tx, ty)
			}
			if p, ok := byID[toID]; ok && !IsFixedPortRef(c.To) {
				target = PartBodyRegion(p, tx, ty)
			}
			pts = ClipQuadraticRegionsTracked(pts, source, target, 1, 2, pathTrace)
		} else {
			if tp, ok := byID[toID]; ok && !IsFixedPortRef(c.To) {
				pts = ClipRouteEndRegionTracked(pts, PartBodyRegion(tp, tx, ty), 2, pathTrace)
			}
			if sp, ok := byID[fromID]; ok && !IsFixedPortRef(c.From) {
				pts = ClipRouteStartRegionTracked(pts, PartBodyRegion(sp, tx, ty), 1, pathTrace)
			}
		}
	}
	if len(pts) < 2 {
		return IsoPath{}, false
	}

	r.placedVisible = append(r.placedVisible, isoVisiblePolyline(pts, curved))
	return IsoPath{Points: pts, RouteWorld: routeWorld, RouteScreen: routeScreen,
		ObservedWorld: collWorld, ObservedScreen: collScreen, World3D: world3D, preserveCorners: len(c.Waypoints3D) > 0 || r.negotiatedPreserveCorners,
		Curved: curved, Trace: pathTrace}, true
}

// resolveOrthogonal preserves fan-out ordering, authored overrides, risers,
// and pre-clip observations for both orthogonal routing modes.
func (r *IsoRouter) resolveOrthogonal(ci int, c *model.Connector, collect bool) (IsoPath, bool) {
	ar, effFrom, effTo := r.Anchors, r.From, r.To
	tx, ty, project := ar.Tx, ar.Ty, geometry.ProjectIso
	obstacles, placedRoutes := r.obstacles, r.placedRoutes
	isCollinearConn := r.collinear
	srcSideCount, tgtSideCount := r.srcCount, r.tgtCount
	srcSideIdx, tgtSideIdx := r.srcIndex, r.tgtIndex
	var pts, routeWorld, routeScreen [][2]float64
	var world3D [][3]float64
	// Anchor-aware L/Z in the iso world ground plane.
	//
	// Each endpoint first walks `stub` along its face normal (so the
	// line cleanly exits the part's side), then bends along the two
	// world axes to meet the other endpoint's stub. The intermediate
	// axis order is chosen by which axis the source exits along, so
	// the very first segment never crosses the source's footprint.
	//
	// Ground-hugging route (v5.1):
	// Connectors must lie on the ground and read as physical links,
	// not bridges flying over the tops (see baseZ / side-anchor docs).
	// So the flat L is routed on the LOWER of the two endpoints'
	// base planes — routeZ = min(srcZ, tgtZ) — and the HIGHER
	// endpoint gets a single vertical riser at its stub that drops
	// it from its floating face down to that ground plane. World-axis
	// +x / +y project to the iso diamond grid; the riser is world +z,
	// which projects to a clean pure-vertical screen segment (the iso
	// "up" direction), so the path stays visually orthogonal. Routing
	// at min (not max) keeps the long flat run hugging the floor where
	// intervening bodies can occlude it — that occlusion is the 2.5D
	// depth cue.
	sWX, sWY, _, ok1 := ar.World(effFrom[ci])
	tWX, tWY, _, ok2 := ar.World(effTo[ci])
	if !ok1 || !ok2 {
		return IsoPath{}, false
	}
	sdx, sdy := ar.Exit(effFrom[ci])
	tdx, tdy := ar.Exit(effTo[ci])
	srcZ := ar.BaseZ(effFrom[ci])
	tgtZ := ar.BaseZ(effTo[ci])
	routeZ := math.Min(srcZ, tgtZ)

	// v1.6.3 / v5.1 shape-aware anchor refinement: use each
	// endpoint's own offWZ so sphere/cloud/prism silhouettes are
	// queried at the height where the face actually exists.
	sWX, sWY = ar.RefineSilhouette(effFrom[ci], sWX, sWY, srcZ)
	tWX, tWY = ar.RefineSilhouette(effTo[ci], tWX, tWY, tgtZ)

	// v1.6.2 fan-out: when N>1 connectors share a side, slide
	// each endpoint along the face's tangent (perpendicular to
	// its outward normal, in the world xy plane) so they exit
	// from distinct points. The tangent is a 90° rotation of
	// the normal: (-sdy, sdx). Channel width is fixed in world
	// units; stays well inside the face span for the default
	// 70..200-wide parts used in the demos.
	// v1 keeps the historical fixed 14-unit channel; orthogonal2
	// adapts the width to each endpoint's own face span (see
	// router2ChannelW) so a fan-out neither overflows a narrow face
	// nor bunches every exit at the middle of a wide one.
	sChannelW, tChannelW := 14.0, 14.0
	if c.Routing == "orthogonal2" {
		sChannelW = Router2ChannelW(ar, effFrom[ci], srcSideCount[ar.SideKey(effFrom[ci])])
		tChannelW = Router2ChannelW(ar, effTo[ci], tgtSideCount[ar.SideKey(effTo[ci])])
	}
	var sStagger, tStagger float64
	// Collinear edges keep stagger 0 — shifting them would
	// break the single-segment route the user laid out for.
	if !isCollinearConn[ci] {
		srcKey := ar.SideKey(effFrom[ci])
		tgtKey := ar.SideKey(effTo[ci])
		sN, sIdx := srcSideCount[srcKey], srcSideIdx[srcKey]
		tN, tIdx := tgtSideCount[tgtKey], tgtSideIdx[tgtKey]
		if !IsFixedPortRef(effFrom[ci]) {
			srcSideIdx[srcKey]++
			sStagger = (float64(sIdx) - float64(sN-1)/2) * sChannelW
		}
		if !IsFixedPortRef(effTo[ci]) {
			tgtSideIdx[tgtKey]++
			tStagger = (float64(tIdx) - float64(tN-1)/2) * tChannelW
		}
	}
	if r.negotiatedShifts != nil && r.negotiatedAuto[ci] {
		clampFace := func(ref string, v float64) float64 {
			id, _ := ar.Parse(ref)
			part, ok := ar.ByID[id]
			if !ok {
				return 0
			}
			dx, dy := ar.Exit(ref)
			span := part.D
			if math.Abs(dy) > math.Abs(dx) {
				span = part.W
			}
			limit := math.Max(0, span/2-2)
			return math.Max(-limit, math.Min(v, limit))
		}
		sStagger, tStagger = clampFace(effFrom[ci], r.negotiatedShifts[ci][0]), clampFace(effTo[ci], r.negotiatedShifts[ci][1])
	}
	sTanX, sTanY := -sdy, sdx
	tTanX, tTanY := -tdy, tdx
	sWX += sTanX * sStagger
	sWY += sTanY * sStagger
	tWX += tTanX * tStagger
	tWY += tTanY * tStagger
	// v3.2.2 — the fan-out displacement runs along the BBOX face
	// tangent, which pushes the point back OFF a non-rectangular
	// boundary (and outside points are invisible to silhouette
	// clipping — the re-acceptance round's floating endpoints).
	// Re-refine so the stagger becomes an angular spread along
	// the part's real outline.
	if sStagger != 0 {
		sWX, sWY = ar.RefineSilhouette(effFrom[ci], sWX, sWY, srcZ)
	}
	if tStagger != 0 {
		tWX, tWY = ar.RefineSilhouette(effTo[ci], tWX, tWY, tgtZ)
	}

	// v3.1 — the v1.6.6 arrow-gap pullback is gone: arrowheads now
	// Paint in the top overlay and endpoints clip at the target's
	// silhouette, so retracting the tip 8 world units only left it
	// floating on bare canvas (worst on near-flat tiles whose
	// silhouette is a sliver).

	const stub = 24.0
	sStubX, sStubY := sWX+sdx*stub, sWY+sdy*stub
	tStubX, tStubY := tWX+tdx*stub, tWY+tdy*stub
	// Keep a height transition outside the endpoint's projected body. A
	// fixed-length stub can leave a back face and then drop straight back
	// into the same silhouette, producing a detached fragment after clipping.
	// Explicit route controls retain their authored geometry.
	if c.Bend == nil && len(c.Waypoints) == 0 && len(c.Waypoints3D) == 0 {
		sLen := ar.RiserClearance(effFrom[ci], sWX, sWY, sdx, sdy, srcZ, routeZ, stub)
		tLen := ar.RiserClearance(effTo[ci], tWX, tWY, tdx, tdy, tgtZ, routeZ, stub)
		sStubX, sStubY = sWX+sdx*sLen, sWY+sdy*sLen
		tStubX, tStubY = tWX+tdx*tLen, tWY+tdy*tLen
	}

	// orthogonal2 (opt-in v2): search a multi-segment obstacle- and
	// crossing-aware route between the two stub points (see
	// orthogonal_search.go). Explicit waypoints / bend keep their
	// existing override semantics, so v2 only replaces the AUTO
	// route; nil (degenerate anchors, oversized grid, unreachable)
	// falls back to the v1 elbow route below.
	var v2Pts [][2]float64
	if c.Routing == "orthogonal2" && c.Bend == nil && len(c.Waypoints) == 0 && len(c.Waypoints3D) == 0 {
		fromID2, _ := ar.Parse(effFrom[ci])
		toID2, _ := ar.Parse(effTo[ci])
		source := RouterAnchor{ID: fromID2, X: sStubX, Y: sStubY, DX: sdx, DY: sdy, Z: srcZ}
		target := RouterAnchor{ID: toID2, X: tStubX, Y: tStubY, DX: tdx, DY: tdy, Z: tgtZ}
		if r.negotiatedSearchBudget != nil && r.negotiatedAuto[ci] {
			v2Pts = routeWithSearchBudget(source, target, obstacles, placedRoutes, true, r.negotiatedSearchBudget)
		} else {
			v2Pts = Route(source, target, obstacles, placedRoutes)
		}
		if c.Elbow == "" && r.negotiatedSearchBudget == nil {
			v2Pts = r.repairProjectedSearch(v2Pts, RouterAnchor{ID: fromID2, X: sStubX, Y: sStubY, DX: sdx, DY: sdy, Z: srcZ}, RouterAnchor{ID: toID2, X: tStubX, Y: tStubY, DX: tdx, DY: tdy, Z: tgtZ})
		}
	}

	var worldPts [][3]float64
	xFirst := math.Abs(sdx) > math.Abs(sdy)
	switch c.Elbow {
	case "xFirst":
		xFirst = true
	case "yFirst":
		xFirst = false
	default:
		// P2 — obstacle-aware elbow: prefer the staircase order whose
		// route tunnels fewer unrelated nodes. Both orders share the
		// same five corners bar the elbow, so we score each against the
		// node footprints with the scorecard kernel.
		srcID, _ := ar.Parse(c.From)
		tgtID, _ := ar.Parse(c.To)
		xPts := [][2]float64{{sWX, sWY}, {sStubX, sStubY}, {tStubX, sStubY}, {tStubX, tStubY}, {tWX, tWY}}
		yPts := [][2]float64{{sWX, sWY}, {sStubX, sStubY}, {sStubX, tStubY}, {tStubX, tStubY}, {tWX, tWY}}
		xHits := RouteTunnels(xPts, srcID, tgtID, routeZ, obstacles)
		yHits := RouteTunnels(yPts, srcID, tgtID, routeZ, obstacles)
		if xHits != yHits {
			xFirst = xHits < yHits
		} else {
			// v4.3 — kill the "tent": in iso, screen-y ∝ (x+y) at a
			// fixed routeZ, so an L whose corner has (x+y) OUTSIDE the
			// endpoints' range projects to a ∧/∨ detour that climbs
			// then plunges. The two elbow orders put the corner at
			// (tStub,sStub) or (sStub,tStub); pick the one whose corner
			// sum stays between the endpoints (monotonic screen-y), and
			// on a tie the one closest to the straight-line midpoint.
			const eps0 = 0.5
			srcSum, tgtSum := sWX+sWY, tWX+tWY
			lo, hi := math.Min(srcSum, tgtSum), math.Max(srcSum, tgtSum)
			cornerXFirst := tStubX + sStubY
			cornerYFirst := sStubX + tStubY
			xIn := cornerXFirst >= lo-eps0 && cornerXFirst <= hi+eps0
			yIn := cornerYFirst >= lo-eps0 && cornerYFirst <= hi+eps0
			if xIn != yIn {
				xFirst = xIn
			} else {
				mid := (srcSum + tgtSum) / 2
				xFirst = math.Abs(cornerXFirst-mid) <= math.Abs(cornerYFirst-mid)
			}
		}
	}
	// v5.1 — z-riser helpers: when an endpoint sits ABOVE the flat
	// routing plane (routeZ = min of both), insert a vertical screen
	// segment at the stub so the connector drops from the elevated
	// node's floating face down to the ground plane, then runs flat.
	// A z-only change projects to a pure-vertical screen line — the
	// iso "up" direction — so the line still reads as orthogonal while
	// hugging the floor for its long run.
	appendRiserSrc := func(pts [][3]float64) [][3]float64 {
		if srcZ > routeZ {
			pts = append(pts, [3]float64{sStubX, sStubY, routeZ})
		}
		return pts
	}
	appendRiserTgt := func(pts [][3]float64) [][3]float64 {
		if tgtZ > routeZ {
			pts = append(pts, [3]float64{tStubX, tStubY, tgtZ})
		}
		return pts
	}
	if len(v2Pts) >= 2 {
		// v2 route found: thread the searched waypoints at routeZ
		// through the same anchor/stub/riser scaffolding v1 uses
		// (v2Pts[0] is the source stub itself — the riser helper
		// already emits it at routeZ when the endpoint floats).
		worldPts = [][3]float64{
			{sWX, sWY, srcZ},
			{sStubX, sStubY, srcZ},
		}
		worldPts = appendRiserSrc(worldPts)
		for _, p := range v2Pts[1:] {
			worldPts = append(worldPts, [3]float64{p[0], p[1], routeZ})
		}
		worldPts = appendRiserTgt(worldPts)
		worldPts = append(worldPts, [3]float64{tWX, tWY, tgtZ})
	} else if xFirst {
		// Source exits along world x → walk x then y.
		worldPts = [][3]float64{
			{sWX, sWY, srcZ},
			{sStubX, sStubY, srcZ},
		}
		worldPts = appendRiserSrc(worldPts)
		worldPts = append(worldPts,
			[3]float64{tStubX, sStubY, routeZ},
			[3]float64{tStubX, tStubY, routeZ},
		)
		worldPts = appendRiserTgt(worldPts)
		worldPts = append(worldPts, [3]float64{tWX, tWY, tgtZ})
	} else {
		// Source exits along world y → walk y then x.
		worldPts = [][3]float64{
			{sWX, sWY, srcZ},
			{sStubX, sStubY, srcZ},
		}
		worldPts = appendRiserSrc(worldPts)
		worldPts = append(worldPts,
			[3]float64{sStubX, tStubY, routeZ},
			[3]float64{tStubX, tStubY, routeZ},
		)
		worldPts = appendRiserTgt(worldPts)
		worldPts = append(worldPts, [3]float64{tWX, tWY, tgtZ})
	}
	// v4.5 — bend: an edge-drag relocates the route's CORNER by a
	// world delta. Rebuild an orthogonal (iso-axis-aligned) path
	// through the moved corner rather than uniformly translating the
	// interior points: the latter leaves the docked endpoints behind,
	// slanting the two end-legs into arbitrary diagonals. Each half is
	// a simple L that leaves/arrives along the part's face normal, so
	// every segment stays on a world axis and the endpoints stay
	// docked. Redundant/degenerate points are collapsed just below.
	if c.Bend != nil && (c.Bend.WX != 0 || c.Bend.WY != 0) {
		baseCX, baseCY := tStubX, sStubY
		if !xFirst {
			baseCX, baseCY = sStubX, tStubY
		}
		cx, cy := baseCX+c.Bend.WX, baseCY+c.Bend.WY
		sAxisX := math.Abs(sdx) >= math.Abs(sdy)
		tAxisX := math.Abs(tdx) >= math.Abs(tdy)
		np := [][3]float64{{sWX, sWY, srcZ}}
		if srcZ > routeZ {
			np = append(np, [3]float64{sWX, sWY, routeZ})
		}
		if sAxisX { // source exits along world x → x-leg then y-leg
			np = append(np, [3]float64{cx, sWY, routeZ})
		} else {
			np = append(np, [3]float64{sWX, cy, routeZ})
		}
		np = append(np, [3]float64{cx, cy, routeZ})
		if tAxisX { // target arrives along world x → y-leg then x-leg
			np = append(np, [3]float64{cx, tWY, routeZ})
		} else {
			np = append(np, [3]float64{tWX, cy, routeZ})
		}
		if tgtZ > routeZ {
			np = append(np, [3]float64{tWX, tWY, routeZ})
		}
		np = append(np, [3]float64{tWX, tWY, tgtZ})
		worldPts = np
	}
	// v4.6 — explicit waypoints supersede the auto route + bend:
	// thread the docked endpoints through the user-set interior
	// corners, inserting an orthogonal corner for any pair that is
	// not axis-aligned (e.g. after a connected node moved) so every
	// segment stays iso-clean.
	if len(c.Waypoints) > 0 {
		np := [][3]float64{{sWX, sWY, srcZ}}
		if srcZ > routeZ {
			np = append(np, [3]float64{sWX + sdx*stub, sWY + sdy*stub, srcZ})
			np = append(np, [3]float64{sWX + sdx*stub, sWY + sdy*stub, routeZ})
		}
		for _, wp := range c.Waypoints {
			np = append(np, [3]float64{wp.WX, wp.WY, routeZ})
		}
		if tgtZ > routeZ {
			np = append(np, [3]float64{tWX - tdx*stub, tWY - tdy*stub, routeZ})
			np = append(np, [3]float64{tWX - tdx*stub, tWY - tdy*stub, tgtZ})
		}
		np = append(np, [3]float64{tWX, tWY, tgtZ})
		worldPts = orthoThread(np)
	}
	if len(c.Waypoints3D) > 0 {
		np := [][3]float64{{sWX, sWY, srcZ}}
		for _, wp := range c.Waypoints3D {
			np = append(np, [3]float64{wp.WX, wp.WY, wp.WZ})
		}
		np = append(np, [3]float64{tWX, tWY, tgtZ})
		worldPts = OrthogonalThread3D(np)
	}
	if len(r.negotiatedWorld) >= 2 {
		worldPts = append([][3]float64(nil), r.negotiatedWorld...)
		for _, p := range worldPts {
			x, y := project(p[0], p[1], p[2])
			points := [2]float64{x + tx, y + ty}
			pts = append(pts, points)
			routeScreen = append(routeScreen, points)
			routeWorld = append(routeWorld, [2]float64{p[0], p[1]})
		}
		return IsoPath{Points: pts, RouteWorld: routeWorld, RouteScreen: routeScreen, World3D: worldPts}, true
	}
	// v1.6 — if every waypoint shares the same world x OR the same
	// world y, the L-shape has degenerated to a single iso-axis line.
	// Emit just (source, target) so the path doesn't render multiple
	// collinear bends (which look like a thicker line at line joints).
	const eps = 0.01
	// v5.0 — track allSameZ so we don't collapse paths that have
	// z-riser segments (z-only changes are valid vertical screen lines).
	allSameX, allSameY, allSameZ := true, true, true
	for _, p := range worldPts[1:] {
		if math.Abs(p[0]-worldPts[0][0]) > eps {
			allSameX = false
		}
		if math.Abs(p[1]-worldPts[0][1]) > eps {
			allSameY = false
		}
		if math.Abs(p[2]-worldPts[0][2]) > eps {
			allSameZ = false
		}
	}
	if len(c.Waypoints3D) == 0 && (allSameX || allSameY) && allSameZ {
		x1, y1 := project(worldPts[0][0], worldPts[0][1], worldPts[0][2])
		last := worldPts[len(worldPts)-1]
		x2, y2 := project(last[0], last[1], last[2])
		pts = append(pts, [2]float64{x1 + tx, y1 + ty})
		pts = append(pts, [2]float64{x2 + tx, y2 + ty})
		routeWorld = [][2]float64{{worldPts[0][0], worldPts[0][1]}, {last[0], last[1]}}
		routeScreen = [][2]float64{{x1 + tx, y1 + ty}, {x2 + tx, y2 + ty}}
		if collect {
			world3D = [][3]float64{worldPts[0], last}
		}
		return IsoPath{Points: pts, RouteWorld: routeWorld, RouteScreen: routeScreen, World3D: world3D}, true
	}
	// v3.1 despike: stub-driven waypoints can walk an axis one way
	// and immediately back (hub→diagonal-neighbour cases), which
	// renders as a doubled line / hook. Collapse any waypoint whose
	// outgoing segment reverses its incoming segment's direction.
	for changed := len(c.Waypoints3D) == 0; changed; {
		changed = false
		for i := 1; i < len(worldPts)-1; i++ {
			inX, inY := worldPts[i][0]-worldPts[i-1][0], worldPts[i][1]-worldPts[i-1][1]
			outX, outY := worldPts[i+1][0]-worldPts[i][0], worldPts[i+1][1]-worldPts[i][1]
			if math.Abs(worldPts[i][2]-worldPts[i-1][2]) > eps || math.Abs(worldPts[i+1][2]-worldPts[i][2]) > eps {
				continue // a vertical riser must not be collapsed by its XY shadow
			}
			if (inX*outX < 0 && math.Abs(inY)+math.Abs(outY) < eps) ||
				(inY*outY < 0 && math.Abs(inX)+math.Abs(outX) < eps) {
				worldPts = append(worldPts[:i], worldPts[i+1:]...)
				changed = true
				break
			}
		}
	}

	// Drop coincident consecutive waypoints so straight-shot
	// connectors don't emit zero-length segments.
	for _, p := range worldPts {
		x, y := project(p[0], p[1], p[2])
		sx, sy := x+tx, y+ty
		if n := len(pts); n > 0 &&
			math.Abs(pts[n-1][0]-sx) < eps && math.Abs(pts[n-1][1]-sy) < eps {
			continue
		}
		pts = append(pts, [2]float64{sx, sy})
		routeWorld = append(routeWorld, [2]float64{p[0], p[1]})
		routeScreen = append(routeScreen, [2]float64{sx, sy})
		if collect {
			world3D = append(world3D, p)
		}
	}

	return IsoPath{Points: pts, RouteWorld: routeWorld, RouteScreen: routeScreen, World3D: world3D}, true
}

// orthoThread inserts an L corner between any consecutive pair of world
// points that differ in BOTH the x and y axes, so the rendered polyline is
// always iso-axis-aligned (every segment ±30° or vertical in screen). Used
// to thread an edge's endpoints through user-set waypoints even if a moved
// node left a pair off-axis.
func orthoThread(p [][3]float64) [][3]float64 {
	const eps = 0.01
	out := make([][3]float64, 0, len(p)*2)
	out = append(out, p[0])
	for i := 1; i < len(p); i++ {
		a, b := out[len(out)-1], p[i]
		if math.Abs(b[0]-a[0]) > eps && math.Abs(b[1]-a[1]) > eps {
			out = append(out, [3]float64{b[0], a[1], a[2]}) // x-first corner
		}
		out = append(out, b)
	}
	return out
}

// BezierRouteSamples preserves the historical pre-clip scorecard's sample
// count. Its error is scale-dependent; it is NOT an exact final curve or a
// visibility oracle. Drawing retains the emitted quadratic's actual controls.
const BezierRouteSamples = 16

// sampleBezierRoute converts a drawn bezier connector into parallel
// screen/world polylines. pts is the emitted screen geometry ([start, ctrl,
// end] for the quadratic, or [start, end] when the chord degenerated); the
// world track is recovered by inverse-projecting each sample at a z that
// interpolates linearly between the two anchors' world heights (the same
// linear-z ruling that makes a straight world segment project to the drawn
// straight screen segment).
func sampleBezierRoute(pts [][2]float64, srcZ, tgtZ, tx, ty float64) (screen, world [][2]float64) {
	if len(pts) < 2 {
		return nil, nil
	}
	if len(pts) != 3 {
		// Degenerate chord: the injector drew a straight polyline.
		pts = [][2]float64{pts[0], pts[len(pts)-1]}
		for _, t := range []float64{0, 1} {
			p := pts[int(t)]
			wz := srcZ + t*(tgtZ-srcZ)
			wx, wy := geometry.IsoUnproject(p[0]-tx, p[1]-ty, wz)
			screen = append(screen, p)
			world = append(world, [2]float64{wx, wy})
		}
		return screen, world
	}
	p0, c, p2 := pts[0], pts[1], pts[2]
	for k := 0; k <= BezierRouteSamples; k++ {
		t := float64(k) / BezierRouteSamples
		mt := 1 - t
		sx := mt*mt*p0[0] + 2*t*mt*c[0] + t*t*p2[0]
		sy := mt*mt*p0[1] + 2*t*mt*c[1] + t*t*p2[1]
		wz := srcZ + t*(tgtZ-srcZ)
		wx, wy := geometry.IsoUnproject(sx-tx, sy-ty, wz)
		screen = append(screen, [2]float64{sx, sy})
		world = append(world, [2]float64{wx, wy})
	}
	return screen, world
}
