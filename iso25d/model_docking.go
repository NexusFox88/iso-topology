package iso25d

import "math"

// SurfacePoint casts an orthographic camera ray through a projected point and
// returns the foremost real surface. No bounding-box or base-plane substitution
// is made. A miss stays a miss, including through holes and between islands.
func (body ProjectedBody) SurfacePoint(x, y float64) ([3]float64, bool) {
	best := math.Inf(-1)
	var point [3]float64
	found := false
	for _, f := range body.SurfaceTriangles {
		var p [3][2]float64
		for i, v := range f {
			p[i][0], p[i][1] = project(v[0], v[1], v[2])
		}
		area := modelEdge(p[0], p[1], p[2])
		if math.Abs(area) < 1e-12 {
			continue
		}
		q := [2]float64{x, y}
		a := modelEdge(p[1], p[2], q) / area
		b := modelEdge(p[2], p[0], q) / area
		c := 1 - a - b
		if a < -1e-7 || b < -1e-7 || c < -1e-7 {
			continue
		}
		var v [3]float64
		for k := range v {
			v[k] = a*f[0][k] + b*f[1][k] + c*f[2][k]
		}
		depth := v[0] + v[1] + v[2]
		if depth > best {
			point = v
			best = depth
			found = true
		}
	}
	return point, found
}
