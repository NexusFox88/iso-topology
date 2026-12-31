package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Work in a parallel plane just below the card tops. The inverse projection
// gives two orthogonal search axes; clipping uses the actual painted outline.
type readingPoint = [2]float64
type readingBody struct {
	id       string
	slab     bool
	box      geometry.ScreenRect
	ink      geometry.ScreenRegion
	obstacle geometry.ScreenRect
}
type ReadingRouter struct {
	congested   bool
	star        string
	titles      []geometry.ScreenRect
	prior       map[*model.Connector][]readingPoint
	ports       map[*model.Connector][2]preferredPort
	dense       map[*model.Connector]bool
	bodies      []readingBody
	placed      [][]readingPoint
	origin      readingPoint
	left, right float64
}

func NewReadingRouter(infos []scene.PartInfo, tx, ty float64) *ReadingRouter {
	r := &ReadingRouter{origin: readingPoint{tx, ty}, left: math.Inf(1), right: math.Inf(-1)}
	for _, p := range infos {
		if p.Id == "" && !p.IsSubstrate && len(p.CaptionRegion) == 0 {
			continue
		}
		region := PartBodyRegion(p, tx, ty)
		if p.Id == "" {
			continue
		}
		x, y := p.OffWX-p.OffWZ-p.H/2, p.OffWY-p.OffWZ-p.H/2
		box := geometry.ScreenRect{X0: x, Y0: y, X1: x + p.W, Y1: y + p.D}
		// Horizontal extent in the reading plane, before the common cosine factor.
		r.left = min(r.left, x-y-p.D)
		r.right = max(r.right, x+p.W-y)
		id := p.Id
		if p.IsSubstrate {
			// A slab is traversable, but the title strip at the near edge is not.
			title := geometry.ScreenRect{X0: x + 9, X1: x + min(p.W-10, 226), Y0: y + p.D - 50, Y1: y + p.D - 8}
			r.bodies = append(r.bodies, readingBody{box: title, obstacle: title.Inflate(19)})
		}
		// The projected footprint of an extrusion (or a circular rim on
		// a shallow card) can extend beyond the nominal docking rectangle.
		// Keep the actual ports, but account for every visible vertex.
		obstacle := box.Inflate(19)
		obstacle = readingBounds(obstacle, region, tx, ty, 3)
		r.bodies = append(r.bodies, readingBody{id, p.IsSubstrate, box, region, obstacle})
	}
	return r
}

// A projected title may extend past the reserved title strip, particularly
// with long labels or enlarged type. Reserve its real lines before routing.
func (r *ReadingRouter) ReserveCaptions(captions []geometry.ScreenRegion) {
	for _, caption := range captions {
		for _, line := range caption {
			if len(line) < 3 {
				continue
			}
			box := geometry.ScreenRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
			box = readingBounds(box, geometry.ScreenRegion{line}, r.origin[0], r.origin[1], 0)
			r.titles = append(r.titles, box.Inflate(10))
		}
	}
}

func readingBounds(box geometry.ScreenRect, region geometry.ScreenRegion, tx, ty, margin float64) geometry.ScreenRect {
	for _, poly := range region {
		for _, pt := range poly {
			dx, dy := (pt[0]-tx)/(2*geometry.Cos30), pt[1]-ty
			u, v := dy+dx, dy-dx
			box.X0, box.X1 = min(box.X0, u-margin), max(box.X1, u+margin)
			box.Y0, box.Y1 = min(box.Y0, v-margin), max(box.Y1, v+margin)
		}
	}
	return box
}

func stripHits(a, b readingPoint, rect geometry.ScreenRect) bool {
	return min(a[0], b[0]) < rect.X1 && max(a[0], b[0]) > rect.X0 && min(a[1], b[1]) < rect.Y1 && max(a[1], b[1]) > rect.Y0
}
func trackPenalty(a, b, c, d readingPoint) float64 {
	axis := 0
	if a[0] == b[0] {
		axis = 1
	}
	other := 1 - axis
	lo, hi := min(a[axis], b[axis]), max(a[axis], b[axis])
	if c[other] == d[other] {
		gap := math.Abs(a[other] - c[other])
		if gap < 23 && max(lo, min(c[axis], d[axis])) < min(hi, max(c[axis], d[axis])) {
			// If all corridors are occupied, distinguish a short brush at
			// a port from a long or coincident run. Keep the original
			// hard preference for every fully separated alternative.
			run := min(hi, max(c[axis], d[axis])) - max(lo, min(c[axis], d[axis]))
			return 50000 + (23-gap)*min(200, run)
		}
	} else if c[axis] > lo-8 && c[axis] < hi+8 && a[other] > min(c[other], d[other])-8 && a[other] < max(c[other], d[other])+8 {
		return 6000
	}
	return 0
}

func (r *ReadingRouter) Resolve(c *model.Connector) (IsoPath, bool) {
	if c.Bend != nil || len(c.Waypoints)+len(c.Waypoints3D) > 0 || c.From == c.To || c.Elbow != "" || (c.Routing != "orthogonal" && c.Routing != "orthogonal2") {
		return IsoPath{}, false
	}
	var from, to readingBody
	for _, body := range r.bodies {
		if body.id == c.From {
			from = body
		}
		if body.id == c.To {
			to = body
		}
	}
	if from.id == "" || to.id == "" {
		return IsoPath{}, false
	}
	ports, planned := r.ports[c]
	detour := false
	var best []readingPoint
	score := math.Inf(1)
	try := func(raw ...readingPoint) {
		pts := raw[:0]
		for _, p := range raw {
			n := len(pts)
			if n > 0 && pts[n-1] == p {
				continue
			}
			if n > 1 && ((pts[n-2][0] == p[0] && pts[n-1][0] == p[0]) || (pts[n-2][1] == p[1] && pts[n-1][1] == p[1])) {
				pts[n-1] = p
				continue
			}
			pts = append(pts, p)
		}
		if len(pts) < 2 {
			return
		}
		value := float64(len(pts)-2) * 95
		if r.congested {
			value *= 2.6
		}
		if planned {
			// Prefer a corridor inside the existing silhouette. A return
			// outside the frame rescales every tile on the next edit.
			for _, pt := range pts[1 : len(pts)-1] {
				x := pt[0] - pt[1]
				value += min(1500, 6*max(0, r.left-x, x-r.right))
			}
			value += ports[0].penalty(from, pts[0], pts[1]) + ports[1].penalty(to, pts[len(pts)-1], pts[len(pts)-2])
			for i, body := range []readingBody{from, to} {
				point := pts[i*(len(pts)-1)]
				x, y := geometry.ProjectIso(point[0], point[1], 0)
				if !body.ink.ContainsEndpoint(readingPoint{x + r.origin[0], y + r.origin[1]}) {
					return
				}
			}
		}
		// Reserve inner ports for closer destinations. Starting the longest
		// branch at the outside of a fan keeps later strokes in peer order.
		if !from.slab && !to.slab && len(pts) > 2 && pts[0][1] == pts[1][1] {
			offset := math.Copysign(30, to.box.Cy()-from.box.Cy())
			if math.Abs(from.box.Cx()-to.box.Cx()) > from.box.X1-from.box.X0 {
				offset = -offset
			}
			value += math.Abs(pts[0][1]-from.box.Cy()-offset) * .01
		}
		for j := 1; j < len(pts); j++ {
			a, b := pts[j-1], pts[j]
			value += math.Abs(a[0]-b[0]) + math.Abs(a[1]-b[1])
			if value >= score {
				return
			}
			for _, body := range r.bodies {
				if (body.id == from.id && j == 1) || (body.id == to.id && j == len(pts)-1) {
					continue
				}
				if body.slab {
					continue
				}
				bounds := body.obstacle
				if !planned {
					bounds = body.box.Inflate(19)
				}
				if stripHits(a, b, bounds) {
					return
				}
			}
			if detour {
				if j == 1 {
					a = portTrack(from, a, b)
				}
				if j == len(pts)-1 {
					b = portTrack(to, b, a)
				}
			}
			// Prefer space beside glyphs. Unlike solid bodies, a conservative
			// font box can contain whitespace. Diagnose actual ink separately.
			for _, title := range r.titles {
				if stripHits(a, b, title) {
					value += 230
				}
			}
			for _, route := range r.placed {
				for i := 1; i < len(route); i++ {
					price := trackPenalty(a, b, route[i-1], route[i])
					if r.congested && price == 6000 {
						price = 1280
					}
					value += price
				}
			}
		}
		if value < score {
			score = value
			best = append(best[:0], pts...)
		}
	}
	// Recheck old geometry with current obstacles, endpoints and tracks.
	if prior := r.prior[c]; len(prior) > 1 {
		try(prior...)
		if score < 6000 {
			score = 0
		}
	}
	if planned && r.star != "" && score > 0 {
		// Leave the centre through sorted docks. Outer branches turn
		// first, beyond the perpendicular bank, and approach their leaf
		// normally. The same track works in reverse for collectors.
		hub, leaf, port := from, to, ports[0]
		if to.id == r.star {
			hub, leaf, port = to, from, ports[1]
		}
		axis := port.axis
		a, b := readingPoint{hub.box.Cx(), hub.box.Cy()}, readingPoint{leaf.box.Cx(), leaf.box.Cy()}
		a[1-axis] += port.offset
		x, y := a, b
		x[axis] = a[axis] + (b[axis]-a[axis])*.78 - port.sign*math.Abs(port.offset)*1.8
		y[axis] = x[axis]
		detour = true
		if from.id == r.star {
			try(a, x, y, b)
		} else {
			try(b, y, x, a)
		}
		detour = false
		if score < 6000 {
			score = 0
		}
	}
	centers := []float64{0, -30, 30, -50, 50}
	if score == 0 {
		centers = nil
	}
	if planned {
		centers = append(centers, ports[0].offset, ports[1].offset)
		if r.dense[c] {
			// Even spacing allows five independent lanes in the same
			// usable 100-unit span where 0,30,50 fit only three.
			centers = append(centers, -25, 25)
		}
	}
	for _, center := range centers {
		for axis := 0; axis < 2; axis++ {
			other := 1 - axis
			a, b := readingPoint{from.box.Cx(), from.box.Cy()}, readingPoint{to.box.Cx(), to.box.Cy()}
			a[other] += center
			b[other] += center
			// A group endpoint can dock along the entire face near its peer.
			for _, pair := range []struct {
				p    *readingPoint
				body readingBody
				peer readingPoint
			}{{&a, from, b}, {&b, to, a}} {
				if !pair.body.slab {
					continue
				}
				rect := pair.body.box
				pair.p[0] = max(rect.X0+26, min(rect.X1-26, pair.peer[0]))
				pair.p[1] = max(rect.Y0+26, min(rect.Y1-26, pair.peer[1]))
				if pair.peer[1] > rect.Y1 && pair.p[0] < rect.X0+240 {
					pair.p[0] = min(rect.X1-26, rect.X0+250+center)
				}
			}
			lo := max(a[other]-50-center, b[other]-50-center)
			hi := min(a[other]+50-center, b[other]+50-center)
			if lo <= hi && !from.slab && !to.slab {
				u, v := a, b
				u[other] = max(lo, min(hi, (lo+hi)/2+center))
				v[other] = u[other]
				try(u, v)
			}
			if from.slab || to.slab {
				try(a, readingPoint{a[0], b[1]}, b)
				try(a, readingPoint{b[0], a[1]}, b)
			}
			elbow := a
			elbow[axis] = b[axis]
			try(a, elbow, b)
			if !from.slab && !to.slab {
				for _, offset := range []float64{-45, 0, 45} {
					v := b
					v[axis] += offset
					bend := a
					bend[axis] = v[axis]
					try(a, bend, v)
				}
			}
			tracks := []float64{(a[axis] + b[axis]) / 2, a[axis] - 115, a[axis] + 115, b[axis] - 115, b[axis] + 115, a[axis] - 145, a[axis] + 145, b[axis] - 145, b[axis] + 145}
			if planned {
				// Also test the outer corridor of each obstacle that spans the direct path.
				for _, body := range r.bodies {
					if body.slab {
						continue
					}
					rect := body.obstacle.Inflate(17)
					low, high := readingPoint{rect.X0, rect.Y0}, readingPoint{rect.X1, rect.Y1}
					if high[other] < min(a[other], b[other]) || low[other] > max(a[other], b[other]) {
						continue
					}
					tracks = append(tracks, low[axis], high[axis])
				}
			}
			for _, via := range tracks {
				m1, m2 := a, b
				m1[axis] = via
				m2[axis] = via
				try(a, m1, m2, b)
				if planned && !to.slab && math.Abs(b[axis]-a[axis]) > 300 && math.Abs(b[other]-a[other]) > 300 {
					// A deep destination can accept a long return on the
					// near side of its face without widening the entire view.
					span := to.box.Y1 - to.box.Y0
					if other == 0 {
						span = to.box.X1 - to.box.X0
					}
					if span >= 160 {
						end, join := b, m2
						mid := to.box.Cy()
						if other == 0 {
							mid = to.box.Cx()
						}
						end[other] = mid + math.Copysign(span/2-24, a[other]-mid)
						join[other] = end[other]
						// For a side return, the internal leg to the shifted dock
						// may cross the incoming track inside the endpoint.
						// Price only the stroke outside the port, as for detours.
						detour = true
						try(a, m1, join, end)
						detour = false
					}
				}
			}
		}
	}
	// An occupied face can require leaving on one axis and arriving on
	// the other. Only open the extra search when a short path failed.
	if planned && score >= 6000 {
		detour = true
		r.detours(from, to, try)
	}
	if len(best) < 2 {
		return IsoPath{}, false
	}
	// Both tips must start inside their intended shapes. A non-rectangular
	// glyph may not contain a shifted dock. In that case use the normal router.
	screen := make([]readingPoint, len(best))
	world := make([][3]float64, len(best))
	for i, p := range best {
		x, y := geometry.ProjectIso(p[0], p[1], 0)
		screen[i] = readingPoint{x + r.origin[0], y + r.origin[1]}
		world[i] = [3]float64{p[0], p[1], 0}
	}
	if !from.ink.ContainsEndpoint(screen[0]) || !to.ink.ContainsEndpoint(screen[len(screen)-1]) {
		return IsoPath{}, false
	}
	trace := NewConnectorPathTrace(screen, world, false, r.origin)
	visible := ClipRouteStartRegionTracked(screen, from.ink, 0, trace)
	visible = ClipRouteEndRegionTracked(visible, to.ink, 0, trace)
	if len(visible) < 2 {
		return IsoPath{}, false
	}
	r.placed = append(r.placed, best)
	return IsoPath{Points: visible, RouteWorld: best, RouteScreen: screen, World3D: world, Trace: trace}, true
}

// ReadingLabel keeps every candidate attached to its own visible segment.
// Prefer a centered break. In a short gap, place the nearest corner at the
// stroke rather than moving the entire caption to arbitrary free space.
func ReadingLabel(points []readingPoint, w, h float64, bodies []geometry.ScreenRegion, used []geometry.ScreenRect, other []ConnectorTextStroke) (float64, float64, bool) {
	return FitReadingLabel(points, w, h, bodies, used, other, false)
}
func FitReadingLabel(points []readingPoint, w, h float64, bodies []geometry.ScreenRegion, used []geometry.ScreenRect, other []ConnectorTextStroke, attached bool) (float64, float64, bool) {
	offsets := [][2]float64{{0, 0}, {.5, .5}, {-.5, -.5}, {.25, .25}, {-.25, -.25}, {.37, .68}, {-.37, -.68}, {.35, .72}, {-.35, -.72}, {.4, 1.05}, {-.4, -1.05}, {.42, 1.2}, {-.42, -1.2}, {.3, .85}, {-.3, -.85}, {.1, .66}, {-.1, -.66}, {.6, .4}, {-.6, -.4}, {.38, .38}, {-.38, -.38}}
	if attached {
		for _, u := range []float64{.5, .375, .25, .125, 0, -.125, -.25, -.375, -.5} {
			for _, side := range []float64{1, -1} {
				for _, v := range []float64{.5, .75, 1, 1.25} {
					offsets = append(offsets, [2]float64{side * u, side * v}, [2]float64{side * v, side * u})
				}
			}
		}
	}
	best := math.Inf(1)
	var x, y float64
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		if length < 10 {
			continue
		}
		for _, f := range []float64{.5, .4, .6, .3, .7, .2, .8, .45, .55, .35, .65, .15, .85} {
			for _, offset := range offsets {
				side := math.Hypot(offset[0], offset[1])

				score := math.Abs(f-.5)*80 + math.Abs(side)*36 + .15*math.Abs(float64(i)-float64(len(points))/2) - min(200, length)*.12
				if score >= best {
					continue
				}
				px := a[0] + dx*f + offset[0]*math.Copysign(w, dy)
				py := a[1] + dy*f - offset[1]*math.Copysign(h, dx)
				rect := geometry.ScreenRect{X0: px - w/2, Y0: py - h/2, X1: px + w/2, Y1: py + h/2}.Inflate(2)
				if attached && !ConnectorTextStrokeHits(rect.Inflate(-5), []ConnectorTextStroke{{A: a, B: b}}) {
					// For short segments the arrow may occupy the middle.
					// Accept a tangent caption only after inline positions.
					score += 80
					if score >= best || !ConnectorTextStrokeHits(rect.Inflate(min(1, max(-3, h*.15-6))), []ConnectorTextStroke{{A: a, B: b}}) {
						continue
					}
				}
				if geometry.Collides(rect, used) || ConnectorTextStrokeHits(rect, other) {
					continue
				}
				clear := true
				for i, p := range []readingPoint{points[0], points[len(points)-1]} {
					if attached {
						break
					}
					if math.Abs(px-p[0]) < w/2+5+float64(i)*10 && math.Abs(py-p[1]) < h/2+5+float64(i)*8 {
						clear = false
					}
				}
				if !clear {
					continue
				}
				for _, body := range bodies {
					if body.Contains(readingPoint{px, py}) {
						clear = false
						break
					}
					for _, poly := range body {
						for j, q := range poly {
							if ConnectorTextStrokeHits(rect.Inflate(-5), []ConnectorTextStroke{{A: q, B: poly[(j+1)%len(poly)]}}) {
								clear = false
								break
							}
						}
						if !clear {
							break
						}
					}
					if !clear {
						break
					}
				}
				if clear {
					x, y, best = px, py, score
				}
			}
		}
	}
	return x, y, !math.IsInf(best, 1)
}
