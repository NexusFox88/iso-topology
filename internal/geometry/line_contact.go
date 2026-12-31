package geometry

import "math"

// InteriorContact reports a transverse intersection, excluding at most epsilon
// user units at either end. Parallel overlap is handled by stroke clearance.
func InteriorContact(a, b, c, d [2]float64, epsilon float64) (x, y, t, u float64, ok bool) {
	dx, dy, ex, ey := b[0]-a[0], b[1]-a[1], d[0]-c[0], d[1]-c[1]
	den := dx*ey - dy*ex
	if math.Abs(den) < 1e-9 {
		return
	}
	t = ((c[0]-a[0])*ey - (c[1]-a[1])*ex) / den
	u = ((c[0]-a[0])*dy - (c[1]-a[1])*dx) / den
	ok = min(t, 1-t)*math.Hypot(dx, dy) > epsilon && min(u, 1-u)*math.Hypot(ex, ey) > epsilon
	return a[0] + dx*t, a[1] + dy*t, t, u, ok
}
