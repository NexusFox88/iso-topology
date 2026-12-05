package geometry

import (
	"fmt"
	"math"
)

type cylinderVolume struct {
	center                 [2]float64
	radius, bottom, height float64
}

// WithCylinderVolume uses the rendered cylinder, not the semantic box. A narrow
// authored depth can place part of the circular footprint outside that box.
func WithCylinderVolume(box SpatialBox, radius float64) (SpatialBox, error) {
	if !ConnectorFinite(radius) || radius <= 0 {
		return box, fmt.Errorf("invalid cylinder radius")
	}
	for k := range box.Lo {
		if !ConnectorFinite(box.Lo[k]) || !ConnectorFinite(box.Hi[k]) || box.Hi[k] <= box.Lo[k] {
			return box, fmt.Errorf("invalid cylinder bounds")
		}
	}
	v := &cylinderVolume{center: [2]float64{box.Lo[0] + (box.Hi[0]-box.Lo[0])/2, box.Lo[1] + (box.Hi[1]-box.Lo[1])/2}, radius: radius, bottom: box.Lo[2], height: box.Hi[2] - box.Lo[2]}
	for k := 0; k < 2; k++ {
		box.Lo[k] = v.center[k] - radius
		box.Hi[k] = v.center[k] + radius
		if !ConnectorFinite(box.Lo[k]) || !ConnectorFinite(box.Hi[k]) {
			return box, fmt.Errorf("invalid cylinder extent")
		}
	}
	box.cylinder = v
	return box, nil
}

func (v *cylinderVolume) intervals(a, b [3]float64) ([][2]float64, error) {
	for k := range a {
		if !ConnectorFinite(a[k]) || !ConnectorFinite(b[k]) {
			return nil, fmt.Errorf("invalid cylinder query")
		}
	}
	if a == b {
		return nil, nil
	}
	lo, hi := 0., 1.
	az, bz := a[2]-v.bottom, b[2]-v.bottom
	if az == bz {
		if az <= 0 || az >= v.height {
			return nil, nil
		}
	} else {
		t0, t1 := -az/(bz-az), (v.height-az)/(bz-az)
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		lo = math.Max(lo, t0)
		hi = math.Min(hi, t1)
	}
	if hi <= lo {
		return nil, nil
	}
	// Normalize locally; the perpendicular distance formulation avoids subtracting
	// two large, almost equal quadratic discriminant terms for distant endpoints.
	x, y := (a[0]-v.center[0])/v.radius, (a[1]-v.center[1])/v.radius
	dx, dy := (b[0]-a[0])/v.radius, (b[1]-a[1])/v.radius
	length := math.Hypot(dx, dy)
	if !ConnectorFinite(x) || !ConnectorFinite(y) || !ConnectorFinite(length) {
		return nil, fmt.Errorf("unresolved cylinder query")
	}
	if length == 0 {
		if math.Hypot(x, y) >= 1 {
			return nil, nil
		}
	} else {
		ux, uy := dx/length, dy/length
		distance := math.Abs(x*uy - y*ux)
		if distance >= 1 {
			return nil, nil
		}
		middle := -(x*ux + y*uy) / length
		half := math.Sqrt((1-distance)*(1+distance)) / length
		lo = math.Max(lo, middle-half)
		hi = math.Min(hi, middle+half)
	}
	if !ConnectorFinite(lo) || !ConnectorFinite(hi) {
		return nil, fmt.Errorf("unresolved cylinder query")
	}
	if hi <= lo {
		return nil, nil
	}
	return [][2]float64{{lo, hi}}, nil
}
