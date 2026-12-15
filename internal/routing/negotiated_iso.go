package routing

import (
	"math"
	"reflect"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func automaticNegotiated(c *model.Connector) bool {
	_, _, a := model.SplitConnectorRef(c.From)
	_, _, b := model.SplitConnectorRef(c.To)
	return !a && !b && c.Bend == nil && c.Elbow == "" && len(c.Waypoints) == 0 && len(c.Waypoints3D) == 0 && (c.Routing == "orthogonal" || c.Routing == "orthogonal2" || c.Routing == "")
}
func routeWidth(c *model.Connector) float64 {
	if c.Stroke != nil && c.Stroke.Width != nil && *c.Stroke.Width > 0 {
		return *c.Stroke.Width
	}
	return 1.4
}

// prepareNegotiated computes the complete solution before emitting any edge.
// Resolve still returns connections in authored order, with the same clipping
// and segment provenance as ordinary paths.
func (r *IsoRouter) PrepareNegotiated(conns []*model.Connector, infos []scene.PartInfo, canvas *model.Canvas, source ConnectorTextBodySource) {
	if canvas == nil || canvas.Routing != "negotiated" {
		return
	}
	if len(conns) > 64 || len(infos) > 128 {
		r.Negotiation = &RoutingReport{Policy: "negotiated", Status: "budget-exhausted", Exhausted: true, Budget: negotiatedWorkLimit}
		return
	}
	r.allocateNegotiatedPorts(conns)
	r.negotiatedSearchBudget = &routeSearchBudget{limit: 2_000_000}
	var regions []geometry.ScreenRegion
	var owners []string
	var boxes []geometry.ScreenRect
	allRects := PartScreenRects(infos)
	for pi, p := range infos {
		if !p.IsSubstrate {
			reg := PartBodyRegion(p, r.Anchors.Tx, r.Anchors.Ty)
			regions = append(regions, reg)
			owners = append(owners, p.Id)
			boxes = append(boxes, allRects[pi])
		}
	}
	keys := RouteKeys(conns)
	previous := model.CanvasRoutePreferences(canvas)
	fingerprint := isoRoutingIdentity(conns, infos, canvas)
	frozen := len(previous) > 0
	for i, c := range conns {
		if automaticNegotiated(c) {
			p, ok := previous[keys[i]]
			frozen = frozen && ok && model.ValidRoutePreference(p) && p.Projection == "iso" && validReplay(p) && p.SceneHash == replayHash(fingerprint, p)
		}
	}
	paths := make([][]IsoPath, len(conns))
	refs := make([][][2]string, len(conns))
	reqs := make([]negotiatedRequest, len(conns))
	baseline := *r
	// Global negotiation replaces repeated per-edge all-pairs simplification.
	baseline.disableSimplify = true
	baseline.srcIndex, baseline.tgtIndex = map[string]int{}, map[string]int{}
	var allWorld [][][2]float64
	for i, c := range conns {
		p, _ := baseline.Resolve(i, c, true, true)
		paths[i] = []IsoPath{p}
		refs[i] = [][2]string{{r.From[i], r.To[i]}}
		allWorld = append(allWorld, p.RouteWorld)
	}
	for i, c := range conns {
		appendPath := func(p IsoPath, from, to string) {
			if len(p.Points) < 2 {
				return
			}
			for _, old := range paths[i] {
				if reflect.DeepEqual(old.Points, p.Points) {
					return
				}
			}
			paths[i] = append(paths[i], p)
			refs[i] = append(refs[i], [2]string{from, to})
		}
		makePath := func(from, to string, waypoints [][3]float64, search bool, elbow string, lane float64, replay bool) IsoPath {
			router := *r
			router.disableSimplify = true
			router.srcIndex, router.tgtIndex = map[string]int{}, map[string]int{}
			router.From = append([]string(nil), r.From...)
			router.To = append([]string(nil), r.To...)
			router.From[i], router.To[i] = from, to
			router.negotiatedShifts = append([][2]float64(nil), r.negotiatedShifts...)
			sx, sy := r.Anchors.Exit(from)
			tx, ty := r.Anchors.Exit(to)
			sign := 1.0
			if sx*tx+sy*ty < 0 {
				sign = -1
			}
			router.negotiatedShifts[i][0] += lane
			router.negotiatedShifts[i][1] += lane * sign

			router.placedRoutes = nil
			router.placedVisible = nil
			for j, w := range allWorld {
				if j != i {
					router.placedRoutes = append(router.placedRoutes, w)
				}
			}
			cc := *c
			cc.Elbow = elbow
			if search {
				router.obstacles = r.negotiatedObstacles(infos, from, to)
				cc.Routing = "orthogonal2"
			} else {
				cc.Routing = "orthogonal"
			}
			if replay {
				router.negotiatedWorld = waypoints
				router.negotiatedPreserveCorners = previous[keys[i]].PreserveCorners
			} else if len(waypoints) > 2 {
				cc.Waypoints3D = nil
				for _, p := range waypoints[1 : len(waypoints)-1] {
					cc.Waypoints3D = append(cc.Waypoints3D, model.WorldPoint{WX: p[0], WY: p[1], WZ: p[2]})
				}
			}
			path, _ := router.Resolve(i, &cc, true, true)
			return path
		}
		req := negotiatedRequest{Width: routeWidth(c), Frozen: frozen}
		var corridorBodies []geometry.ScreenRegion
		for j, id := range owners {
			if id != model.ConnectorTarget(c.From) && id != model.ConnectorTarget(c.To) {
				corridorBodies = append(corridorBodies, regions[j])
			}
		}
		pitch := (routeWidth(c) + 8) * readingRouteScale(canvas, boxes)
		block := LayoutConnectorText(c, 13)
		measure := func(p IsoPath) negotiatedCandidate {
			candidate := negotiatedCandidate{Points: p.Points, Bends: geometry.PlanBends(p.RouteWorld), Length: geometry.PlanLen(p.Points)}

			// World tunnels and projected silhouettes are separate hard observations.
			candidate.Physical = RouteTunnels(p.RouteWorld, model.ConnectorTarget(c.From), model.ConnectorTarget(c.To), math.Min(r.Anchors.BaseZ(r.From[i]), r.Anchors.BaseZ(r.To[i])), r.obstacles)
			strokes := ConnectorTextStrokes(i, p.Points, p.Curved, routeWidth(c))
			for j, region := range regions {
				id := owners[j]
				box := boxes[j]
				for si, stroke := range strokes {
					// Only the terminal contact cap may touch its own body.
					trim := func(a, b [2]float64) [2]float64 {
						d := math.Hypot(b[0]-a[0], b[1]-a[1])
						if d == 0 {
							return b
						}
						f := math.Min(1, (routeWidth(c)+.1)/d)
						return [2]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
					}
					if si == 0 && id == model.ConnectorTarget(c.From) {
						stroke.A = trim(stroke.A, stroke.B)
					}
					if si == len(strokes)-1 && id == model.ConnectorTarget(c.To) {
						stroke.B = trim(stroke.B, stroke.A)
					}
					pad := stroke.Radius + .03
					if math.Max(stroke.A[0], stroke.B[0])+pad < box.X0 || math.Min(stroke.A[0], stroke.B[0])-pad > box.X1 || math.Max(stroke.A[1], stroke.B[1])+pad < box.Y0 || math.Min(stroke.A[1], stroke.B[1])-pad > box.Y1 {
						continue
					}
					hull := geometry.SegmentSquareSweep(nil, stroke.A, stroke.B, stroke.Radius+.03, stroke.Radius+.03)
					if geometry.RegionIntersectionArea(geometry.ScreenRegion{hull}, region) > .01 {
						candidate.Physical++
						break
					}
				}
				if c.Arrow == "triangle" && len(p.Points) >= 2 && id != model.ConnectorTarget(c.To) {
					tip := p.Points[len(p.Points)-1]
					radius := 2 * (6 + routeWidth(c))
					if tip[0]+radius < box.X0 || tip[0]-radius > box.X1 || tip[1]+radius < box.Y0 || tip[1]-radius > box.Y1 {
						continue
					}
					arrow := geometry.ConnectorArrowTriangle(tip, p.Points[len(p.Points)-2], routeWidth(c))
					if geometry.RegionIntersectionArea(geometry.ScreenRegion{arrow}, region) > .01 {
						candidate.Physical++
					}
				}
			}
			if strings.TrimSpace(c.Label) != "" {

				_, _, clear := ConnectorTextPosition(p.Points, p.Curved, block.Width, block.Height, boxes)
				if !clear {
					candidate.Labels++
				}
			}
			return candidate
		}
		reuse := false
		if automaticNegotiated(c) {
			if pref, ok := previous[keys[i]]; ok && pref.From == c.From && pref.To == c.To && pref.Projection == "iso" && model.ValidRoutePreference(pref) {
				world := append([][3]float64(nil), pref.World...)
				source, target := r.anchorOrigin(pref.SourceAnchor), r.anchorOrigin(pref.TargetAnchor)
				// A changed anchor requires a new path. Moving just the endpoint
				// can leave a previous lane outside a resized face.
				if source == pref.SourceOrigin && target == pref.TargetOrigin && validReplay(pref) {
					p := makePath(pref.SourceAnchor, pref.TargetAnchor, world, false, "", 0, true)
					if len(p.Points) >= 2 {
						observed := measure(p)
						if frozen || observed.Physical == 0 && observed.Labels == 0 {
							// Preserve an unaffected edge as a fixed constraint. Newly
							// obstructed routes remain free to negotiate around it.
							paths[i] = []IsoPath{p}
							refs[i] = [][2]string{{pref.SourceAnchor, pref.TargetAnchor}}
							reuse = true
						} else {
							appendPath(p, pref.SourceAnchor, pref.TargetAnchor)
						}
					}
				}

			}
		}
		if automaticNegotiated(c) && !frozen && !reuse {
			from, to := r.From[i], r.To[i]
			appendPath(makePath(from, to, nil, true, "", 0, false), from, to)
			for _, elbow := range []string{"xFirst", "yFirst"} {
				appendPath(makePath(from, to, nil, false, elbow, 0, false), from, to)
			}
			for _, lane := range []float64{-12, 12, -24, 24} {
				appendPath(makePath(from, to, nil, false, "", lane, false), from, to)
			}
			if world := paths[i][0].World3D; len(world) >= 2 {
				sx, sy := r.Anchors.Exit(from)
				tx, ty := r.Anchors.Exit(to)
				for _, way := range channelAlternatives(world[0], world[len(world)-1], sx, sy, tx, ty, r.negotiatedObstacles(infos, from, to)) {
					appendPath(makePath(from, to, way, false, "", 0, true), from, to)
				}
			}
			// Joint source/target face alternatives, including perpendicular exits.
			source, target := r.anchorOrigin(from), r.anchorOrigin(to)
			sx, tx, sy, ty := "right", "left", "front", "back"
			if target[0] < source[0] {
				sx, tx = tx, sx
			}
			if target[1] < source[1] {
				sy, ty = ty, sy
			}
			for _, fs := range []string{sx, sy} {
				for _, ts := range []string{tx, ty} {
					f, t := c.From+"."+fs, c.To+"."+ts
					for _, elbow := range []string{"xFirst", "yFirst"} {
						appendPath(makePath(f, t, nil, false, elbow, 0, false), f, t)
					}
				}
			}
			// Outward corridors are generated from geometry, never from sample IDs.
			for _, side := range []string{"left", "right", "front", "back"} {
				f, t := c.From+"."+side, c.To+"."+side
				appendPath(makePath(f, t, nil, false, "", 0, false), f, t)
				source, target := r.anchorOrigin(f), r.anchorOrigin(t)
				dx, dy := r.Anchors.Exit(f)
				leads := []float64{24, 48}
				// Long labels need enough space for half their projected
				// footprint on each side of an inline anchor, plus the arrow.
				if strings.TrimSpace(c.Label) != "" {
					reach := block.Width*.87 + block.Height*.5 + 2*pitch
					leads = append(leads, reach, reach*1.5)
				}
				for _, lead := range leads {
					a, b := source, target
					if dx != 0 {
						a[0] = math.Max(source[0], target[0]) + lead
						if dx < 0 {
							a[0] = math.Min(source[0], target[0]) - lead
						}
						b[0] = a[0]
					}
					if dy != 0 {
						a[1] = math.Max(source[1], target[1]) + lead
						if dy < 0 {
							a[1] = math.Min(source[1], target[1]) - lead
						}
						b[1] = a[1]
					}
					world := [][3]float64{source, a, b, target}
					appendPath(makePath(f, t, world, false, "", 0, false), f, t)
				}
			}
		}
		// Expand clear trunks into adjacent lanes after the first pass. Keep
		// both docks fixed, moving only interior runs between turns.
		expanded := 0
		for k := 0; k < len(paths[i]); k++ {
			p := paths[i][k]
			candidate := measure(p)
			if pref, ok := previous[keys[i]]; ok && pref.Projection == "iso" && pref.From == c.From && pref.To == c.To && model.ValidRoutePreference(pref) && validReplay(pref) {
				req.Saved = true
				candidate.Preferred = reflect.DeepEqual(pref.World, p.World3D) && refs[i][k][0] == pref.SourceAnchor && refs[i][k][1] == pref.TargetAnchor
			}
			req.Candidates = append(req.Candidates, candidate)
			if !reuse && !frozen && automaticNegotiated(c) && candidate.Physical == 0 && expanded < 4 && len(p.World3D) >= 4 {
				if lanes := adjacentTrunks(p.World3D, math.Max(16, pitch*1.2)); len(lanes) > 0 {
					expanded++
					for _, lane := range lanes {
						f, t := refs[i][k][0], refs[i][k][1]
						appendPath(makePath(f, t, lane, false, "", 0, true), f, t)
					}
				}
			}
		}
		// Prune physically dominated alternatives before joint search. Preserve
		// the original route at index zero for baseline reporting.
		minHits := req.Candidates[0].Physical
		for _, candidate := range req.Candidates {
			minHits = min(minHits, candidate.Physical)
		}
		count := 1
		for k := 1; k < len(req.Candidates); k++ {
			cand := req.Candidates[k]
			if cand.Physical > minHits && !cand.Preferred {
				continue
			}
			req.Candidates[count], paths[i][count], refs[i][count] = cand, paths[i][k], refs[i][k]
			count++
		}
		req.Candidates, paths[i], refs[i] = req.Candidates[:count], paths[i][:count], refs[i][:count]
		for k := range req.Candidates {
			cand := &req.Candidates[k]
			cand.Corridors = candidateCorridors(cand.Points, pitch, corridorBodies)
		}
		reqs[i] = req
	}
	selected, report := solveWithLabels(reqs, func(choice []int) []int {
		var requests []ConnectorTextRequest
		var strokes []ConnectorTextStroke
		var obstacles []ConnectorTextObstacle
		for i, k := range choice {
			c, p := conns[i], paths[i][k]
			pts := SvgPoints(p.Points)
			width := geometry.SvgCoord(routeWidth(c))
			strokes = append(strokes, ConnectorTextStrokes(i, pts, p.Curved, width)...)
			obstacles = append(obstacles, ConnectorTextStrokeObstacles(i, pts, p.Curved, width)...)
			if c.Arrow == "triangle" && len(pts) >= 2 {
				arrow := SvgPoints(geometry.ConnectorArrowTriangle(p.Points[len(pts)-1], p.Points[len(pts)-2], routeWidth(c)))
				b := geometry.RegionBounds(geometry.ScreenRegion{arrow})
				obstacles = append(obstacles, ConnectorTextObstacle{Owner: -1, Rect: geometry.ScreenRect{X0: b.X0, Y0: b.Y0, X1: b.X1, Y1: b.Y1}})
			}
			if strings.TrimSpace(c.Label) != "" && len(pts) >= 2 {
				requests = append(requests, ConnectorTextRequest{Index: i, C: c, Block: LayoutConnectorText(c, 13), Points: pts, Curved: p.Curved})
			}
		}
		placements := ResolveConnectorText(requests, boxes, nil, obstacles, strokes)
		if source != nil {
			RefineConnectorTextBodies(placements, requests, nil, obstacles, strokes, source)
		}
		RefineConnectorTextJoint(placements, requests, boxes, nil, obstacles, strokes, source)
		RefineModelConnectorText(placements, requests, nil, obstacles, strokes, source)
		var failures []int
		for i, p := range placements {
			if !p.Clear {
				failures = append(failures, requests[i].Index)
			}
		}
		return failures
	})
	report.Corridors = corridorReport(reqs, selected)
	report.Preferences = map[string]model.RoutePreference{}
	r.negotiated = make([]IsoPath, len(conns))
	for i, k := range selected {
		r.negotiated[i] = paths[i][k]
		r.From[i], r.To[i] = refs[i][k][0], refs[i][k][1]
		if automaticNegotiated(conns[i]) {
			saved := model.RoutePreference{PreserveCorners: paths[i][k].preserveCorners, SceneHash: fingerprint, From: conns[i].From, To: conns[i].To, Projection: "iso", SourceAnchor: r.From[i], TargetAnchor: r.To[i], World: paths[i][k].World3D, SourceOrigin: r.anchorOrigin(r.From[i]), TargetOrigin: r.anchorOrigin(r.To[i])}
			saved.SceneHash = replayHash(fingerprint, saved)
			report.Preferences[keys[i]] = saved
		}
	}
	report.SearchOperations = r.negotiatedSearchBudget.used
	report.SearchBudget = r.negotiatedSearchBudget.limit
	if r.negotiatedSearchBudget.exhausted {
		report.Exhausted = true
		report.Status = "budget-exhausted"
	}
	r.Negotiation = report
}
func (r *IsoRouter) allocateNegotiatedPorts(conns []*model.Connector) {
	r.negotiatedShifts = make([][2]float64, len(conns))
	r.negotiatedAuto = make([]bool, len(conns))
	type endpoint struct {
		i, end int
		order  float64
		ref    string
	}
	buckets := map[string][]endpoint{}
	for i, c := range conns {
		if !automaticNegotiated(c) {
			continue
		}
		r.negotiatedAuto[i] = true
		for end := 0; end < 2; end++ {
			ref, other := r.From[i], r.To[i]
			if end == 1 {
				ref, other = other, ref
			}
			x, y, _, ok := r.Anchors.World(other)
			if !ok {
				continue
			}
			dx, dy := r.Anchors.Exit(ref)
			order := -dy*x + dx*y
			buckets[r.Anchors.SideKey(ref)] = append(buckets[r.Anchors.SideKey(ref)], endpoint{i, end, order, ref})
		}
	}
	for _, group := range buckets {
		sort.SliceStable(group, func(i, j int) bool { return group[i].order < group[j].order })
		gap := Router2ChannelW(r.Anchors, group[0].ref, len(group))
		for rank, e := range group {
			r.negotiatedShifts[e.i][e.end] = (float64(rank) - float64(len(group)-1)/2) * gap
		}
	}
}

func (r *IsoRouter) anchorOrigin(ref string) [3]float64 {
	x, y, z, _ := r.Anchors.World(ref)
	return [3]float64{x, y, z}
}
