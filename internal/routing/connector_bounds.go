package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// Bound the submitted path, including the full round stroke. Quadratic control
// Points are not on the curve; use its analytic extrema so a large control hull
// does not needlessly shrink the diagram when fit to the viewport. The one-unit
// guard also absorbs viewBox decimal rounding. This is SVG-user-space geometry,
// not a promise about the antialias footprint at arbitrary export scales.
func ConnectorStrokeBounds(points [][2]float64, curved bool, width float64) svgdoc.MinSvgRect {
	b := svgdoc.MinSvgRect{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}
	add := func(p [2]float64) {
		b.MinX, b.MinY = math.Min(b.MinX, p[0]), math.Min(b.MinY, p[1])
		b.MaxX, b.MaxY = math.Max(b.MaxX, p[0]), math.Max(b.MaxY, p[1])
	}
	if curved && len(points) == 3 {
		q := geometry.Quadratic{points[0], points[1], points[2]}
		add(q[0])
		add(q[2])
		for k := 0; k < 2; k++ {
			den := (q[0][k] - q[1][k]) + (q[2][k] - q[1][k])
			if den != 0 {
				t := (q[0][k] - q[1][k]) / den
				if t > 0 && t < 1 {
					add(q.At(t))
				}
			}
		}
	} else {
		for _, p := range points {
			add(p)
		}
	}
	radius := width/2 + 1
	b.MinX, b.MinY, b.MaxX, b.MaxY = b.MinX-radius, b.MinY-radius, b.MaxX+radius, b.MaxY+radius
	return b
}
