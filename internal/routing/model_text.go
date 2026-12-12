package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/iso25d"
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

// PlaceModelCaptionClear searches locally against producer-supplied geometry.
// Diagonal connector AABBs are not clearance evidence: a long diagonal can
// otherwise reserve almost an entire group. The caller supplies actual strokes
// and bodies; a bounded search falls back to the conservative legacy placement.
func PlaceModelCaptionClear(w, h float64, owner geometry.ScreenRect, prefX, prefY float64, blocked func(geometry.ScreenRect) bool) (float64, float64, bool) {
	pref := geometry.ScreenRect{X0: prefX, Y0: prefY, X1: prefX + w, Y1: prefY + h}
	if !blocked(pref) {
		return prefX, prefY, true
	}
	bx, by, best := 0., 0., math.Inf(1)
	for _, gap := range []float64{10, 18, 26, 42, 66, 98} {
		for _, d := range [][2]float64{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
			x, y := owner.Cx()-w/2, owner.Cy()-h/2
			switch {
			case d[1] > 0:
				y = owner.Y1 + gap
			case d[1] < 0:
				y = owner.Y0 - gap - h
			case d[0] > 0:
				x = owner.X1 + gap
			default:
				x = owner.X0 - gap - w
			}
			for _, shift := range []float64{0, -16, 16, -32, 32, -64, 64} {
				px, py := x+d[1]*shift, y+d[0]*shift
				box := geometry.ScreenRect{X0: px, Y0: py, X1: px + w, Y1: py + h}
				score := math.Hypot(box.Cx()-owner.Cx(), box.Cy()-owner.Cy())
				if score >= best || blocked(box) {
					continue
				}
				bx, by, best = px, py, score
			}
		}
	}
	return bx, by, !math.IsInf(best, 1)
}

// ModelCaptionBodyHits uses union faces, preserving the empty corners of an
// isometric footprint. A box is blocked by polygon interior or boundary ink.
func ModelCaptionBodyHits(box geometry.ScreenRect, region geometry.ScreenRegion) bool {
	for _, poly := range region {
		if len(poly) < 3 {
			continue
		}
		bounds := geometry.ScreenRect{X0: poly[0][0], Y0: poly[0][1], X1: poly[0][0], Y1: poly[0][1]}
		for _, p := range poly {
			bounds.X0 = math.Min(bounds.X0, p[0])
			bounds.Y0 = math.Min(bounds.Y0, p[1])
			bounds.X1 = math.Max(bounds.X1, p[0])
			bounds.Y1 = math.Max(bounds.Y1, p[1])
		}
		bounds.X0 -= 1.5
		bounds.Y0 -= 1.5
		bounds.X1 += 1.5
		bounds.Y1 += 1.5
		if !box.Intersects(bounds) {
			continue
		}
		for _, p := range poly {
			if p[0] >= box.X0 && p[0] <= box.X1 && p[1] >= box.Y0 && p[1] <= box.Y1 {
				return true
			}
		}
		for _, p := range [][2]float64{{box.X0, box.Y0}, {box.X1, box.Y0}, {box.X1, box.Y1}, {box.X0, box.Y1}} {
			if geometry.PolygonContains(p, poly) {
				return true
			}
		}
		for j, a := range poly {
			if ConnectorTextStrokeHits(box, []ConnectorTextStroke{{A: a, B: poly[(j+1)%len(poly)], Radius: 1.5}}) {
				return true
			}
		}
	}
	return false
}

// ModelCaptionMount chooses a broad horizontal mounting plane from the actual
// submitted triangles. Small raised details do not displace the name. This is
// only a proposed plane; ModelCaptionFits certifies its actual visible area.
func ModelCaptionMount(body *iso25d.ProjectedBody) ([3]float64, bool) {
	if body == nil || body.TopAnchor == nil {
		return [3]float64{}, false
	}
	type plane struct{ x0, y0, x1, y1, z float64 }
	var planes []plane
	for _, t := range body.SurfaceTriangles {
		if math.Abs(t[0][2]-t[1][2])+math.Abs(t[0][2]-t[2][2]) > 1e-7 {
			continue
		}
		j := -1
		for i, p := range planes {
			if math.Abs(p.z-t[0][2]) < 1e-7 {
				j = i
				break
			}
		}
		if j < 0 {
			planes = append(planes, plane{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1), t[0][2]})
			j = len(planes) - 1
		}
		p := &planes[j]
		for _, v := range t {
			p.x0, p.y0, p.x1, p.y1 = math.Min(p.x0, v[0]), math.Min(p.y0, v[1]), math.Max(p.x1, v[0]), math.Max(p.y1, v[1])
		}
	}
	best := 0.0
	anchor := *body.TopAnchor
	for _, p := range planes {
		area := (p.x1 - p.x0) * (p.y1 - p.y0)
		if area <= best {
			continue
		}
		best, anchor = area, [3]float64{(p.x0 + p.x1) / 2, (p.y0 + p.y1) / 2, p.z}
	}
	return anchor, best > 0
}

// ModelCaptionFits requires one continuous horizontal mounting surface and
// excludes raised attachments. Testing the whole body silhouette would let a
// label span a hole or bridge different levels of a compound node.
func ModelCaptionFits(body *iso25d.ProjectedBody, z float64, box geometry.ScreenRect) bool {
	if body == nil {
		return false
	}
	var plane, raised geometry.ScreenRegion
	for _, t := range body.SurfaceTriangles {
		poly := make([][2]float64, 3)
		onPlane, above := true, false
		for i, v := range t {
			poly[i][0], poly[i][1] = geometry.ProjectIso(v[0], v[1], v[2])
			onPlane = onPlane && math.Abs(v[2]-z) < 1e-7
			above = above || v[2] > z+1e-7
		}
		if onPlane {
			plane = append(plane, poly)
		} else if above {
			raised = append(raised, poly)
		}
	}
	return geometry.TrianglesCoverRect(plane, box) && !ModelCaptionBodyHits(box, raised)
}
