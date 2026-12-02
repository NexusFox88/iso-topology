package geometry

import (
	"math"
)

// ScreenRegion is a UNION of polygonal faces, not a polygon with holes. Keep
// the faces separate so concave cutouts and overlapping head/body are retained.
type screenRegion [][][2]float64

func (r ScreenRegion) Contains(p [2]float64) bool {
	for _, poly := range r {
		if len(poly) >= 3 && PolygonContains(p, poly) {
			return true
		}
	}
	return false
}

func (r ScreenRegion) ContainsEndpoint(p [2]float64) bool {
	if r.Contains(p) {
		return true
	}
	// Projection rounds by 1e-6. This tolerance applies ONLY to an authored
	// endpoint, never to interval occupancy (which would erase tiny gaps).
	for _, poly := range r {
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			dx, dy := b[0]-a[0], b[1]-a[1]
			den := dx*dx + dy*dy
			if den == 0 {
				continue
			}
			u := math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/den))
			if math.Hypot(p[0]-a[0]-u*dx, p[1]-a[1]-u*dy) <= 1e-6 {
				return true
			}
		}
	}
	return false
}

// ScreenRegion shares the geometry across internal domains while retaining its original type identity.
type ScreenRegion = screenRegion
