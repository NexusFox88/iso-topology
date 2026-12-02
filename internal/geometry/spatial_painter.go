package geometry

import (
	"math"
)

func PainterBoundsMeet(a, b OccRect) bool {
	return a.X0 <= b.X1 && b.X0 <= a.X1 && a.Y0 <= b.Y1 && b.Y0 <= a.Y1
}

func PainterIntersection(a, b [][2]float64, work *int) ([][2]float64, bool) {
	q := a
	// Alternate owned buffers; no input or returned polygon shares scratch
	// with another intersection. Keep every clipping step and budget charge.
	var scratch [2][][2]float64
	next := 0
	for i, p := range b {
		*work -= len(q) + 1
		if *work < 0 {
			return nil, false
		}
		n := b[(i+1)%len(b)]
		if cap(scratch[next]) < len(q)+1 {
			scratch[next] = make([][2]float64, 0, len(q)+1)
		}
		q = spatialHalfPlaneInto(q, DepthPlane{p[1] - n[1], n[0] - p[0], p[0]*n[1] - p[1]*n[0]}, scratch[next])
		scratch[next] = q
		next = 1 - next
		if len(q) == 0 {
			return nil, true
		}
	}
	return q, true
}

// A conservative convex offset adds the declared antialias guard to arrows.
// Its AABB caps acute miters while still containing the rounded Minkowski offset. No convex hull is substituted for an unsupported body.
func PainterExpand(poly [][2]float64, r float64, work *int) ([][2]float64, bool) {
	b := RegionBounds(ScreenRegion{poly})
	q := [][2]float64{{b.X0 - r, b.Y0 - r}, {b.X1 + r, b.Y0 - r}, {b.X1 + r, b.Y1 + r}, {b.X0 - r, b.Y1 + r}}
	for i, p := range poly {
		*work -= len(q) + 1
		if *work < 0 {
			return nil, false
		}
		n := poly[(i+1)%len(poly)]
		dx, dy := n[0]-p[0], n[1]-p[1]
		q = SpatialHalfPlane(q, DepthPlane{-dy, dx, p[0]*n[1] - p[1]*n[0] + r*math.Hypot(dx, dy)})
	}
	return q, true
}
