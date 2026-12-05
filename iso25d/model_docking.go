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
		if a < 0 || b < 0 || c < 0 {
			// Projected vertices and queries are independently quantized to
			// 1e-6 screen units. A dimensionless barycentric epsilon fails on
			// the very thin triangles produced by boolean model operations.
			// Accept only the nearest actual edge within that rounding error,
			// and interpolate on it: never extrapolate into a hole or use an
			// envelope/depth-plane approximation.
			bestDistance := math.Inf(1)
			var weights [3]float64
			for i := 0; i < 3; i++ {
				j := (i + 1) % 3
				dx, dy := p[j][0]-p[i][0], p[j][1]-p[i][1]
				length := dx*dx + dy*dy
				t := 0.0
				if length > 0 {
					t = math.Max(0, math.Min(1, ((x-p[i][0])*dx+(y-p[i][1])*dy)/length))
				}
				ex, ey := x-(p[i][0]+t*dx), y-(p[i][1]+t*dy)
				distance := ex*ex + ey*ey
				if distance < bestDistance {
					bestDistance = distance
					weights = [3]float64{}
					weights[i] = 1 - t
					weights[j] = t
				}
			}
			if bestDistance > 4/(projQuantum*projQuantum) {
				continue
			}
			a, b, c = weights[0], weights[1], weights[2]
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
