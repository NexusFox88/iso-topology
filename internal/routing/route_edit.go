package routing

import (
	"math"
)

// OrthogonalThread3D preserves every authored corner and inserts axis-aligned
// bridges where a moved endpoint/corner no longer lines up. Unlike the legacy
// XY thread, a height change never gets folded into an oblique horizontal leg.
func OrthogonalThread3D(points [][3]float64) [][3]float64 {
	if len(points) == 0 {
		return nil
	}
	out := [][3]float64{points[0]}
	for _, p := range points[1:] {
		a := out[len(out)-1]
		for axis := 0; axis < 3; axis++ {
			if math.Abs(p[axis]-a[axis]) > 1e-7 {
				a[axis] = p[axis]
				out = append(out, a)
			}
		}
		out[len(out)-1] = p
	}
	return out
}

func RouteAxis(a, b [3]float64) int {
	axis := -1
	for k := 0; k < 3; k++ {
		if math.Abs(b[k]-a[k]) > 1e-5 {
			if axis != -1 {
				return -1
			}
			axis = k
		}
	}
	return axis
}
