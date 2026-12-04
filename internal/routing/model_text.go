package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
)

// RefineModelConnectorText places blocked labels beside short model routes.
// All candidates are checked against submitted faces, stroke envelopes, arrows
// and every settled peer label. Work exhaustion retains the prior placement.
// This only runs when the caller promises to place captions afterwards.
func RefineModelConnectorText(positions []ConnectorTextPlacement, requests []ConnectorTextRequest, pills []geometry.ScreenRect, obstacles []ConnectorTextObstacle, strokes []ConnectorTextStroke, source ConnectorTextBodySource) []bool {
	changed := make([]bool, len(positions))
	if source == nil || len(pills) > 0 {
		return changed
	}
	needed := false
	for _, p := range positions {
		needed = needed || !p.Clear
	}
	if !needed {
		return changed
	}
	bodies, ok := source()
	if !ok || !bodies.DeferredCaptions {
		return changed
	}
	budget := 2000000
	for i, req := range requests {
		if positions[i].Clear || req.Curved {
			continue
		}
		boxes := append([]geometry.ScreenRect(nil), pills...)
		for _, o := range obstacles {
			if o.Owner < 0 {
				boxes = append(boxes, o.Rect)
			}
		}
		for j, p := range positions {
			if j != i {
				boxes = append(boxes, p.Box)
			}
		}
		total := geometry.PlanLen(req.Points)
		if total <= 0 {
			continue
		}
		found := false
		for _, offset := range []float64{18, 24, 32, 40, 56, 72} {
			for _, fraction := range []float64{.5, .35, .65} {
				walked := 0.0
				for k := 1; k < len(req.Points); k++ {
					a, b := req.Points[k-1], req.Points[k]
					dx, dy := b[0]-a[0], b[1]-a[1]
					length := math.Hypot(dx, dy)
					if length == 0 {
						continue
					}
					if walked+length < total*fraction {
						walked += length
						continue
					}
					t := (total*fraction - walked) / length
					for _, sign := range []float64{-1, 1} {
						x, y := a[0]+t*dx-sign*dy/length*offset, a[1]+t*dy+sign*dx/length*offset
						box := ConnectorTextBox(req, x, y)
						budget -= len(boxes) + len(strokes) + len(bodies.Borders) + len(bodies.Interiors)
						if budget < 0 {
							return changed
						}
						// Include the owner's stroke: a detached pill must not hide the short edge.
						if geometry.Collides(box, boxes) || ConnectorTextStrokeHits(box, strokes) || ConnectorTextStrokeHits(box, bodies.Borders) || ConnectorTextInteriorHits(box, bodies.Interiors) {
							continue
						}
						positions[i] = ConnectorTextPlacement{x, y, true, box}
						changed[i] = true
						found = true
						break
					}
					break
				}
				if found {
					break
				}
			}
			if found {
				break
			}
		}
	}
	return changed
}

// PlaceModelCaption preserves an already clear preferred placement. If blocked,
// choose the nearest free cardinal side rather than exhausting distant slots
// below the model first. Geometry stays authored; only the caption moves.
func PlaceModelCaption(w, h float64, owner geometry.ScreenRect, prefX, prefY float64, obstacles []geometry.ScreenRect) (float64, float64) {
	pref := geometry.ScreenRect{X0: prefX, Y0: prefY, X1: prefX + w, Y1: prefY + h}
	if !geometry.Collides(pref, obstacles) {
		return prefX, prefY
	}
	bx, by, best := prefX, prefY, math.Inf(1)
	for _, d := range [][2]float64{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
		x, y := owner.Cx()-w/2, owner.Cy()-h/2
		switch {
		case d[1] > 0:
			y = owner.Y1 + 10
		case d[1] < 0:
			y = owner.Y0 - 10 - h
		case d[0] > 0:
			x = owner.X1 + 10
		default:
			x = owner.X0 - 10 - w
		}
		x, y = freeTextBoxOnRay(geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + h}, d[0], d[1], obstacles)
		rect := geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + h}
		distance := screenRectDistance(rect, owner)
		if distance < best-1e-9 {
			bx, by, best = x, y, distance
		}
	}
	return bx, by
}
