package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
)

// NearbyIsoLabel uses the real body silhouettes to keep a displaced edge's label
// close to its stroke. Axis-aligned body boxes can otherwise send a label far
// into empty space even though the diagonal gap beside the edge is available.
func NearbyIsoLabel(points [][2]float64, width, currentX, currentY float64, bodies []geometry.ScreenRegion, pills []geometry.ScreenRect, otherStrokes ...ConnectorTextStroke) (float64, float64, bool) {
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
	current := geometry.ScreenRect{X0: currentX - width/2 - 2, Y0: currentY - 12, X1: currentX + width/2 + 2, Y1: currentY + 12}
	colliding := geometry.Collides(current, pills)
	if distance <= 40 && !colliding {
		return 0, 0, false
	}
	_, length := isoSimpleMeasure(points)
	// A narrow label can still cover most of a diagonal route: its vertical
	// extent matters too. Once displaced, association must be restored
	// regardless of the route-length / text-width ratio.
	if length < 1 {
		return 0, 0, false
	}
	offsets, fractions := []float64{18, 24, 32, 40}, []float64{.5, .35, .65}
	if colliding {
		offsets = append(offsets, 48, 56, 64, 80, 96, 112, 128)
		fractions = append(fractions, .2, .8, .1, .9)
	}
	bestScore, bestX, bestY := math.Inf(1), 0.0, 0.0
	for _, offset := range offsets {
		for _, fraction := range fractions {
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
					if clear && !colliding {
						for _, span := range ObserveConnectorCoverage(&ConnectorDrawing{Kind: "polyline", Points: points}, []ConnectorPaintPart{{Region: region}}).Spans {
							if len(span.OpaqueParts) > 0 {
								clear = false
								break
							}
						}
					}
					if clear {
						if !colliding && !ConnectorTextStrokeHits(rect, otherStrokes) {
							return x, y, true
						}
						// A dense junction may leave no stroke-free label slot.
						// Separate unreadable overlapping text first, preserving
						// body clearance and minimizing crossed stroke envelopes.
						if colliding {
							score := offset
							for _, stroke := range otherStrokes {
								if ConnectorTextStrokeHits(rect, []ConnectorTextStroke{stroke}) {
									score += 8
								}
							}
							if score < bestScore {
								bestScore, bestX, bestY = score, x, y
							}
						}
					}
					break
				}
			}
		}
	}
	if !math.IsInf(bestScore, 1) {
		return bestX, bestY, true
	}
	return 0, 0, false
}
