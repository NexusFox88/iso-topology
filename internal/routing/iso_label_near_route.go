package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
)

// NearbyIsoLabel uses the real body silhouettes to keep a short edge's label
// close to its stroke. Axis-aligned body boxes can otherwise send a label far
// into empty space even though the diagonal gap beside the edge is available.
func NearbyIsoLabel(points [][2]float64, width, currentX, currentY float64, bodies []geometry.ScreenRegion, pills []geometry.ScreenRect) (float64, float64, bool) {
	distance := math.Inf(1)
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		den := dx*dx + dy*dy
		if den == 0 {
			continue
		}
		t := math.Max(0, math.Min(1, ((currentX-a[0])*dx+(currentY-a[1])*dy)/den))
		distance = math.Min(distance, math.Hypot(currentX-a[0]-t*dx, currentY-a[1]-t*dy))
	}
	if distance <= 40 {
		return 0, 0, false
	}
	_, length := isoSimpleMeasure(points)
	if length < 1 || length > width*1.6 {
		return 0, 0, false
	}
	for _, offset := range []float64{18, 24, 32, 40} {
		for _, fraction := range []float64{.5, .35, .65} {
			for _, sign := range []float64{-1, 1} {
				want, walked := length*fraction, 0.0
				for i := 1; i < len(points); i++ {
					a, b := points[i-1], points[i]
					dx, dy := b[0]-a[0], b[1]-a[1]
					l := math.Hypot(dx, dy)
					if l < .01 {
						continue
					}
					if walked+l < want {
						walked += l
						continue
					}
					t := (want - walked) / l
					x, y := a[0]+t*dx-sign*dy/l*offset, a[1]+t*dy+sign*dx/l*offset
					rect := geometry.ScreenRect{X0: x - width/2 - 2, Y0: y - 12, X1: x + width/2 + 2, Y1: y + 12}
					if geometry.Collides(rect, pills) {
						break
					}
					region := geometry.ScreenRegion{{{rect.X0, rect.Y0}, {rect.X1, rect.Y0}, {rect.X1, rect.Y1}, {rect.X0, rect.Y1}}}
					clear := true
					for _, body := range bodies {
						if geometry.RegionIntersectionArea(region, body) > .01 {
							clear = false
							break
						}
					}
					if clear {
						for _, span := range ObserveConnectorCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, []ConnectorPaintPart{{Region: region}}).Spans {
							if len(span.OpaqueParts) > 0 {
								clear = false
								break
							}
						}
					}
					if clear {
						return x, y, true
					}
					break
				}
			}
		}
	}
	return 0, 0, false
}
