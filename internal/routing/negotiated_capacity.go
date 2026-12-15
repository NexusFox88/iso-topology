package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"math"
)

// Candidate corridors form a sparse graph of finite route alternatives. Each
// arc carries its projected free width; endpoints and authored constraints are
// provided by the projection adapter. Open space is capped at the request size.
type candidateCorridor struct {
	A, B         [2]float64
	Capacity     int
	Width, Pitch float64
}

func candidateCorridors(points [][2]float64, pitch float64, obstacles []geometry.ScreenRegion) []candidateCorridor {
	var out []candidateCorridor
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if math.Hypot(b[0]-a[0], b[1]-a[1]) < 12 {
			continue
		}
		capacity, width := corridorCapacity(a, b, pitch, obstacles)
		out = append(out, candidateCorridor{a, b, capacity, width, pitch})
	}
	return out
}

// Clip to the longitudinal interval before measuring transverse free space.
// A diagonal polygon's bounding box alone can falsely close an empty corridor.
// The extrema of a clipped polygon occur at an inside vertex or at
// an intersection with a clip plane. Stream those values without retaining
// a temporary polygon for every combination of lane and body.
func corridorExtents(poly [][2]float64, a [2]float64, ux, uy, length float64) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	if len(poly) == 0 || length < 2 {
		return lo, hi
	}
	project := func(v [2]float64) (float64, float64) {
		x, y := v[0]-a[0], v[1]-a[1]
		return x*ux + y*uy, -x*uy + y*ux
	}
	include := func(y float64) {
		if y < lo {
			lo = y
		}
		if y > hi {
			hi = y
		}
	}
	px, py := project(poly[len(poly)-1])
	for _, v := range poly {
		x, y := project(v)
		if x >= 1 && x <= length-1 {
			include(y)
		}
		for _, bound := range [2]float64{1, length - 1} {
			if px < bound && x > bound || x < bound && px > bound {
				include(py + (bound-px)/(x-px)*(y-py))
			}
		}
		px, py = x, y
	}
	return lo, hi
}

func readingRouteScale(canvas *model.Canvas, boxes []geometry.ScreenRect) float64 {
	width := model.RoutingDisplayWidth(canvas)
	if width <= 0 || len(boxes) == 0 {
		return 1
	}
	lo, hi := boxes[0].X0, boxes[0].X1
	for _, b := range boxes {
		lo = math.Min(lo, b.X0)
		hi = math.Max(hi, b.X1)
	}
	return math.Max(1, (hi-lo)/width)
}

func nearCorridor(c candidateCorridor, points [][2]float64) bool {
	pad := math.Max(c.Pitch, c.Width/2)
	left, right := math.Min(c.A[0], c.B[0])-pad, math.Max(c.A[0], c.B[0])+pad
	top, bottom := math.Min(c.A[1], c.B[1])-pad, math.Max(c.A[1], c.B[1])+pad
	for j := 1; j < len(points); j++ {
		a, b := points[j-1], points[j]
		if math.Max(a[0], b[0]) >= left && math.Min(a[0], b[0]) <= right && math.Max(a[1], b[1]) >= top && math.Min(a[1], b[1]) <= bottom {
			return true
		}
	}
	return false
}
