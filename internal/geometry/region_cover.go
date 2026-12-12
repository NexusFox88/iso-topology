package geometry

import "math"

// TrianglesCoverRect checks complete area coverage by a union of triangles.
// Subtracting convex clips preserves holes and disconnected pieces; testing
// only corners or samples could certify a label spanning an empty cavity.
// Exhaustion is conservative: false means no coverage certificate was obtained.
func TrianglesCoverRect(region ScreenRegion, rect ScreenRect) bool {
	for _, v := range []float64{rect.X0, rect.Y0, rect.X1, rect.Y1} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	if rect.X1 <= rect.X0 || rect.Y1 <= rect.Y0 {
		return false
	}
	area := func(p [][2]float64) float64 {
		s := 0.0
		for i, a := range p {
			b := p[(i+1)%len(p)]
			s += a[0]*b[1] - b[0]*a[1]
		}
		return s / 2
	}
	clip := func(poly [][2]float64, a, b [2]float64, sign float64) [][2]float64 {
		var out [][2]float64
		side := func(p [2]float64) float64 { return sign * ((b[0]-a[0])*(p[1]-a[1]) - (b[1]-a[1])*(p[0]-a[0])) }
		for i, p := range poly {
			q := poly[(i+1)%len(poly)]
			dp, dq := side(p), side(q)
			if dp >= 0 {
				out = append(out, p)
			}
			if (dp > 0 && dq < 0) || (dp < 0 && dq > 0) {
				t := dp / (dp - dq)
				out = append(out, [2]float64{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])})
			}
		}
		return out
	}
	// Translate to the rectangle origin to keep area arithmetic well conditioned.
	w, h := rect.X1-rect.X0, rect.Y1-rect.Y0
	remaining := [][][2]float64{{{0, 0}, {w, 0}, {w, h}, {0, h}}}
	tolerance := math.Max(1e-8, w*h*1e-10)
	budget := 8192
	for _, triangle := range region {
		if len(triangle) != 3 {
			return false
		}
		t := make([][2]float64, 3)
		minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for i, p := range triangle {
			if math.IsNaN(p[0]+p[1]) || math.IsInf(p[0], 0) || math.IsInf(p[1], 0) {
				return false
			}
			t[i] = [2]float64{p[0] - rect.X0, p[1] - rect.Y0}
			minX, minY = math.Min(minX, t[i][0]), math.Min(minY, t[i][1])
			maxX, maxY = math.Max(maxX, t[i][0]), math.Max(maxY, t[i][1])
		}
		if maxX <= 0 || maxY <= 0 || minX >= w || minY >= h {
			continue
		}
		signed := area(t)
		if math.Abs(signed) < 1e-10 {
			continue
		}
		sign := math.Copysign(1, signed)
		var next [][][2]float64
		for _, poly := range remaining {
			inside := poly
			for i, a := range t {
				budget--
				if budget < 0 {
					return false
				}
				b := t[(i+1)%3]
				outside := clip(inside, a, b, -sign)
				if len(outside) >= 3 && math.Abs(area(outside)) > tolerance {
					next = append(next, outside)
				}
				inside = clip(inside, a, b, sign)
				if len(inside) < 3 {
					break
				}
			}
		}
		remaining = next
		if len(remaining) == 0 {
			return true
		}
		if len(remaining) > 256 {
			return false
		}
	}
	return false
}
