package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// SpreadReadingPorts separates two common automatic routes in the companion
// view. Work only inside the free strip between adjacent rows or columns.
func SpreadReadingPorts(edges []scene.PlanEdge, rects []geometry.PlanRect) {
	auto := func(e scene.PlanEdge) bool {
		c := e.C
		return c != nil && c.From == e.From.Id && c.To == e.To.Id && c.Bend == nil && len(c.PlanWaypoints)+len(c.Waypoints)+len(c.Waypoints3D) == 0 && c.Elbow == ""
	}
	original := make([][][2]float64, len(edges))
	for i, e := range edges {
		original[i] = append([][2]float64{}, e.Pts...)
	}
	for i := range edges {
		a := &edges[i]
		if len(a.Pts) < 2 || !auto(*a) {
			continue
		}
		for j := 0; j < i; j++ {
			b := &edges[j]
			if len(b.Pts) < 2 || !auto(*b) {
				continue
			}
			if a.From.Id != b.To.Id || b.From.Id != a.To.Id {
				continue
			}
			for axis := 0; axis < 2; axis++ {
				straight := func(p [][2]float64) bool {
					for _, v := range p {
						if v[axis] != a.Pts[0][axis] {
							return false
						}
					}
					return true
				}
				if !straight(a.Pts) || !straight(b.Pts) {
					continue
				}
				size := math.Min(a.From.W, a.To.W)
				if axis == 1 {
					size = math.Min(a.From.D, a.To.D)
				}
				gap := size * .36
				for k := range a.Pts {
					a.Pts[k][axis] += gap
				}
				for k := range b.Pts {
					b.Pts[k][axis] -= gap
				}
			}
		}
	}
	for i, e := range edges {
		if auto(e) && planRouteAutomatic(e) && len(e.Pts) == 4 && !e.From.Container && !e.To.Container {
			separateReadingBranch(edges, rects, i)
		}
	}
	for i := range edges {
		e := &edges[i]
		p := e.Pts
		if len(p) != 4 || !auto(*e) || p[0][0] != p[1][0] || p[2][0] != p[3][0] || p[1][1] != p[2][1] {
			continue
		}
		dx := p[3][0] - p[0][0]
		if dx == 0 || math.Abs(p[0][0]-e.From.X-e.From.W/2) > .01 {
			continue
		}
		n := 0
		for _, other := range edges {
			if other.From.Id == e.From.Id && len(other.Pts) > 0 && other.Pts[0][1] == p[0][1] {
				n++
			}
		}
		if n < 2 && !e.From.Container {
			continue
		}
		shift := math.Copysign(math.Min(math.Abs(dx), e.From.W*.4), dx)
		if !e.From.Container {
			shift *= math.Min(1, math.Abs(dx)/(e.From.W*2.5))
		}
		p[0][0] += shift
		p[1][0] += shift
		p[1][1] += math.Copysign(math.Min(24, math.Abs(p[1][1]-p[0][1])*.28), p[0][1]-p[1][1]) * math.Min(1, math.Abs(dx)/(e.From.W*3))
		p[2][1] = p[1][1]
	}
	for i, e := range edges {
		if !auto(e) {
			continue
		}
		for _, r := range rects {
			if !r.Container && geometry.RouteHitsRect(e.Pts, r) {
				edges[i].Pts = original[i]
				break
			}
		}
	}
	// A sideways departure can retrace an incoming arrow. Prefer an open
	// vertical lead when the source and target have clear opposing faces.
	for i, e := range edges {
		if !auto(e) || len(e.Pts) < 3 || e.From.Container || e.To.Container {
			continue
		}
		for _, other := range edges {
			if other.Ci == e.Ci || len(other.Pts) < 2 || other.To.Id != e.From.Id || other.Pts[len(other.Pts)-1] != e.Pts[0] {
				continue
			}
			x, x2 := e.From.X+e.From.W/2, e.To.X+e.To.W/2
			y, y2 := e.From.Y, e.To.Y+e.To.D
			if e.From.Y < e.To.Y {
				y, y2 = e.From.Y+e.From.D, e.To.Y
			}
			mid := (y + y2) / 2
			e.Pts = [][2]float64{{x, y}, {x, mid}, {x2, mid}, {x2, y2}}
			if PlanRouteSurfaceClear(e, rects, edges, 0, 0) {
				edges[i] = e
			}
		}
	}

}

// A staircase may share its first or last leg with a straight route. Move
// only the coincident docks towards the opposite node. The center segment
// stays on its lane, so the move cannot introduce a crossing on that leg.
func separateReadingBranch(edges []scene.PlanEdge, rects []geometry.PlanRect, i int) {
	e := edges[i]
	p := e.Pts
	axis := 0
	if p[1][0] == p[2][0] {
		axis = 1
	}
	delta := p[2][axis] - p[1][axis]
	if delta == 0 || p[1][1-axis] != p[2][1-axis] || p[0][axis] != p[1][axis] || p[2][axis] != p[3][axis] {
		return
	}
	q := [4][2]float64{p[0], p[1], p[2], p[3]}
	for end, r := range []geometry.PlanRect{e.From, e.To} {
		port := 3 * end
		for j, other := range edges {
			if i == j || len(other.Pts) < 2 {
				continue
			}
			if !(other.From.Id == r.Id && other.Pts[0] == p[port] || other.To.Id == r.Id && other.Pts[len(other.Pts)-1] == p[port]) {
				continue
			}
			start, span := r.X, r.W
			if axis == 1 {
				start, span = r.Y, r.D
			}
			sign := math.Copysign(1, delta)
			if end == 1 {
				sign = -sign
			}
			room := span*.37 - sign*(p[port][axis]-start-span/2)
			if room > 0 {
				q[port][axis] += sign * min(room, math.Abs(delta)/3)
				q[1+end][axis] = q[port][axis]
			}
			break
		}
	}
	if q[0] == p[0] && q[3] == p[3] {
		return
	}
	e.Pts = q[:]
	if PlanAttachmentsValid(e.Pts, e.From, e.To) && PlanRouteLaneBordersClear(e, rects, 0, 0) && planRouteSurfaceClear(e, rects, edges, 0, 0, true) {
		edges[i] = e
	}
}

// ReadingTitleX reserves space for an unmeasured multilingual heading.
// A vertical stroke entering the lane must not cut through the title.
func ReadingTitleX(r geometry.PlanRect, edges []scene.PlanEdge) float64 {
	x := r.X + 12
	width := float64(len([]rune(r.Label))) * 18
	for pass := 0; pass < len(edges); pass++ {
		prev := x
		for _, e := range edges {
			for i := 1; i < len(e.Pts); i++ {
				a, b := e.Pts[i-1], e.Pts[i]
				if a[0] != b[0] || min(a[1], b[1]) > r.Y+33 || max(a[1], b[1]) < r.Y {
					continue
				}
				if a[0] >= x-10 && a[0] <= x+width+10 {
					x = a[0] + 14
				}
			}
		}
		if prev == x {
			break
		}
	}
	if x+width > r.X+r.W-8 {
		return r.X + 12
	}
	return x
}
