package routing

import (
	"math"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

type dockKey struct {
	id   string
	face int
}
type preferredPort struct {
	axis         int
	sign, offset float64
}
type readingBranch struct {
	edge  *model.Connector
	end   int
	angle float64
}

// PlanPorts orders peers on each face before any connector is painted. The
// allocator makes no reservations across different faces and preserves the
// source order for parallel and reciprocal connections.
func (r *ReadingRouter) PlanPorts(edges []*model.Connector) {
	boxes := map[string]readingBody{}
	for _, b := range r.bodies {
		if b.id != "" {
			boxes[b.id] = b
		}
	}
	r.congested = len(edges) > len(boxes)
	r.star = ""
	degrees := map[string]int{}
	banks := map[dockKey][]readingBranch{}
	r.dense = make(map[*model.Connector]bool)
	r.ports = make(map[*model.Connector][2]preferredPort)
	for _, e := range edges {
		if e == nil {
			continue
		}
		a, b := boxes[e.From], boxes[e.To]
		if a.id == "" || b.id == "" {
			continue
		}
		degrees[a.id]++
		degrees[b.id]++
		for end := 0; end < 2; end++ {
			delta := readingPoint{b.box.Cx() - a.box.Cx(), b.box.Cy() - a.box.Cy()}
			axis := 0
			if math.Abs(delta[1]) >= math.Abs(delta[0]) {
				axis = 1
			}
			if !a.slab {
				face := 2 * axis
				if delta[axis] < 0 {
					face++
				}
				key := dockKey{a.id, face}
				banks[key] = append(banks[key], readingBranch{e, end, delta[1-axis] / max(1, math.Abs(delta[axis]))})
			}
			a, b = b, a
		}
	}
	if len(edges) >= 9 && len(edges) <= 20 && len(edges)+1 == len(boxes) && len(degrees) == len(boxes) {
		for id, degree := range degrees {
			if degree == len(edges) {
				r.star = id
			}
		}
	}
	for key, bank := range banks {
		sort.SliceStable(bank, func(i, j int) bool { return bank[i].angle < bank[j].angle })
		sign := 1.
		if key.face%2 != 0 {
			sign = -1
		}
		b := boxes[key.id].box
		width := b.Y1 - b.Y0
		if key.face >= 2 {
			width = b.X1 - b.X0
		}
		step := min(96., min(110., width*.64)/float64(max(1, len(bank)-1)))
		for i, branch := range bank {
			if len(bank) > 3 {
				r.dense[branch.edge] = true
			}
			ports := r.ports[branch.edge]
			ports[branch.end] = preferredPort{key.face / 2, sign, (float64(i) - float64(len(bank)-1)/2) * step}
			r.ports[branch.edge] = ports
		}
	}
}

func (p preferredPort) penalty(b readingBody, a, next readingPoint) float64 {
	if p.sign == 0 {
		return 0
	}
	center := readingPoint{b.box.Cx(), b.box.Cy()}
	if (next[p.axis]-a[p.axis])*p.sign <= 0 {
		return 64
	}
	return .8 * math.Abs(a[1-p.axis]-center[1-p.axis]-p.offset)
}

// detours joins two clear corridors by a single elbow. The caller still checks
// every segment against all bodies and all earlier paths in source order.
func (r *ReadingRouter) detours(from, to readingBody, try func(...readingPoint)) {
	for axis := 0; axis < 2; axis++ {
		other := 1 - axis
		for _, offset := range []float64{0, -42, 42} {
			a, b := readingPoint{from.box.Cx(), from.box.Cy()}, readingPoint{to.box.Cx(), to.box.Cy()}
			a[other] += offset
			b[axis] += offset
			dxs, dys := []float64{136, -136, 172, -172, 222, -222}, []float64{136, -136, 172, -172, 222, -222}
			// Return paths can need a turn beyond the whole row, not just one card.
			for _, body := range r.bodies {
				if body.slab || body.id == "" {
					continue
				}
				rect := body.obstacle.Inflate(15)
				lo, hi := readingPoint{rect.X0, rect.Y0}, readingPoint{rect.X1, rect.Y1}
				if lo[other] < a[other] && hi[other] > a[other] {
					dxs = append(dxs, lo[axis]-a[axis], hi[axis]-a[axis])
				}
				if lo[axis] < b[axis] && hi[axis] > b[axis] {
					dys = append(dys, lo[other]-b[other], hi[other]-b[other])
				}
			}
			for _, dx := range dxs {
				for _, dy := range dys {
					m, n := a, b
					m[axis] += dx
					n[other] += dy
					turn := m
					turn[other] = n[other]
					try(a, m, turn, n, b)
				}
			}
		}
	}
}

// portTrack excludes the interior of the endpoint when charging congestion.
// Perpendicular branches that meet deep inside one card are not crossings.
// Clipping the final visible path still uses the exact projected silhouette.
func portTrack(b readingBody, p, q readingPoint) readingPoint {
	if b.slab {
		return p
	}
	axis := 0
	if p[0] == q[0] {
		axis = 1
	}
	origin := readingPoint{b.box.Cx(), b.box.Cy()}
	size := readingPoint{b.box.X1 - b.box.X0, b.box.Y1 - b.box.Y0}
	outer := origin[axis] + math.Copysign(.42*size[axis], q[axis]-p[axis])
	if outer > min(p[axis], q[axis]) && outer < max(p[axis], q[axis]) {
		p[axis] = outer
	}
	return p
}
