package routing

import (
	"math"
	"slices"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

// Joint placement is an optional bounded improvement after the complete old
// arrangement (including body refinement) has settled. Clear labels are fixed.
// Every variable can retain its exact blocked placement or choose a fully clear
// Route position. A changed pill must clear even the unchanged blocked pills.
// Thus partial solutions cannot buy a gain by moving a remaining obstruction.
// Budgets bound geometry work/search, not elapsed time or mathematical feasibility.
type ConnectorTextJointBudget struct {
	Roots, Checks int
}

type ConnectorTextJointChoice struct {
	Placement ConnectorTextPlacement
	Distance  float64
}

func ConnectorTextJointCandidates(req ConnectorTextRequest, old ConnectorTextPlacement, boxes []geometry.ScreenRect, strokes []ConnectorTextStroke, budget *ConnectorTextJointBudget, regions ...geometry.ScreenRegion) []ConnectorTextJointChoice {
	if len(req.Points) < 2 || req.Curved && len(req.Points) != 3 {
		return nil
	}
	segments := len(req.Points) - 1
	if req.Curved {
		segments = 1
	}
	work := 4*len(boxes) + 8*len(strokes) + 2
	if segments > budget.Roots/work {
		return nil
	}
	budget.Roots -= segments * work
	var polygons geometry.ScreenRegion
	storage := make([][2]float64, 0, 8*len(strokes))
	for _, stroke := range strokes {
		start := len(storage)
		storage = stroke.AppendForbidden(storage, req.Block.Width, req.Block.Height)
		polygons = append(polygons, storage[start:len(storage)])
	}
	total := 1.
	if !req.Curved {
		total = geometry.PlanLen(req.Points)
	}
	seen := map[geometry.ScreenRect]bool{}
	width, height := geometry.SvgCoord(req.Block.Width), geometry.SvgCoord(req.Block.Height)
	var interiors geometry.ScreenRegion
	if len(regions) > 0 {
		interiors = regions[0]
	}
	var out []ConnectorTextJointChoice
	search := func(ax, bx, cx, ay, by, cy, walked, length float64) {
		// Merge actual forbidden intervals before enumerating candidates.
		// Infinite support-line cuts alone produce many interior subdivisions
		// that all represent the same blocked corridor.
		var spans []ConnectorTextBlockedSpan
		for _, b := range boxes {
			x0, x1 := b.X0-req.Block.Width/2-6.03, b.X1+req.Block.Width/2+6.03
			y0, y1 := b.Y0-req.Block.Height/2-6.03, b.Y1+req.Block.Height/2+6.03
			poly := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
			spans = ConnectorTextBlockedIntervals(spans, poly[:], 0, ax, bx, cx, ay, by, cy)
		}
		for _, poly := range polygons {
			spans = ConnectorTextBlockedIntervals(spans, poly, 0, ax, bx, cx, ay, by, cy)
		}
		IndexConnectorTextSpans(spans)
		var free [][2]float64
		end := 0.
		for _, span := range spans {
			if span.Lo >= end {
				free = append(free, [2]float64{end, span.Lo})
			}
			end = math.Max(end, span.Hi)
		}
		if end <= 1 {
			free = append(free, [2]float64{end, 1})
		}
		preferred := .5
		if length > 0 {
			preferred = (total/2 - walked) / length
		}
		for _, span := range free {
			lo, hi := span[0], span[1]
			// Interval ends let neighboring labels share a corridor instead
			// of each reserving its middle. Interior alternatives retain room
			// for three or more labels; this finite domain is not a complete
			// solver of continuous multi-label packing.
			for _, t := range []float64{math.Max(lo, math.Min(hi, preferred)), lo, hi, (lo + hi) / 2, lo + (hi-lo)/4, hi - (hi-lo)/4} {
				if budget.Checks <= 0 {
					return
				}
				x, y := (ax*t+bx)*t+cx, (ay*t+by)*t+cy
				left, top := geometry.SvgCoord(x-req.Block.Width/2), geometry.SvgCoord(y-req.Block.Height/2)
				box := geometry.ScreenRect{X0: left, Y0: top, X1: left + width, Y1: top + height}
				if seen[box] {
					continue
				}
				seen[box] = true
				hit, checked := connectorTextCollisionWorkInRegions(box, boxes, strokes, interiors)
				budget.Checks -= max(1, checked)
				if hit >= 0 {
					continue
				}
				out = append(out, ConnectorTextJointChoice{ConnectorTextPlacement{x, y, true, box}, math.Hypot(x-old.X, y-old.Y)})
			}
		}
	}
	if req.Curved {
		p, q, r := req.Points[0], req.Points[1], req.Points[2]
		search(p[0]-2*q[0]+r[0], 2*(q[0]-p[0]), p[0], p[1]-2*q[1]+r[1], 2*(q[1]-p[1]), p[1], 0, 1)
	} else {
		walked := 0.
		for i := 1; i < len(req.Points) && budget.Checks > 0; i++ {
			p, q := req.Points[i-1], req.Points[i]
			length := math.Hypot(q[0]-p[0], q[1]-p[1])
			search(0, q[0]-p[0], p[0], 0, q[1]-p[1], p[1], walked, length)
			walked += length
		}
	}
	slices.SortStableFunc(out, func(a, b ConnectorTextJointChoice) int {
		if a.Distance < b.Distance {
			return -1
		}
		if a.Distance > b.Distance {
			return 1
		}
		return 0
	})
	return out
}

func RefineConnectorTextJoint(positions []ConnectorTextPlacement, requests []ConnectorTextRequest, bodies, legacyPills []geometry.ScreenRect, obstacles []ConnectorTextObstacle, strokes []ConnectorTextStroke, source ConnectorTextBodySource) {
	blocked := 0
	for _, p := range positions {
		if !p.Clear {
			blocked++
		}
	}
	if blocked < 2 || source == nil || len(legacyPills) > 0 {
		return
	}
	static := append(append([]geometry.ScreenRect(nil), bodies...), legacyPills...)
	for _, o := range obstacles {
		if o.Owner < 0 {
			static = append(static, o.Rect)
		}
	}
	for _, p := range positions {
		if p.Clear {
			static = append(static, p.Box)
		}
	}
	budget := ConnectorTextJointBudget{Roots: 8192, Checks: 65536}
	domains := make([][]ConnectorTextJointChoice, len(positions))
	var content ConnectorTextBodies
	loaded := false
	other := make([]ConnectorTextStroke, 0, len(strokes))
	for i, req := range requests {
		if positions[i].Clear {
			continue
		}
		other = other[:0]
		for _, s := range strokes {
			if s.Owner != req.Index {
				other = append(other, s)
			}
		}
		domains[i] = ConnectorTextJointCandidates(req, positions[i], static, other, &budget)
		if len(domains[i]) > 0 && !loaded {
			var ok bool
			content, ok = source()
			if !ok {
				return
			}
			loaded = true
		}
		// AABB clearance alone says nothing about text overhangs or effects.
		// Keep the old capability fallback and independently protect measured
		// body/content geometry before offering a candidate to the solver.
		beforeContent := len(domains[i])
		domains[i] = slices.DeleteFunc(domains[i], func(c ConnectorTextJointChoice) bool {
			if budget.Checks <= 0 {
				return true
			}
			hit, checked := connectorTextCollisionWorkInRegions(c.Placement.Box, nil, content.Borders, content.Interiors)
			budget.Checks -= max(1, checked)
			return hit >= 0
		})
		if len(domains[i]) < beforeContent && budget.Checks > 0 {
			// Body outlines/content can cut a little further into a free AABB
			// corridor. Rebuild its real boundaries instead of just discarding
			// endpoint choices and losing an otherwise usable narrow slot.
			withBody := append(append([]ConnectorTextStroke(nil), other...), content.Borders...)
			more := ConnectorTextJointCandidates(req, positions[i], static, withBody, &budget, content.Interiors)
			for _, c := range more {
				if !slices.ContainsFunc(domains[i], func(p ConnectorTextJointChoice) bool { return p.Placement.Box == c.Placement.Box }) {
					domains[i] = append(domains[i], c)
				}
			}
			slices.SortStableFunc(domains[i], func(a, b ConnectorTextJointChoice) int {
				if a.Distance < b.Distance {
					return -1
				}
				if a.Distance > b.Distance {
					return 1
				}
				return 0
			})
		}
	}
	// Requests without a candidate remain fixed obstacles. Propagate that
	// fact before building components; no candidate may borrow their slots.
	for again := true; again; {
		again = false
		for i, domain := range domains {
			if len(domain) == 0 {
				continue
			}
			domains[i] = slices.DeleteFunc(domain, func(c ConnectorTextJointChoice) bool {
				for j, p := range positions {
					if j != i && !p.Clear && len(domains[j]) == 0 && geometry.Collides(c.Placement.Box, []geometry.ScreenRect{p.Box}) {
						return true
					}
				}
				return false
			})
			again = again || len(domains[i]) == 0
		}
	}
	// Conservative domain bounds split independent components cheaply. They
	// only determine work grouping, never certify a placement as clear.
	bounds := make([]geometry.ScreenRect, len(positions))
	for i, domain := range domains {
		bounds[i] = positions[i].Box
		for _, c := range domain {
			b := c.Placement.Box
			bounds[i] = geometry.ScreenRect{X0: math.Min(bounds[i].X0, b.X0), Y0: math.Min(bounds[i].Y0, b.Y0), X1: math.Max(bounds[i].X1, b.X1), Y1: math.Max(bounds[i].Y1, b.Y1)}
		}
	}
	visited := make([]bool, len(positions))
	searchBudget := 65536
	for root, domain := range domains {
		if visited[root] || len(domain) == 0 {
			continue
		}
		component := []int{root}
		visited[root] = true
		for head := 0; head < len(component); head++ {
			for j := range positions {
				if !visited[j] && len(domains[j]) > 0 && geometry.Collides(bounds[component[head]], []geometry.ScreenRect{bounds[j]}) {
					visited[j] = true
					component = append(component, j)
				}
			}
		}
		SolveConnectorTextJointComponent(positions, domains, component, &searchBudget)
	}
}

func SolveConnectorTextJointComponent(positions []ConnectorTextPlacement, domains [][]ConnectorTextJointChoice, component []int, budget *int) {
	// Fewest alternatives first tends to reserve narrow corridors before
	// flexible routes. Stable ordering makes equal candidates deterministic.
	slices.SortStableFunc(component, func(a, b int) int { return len(domains[a]) - len(domains[b]) })
	current := make([]ConnectorTextPlacement, len(component))
	best := make([]ConnectorTextPlacement, len(component))
	for i, index := range component {
		best[i] = positions[index]
	}
	bestCount, bestDistance := 0, math.Inf(1)
	var search func(int, int, float64)
	search = func(depth, count int, distance float64) {
		if *budget <= 0 || count+len(component)-depth < bestCount || count+len(component)-depth == bestCount && distance >= bestDistance {
			return
		}
		*budget--
		if depth == len(component) {
			if count > bestCount || count == bestCount && distance < bestDistance {
				copy(best, current)
				bestCount, bestDistance = count, distance
			}
			return
		}
		index := component[depth]
		try := func(p ConnectorTextPlacement, extra float64) {
			for j := 0; j < depth; j++ {
				*budget--
				if *budget <= 0 || (p.Clear || current[j].Clear) && geometry.Collides(p.Box, []geometry.ScreenRect{current[j].Box}) {
					return
				}
			}
			current[depth] = p
			nextCount := count
			if p.Clear {
				nextCount++
			}
			search(depth+1, nextCount, distance+extra)
		}
		for _, c := range domains[index] {
			if *budget <= 0 {
				break
			}
			try(c.Placement, c.Distance)
		}
		try(positions[index], 0)
	}
	search(0, 0, 0)
	if bestCount == 0 {
		return
	}
	for i, index := range component {
		positions[index] = best[i]
	}
}
