package geometry

import "math"

// ConnectorArrowTriangle is the existing isometric arrow geometry, shared by
// SVG serialization and candidate clearance. Coordinates are not rounded here.
func ConnectorArrowTriangle(end, prev [2]float64, width float64) [][2]float64 {
	theta := math.Atan2(end[1]-prev[1], end[0]-prev[0])
	size := 6.0 + width
	tipX, tipY := end[0], end[1]
	b1x := tipX - size*math.Cos(theta) - size*.5*math.Sin(theta)
	b1y := tipY - size*math.Sin(theta) + size*.5*math.Cos(theta)
	b2x := tipX - size*math.Cos(theta) + size*.5*math.Sin(theta)
	b2y := tipY - size*math.Sin(theta) - size*.5*math.Cos(theta)
	return [][2]float64{{tipX, tipY}, {b1x, b1y}, {b2x, b2y}}
}
