package geometry

// SegmentSquareSweep is a conservative convex envelope of a segment swept by
// an axis-aligned rectangle. Shared by label clearance and routing feasibility.
func SegmentSquareSweep(dst [][2]float64, a, b [2]float64, x, y float64) [][2]float64 {
	var pts [8][2]float64
	for i, p := range [][2]float64{a, b} {
		pts[4*i], pts[4*i+1] = [2]float64{p[0] - x, p[1] - y}, [2]float64{p[0] - x, p[1] + y}
		pts[4*i+2], pts[4*i+3] = [2]float64{p[0] + x, p[1] - y}, [2]float64{p[0] + x, p[1] + y}
	}
	less := func(a, b [2]float64) bool { return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] }
	for i := 1; i < len(pts); i++ {
		p, j := pts[i], i
		for j > 0 && less(p, pts[j-1]) {
			pts[j] = pts[j-1]
			j--
		}
		pts[j] = p
	}
	cross := func(a, b, c [2]float64) float64 { return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0]) }
	var storage [16][2]float64
	hull := storage[:0]
	for _, p := range pts {
		for len(hull) >= 2 && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	lower := len(hull)
	for i := len(pts) - 2; i >= 0; i-- {
		p := pts[i]
		for len(hull) > lower && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	return append(dst, hull[:len(hull)-1]...)
}
