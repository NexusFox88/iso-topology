package iso25d

import "math"

// compactAssemblyRegions merges only adjacent convex polygons whose shared edge
// has opposite direction and whose union is convex. It cannot bridge a hole or
// disconnected part. Physical triangles remain separate for depth and docking.
func compactAssemblyRegions(polys [][][2]float64) [][][2]float64 {
	area := func(p [][2]float64) float64 {
		a := 0.0
		for i, v := range p {
			q := p[(i+1)%len(p)]
			a += v[0]*q[1] - v[1]*q[0]
		}
		return a / 2
	}
	equal := func(a, b [2]float64) bool { return math.Abs(a[0]-b[0]) < 1e-8 && math.Abs(a[1]-b[1]) < 1e-8 }
	out := make([][][2]float64, 0, len(polys))
	for _, p := range polys {
		q := append([][2]float64(nil), p...)
		if area(q) < 0 {
			for i, j := 0, len(q)-1; i < j; i, j = i+1, j-1 {
				q[i], q[j] = q[j], q[i]
			}
		}
		out = append(out, q)
	}
	budget := 200000
	for changed := true; changed; {
		changed = false
		for i := 0; i < len(out); i++ {
			for j := i + 1; j < len(out); j++ {
				budget--
				if budget < 0 {
					return out
				}
				shared := false
				for a, v := range out[i] {
					for b, w := range out[j] {
						if equal(v, out[j][(b+1)%len(out[j])]) && equal(out[i][(a+1)%len(out[i])], w) {
							shared = true
							break
						}
					}
					if shared {
						break
					}
				}
				if !shared {
					continue
				}
				joined := append(append([][2]float64{}, out[i]...), out[j]...)
				hull := convexHull(joined)
				combined := area(out[i]) + area(out[j])
				if math.Abs(area(hull)-combined) > 1e-8*math.Max(1, combined) {
					continue
				}
				out[i] = hull
				out = append(out[:j], out[j+1:]...)
				j--
				changed = true
			}
		}
	}
	return out
}
