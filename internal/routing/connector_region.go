package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

func PartBodyRegion(p scene.PartInfo, tx, ty float64) geometry.ScreenRegion {
	body := p.Body
	if body == nil {
		// Compatibility for callers constructing partInfo directly. Production
		// renderers carry the resolved body, including original default intent.
		b := iso25d.ShapeBody(p.Shape, iso25d.ConvertOpts{Width: p.W, Depth: p.D, Height: p.H, Sides: p.Sides})
		body = &b
	}
	x, y := geometry.ProjectIso(p.OffWX, p.OffWY, p.OffWZ)
	r := make(geometry.ScreenRegion, len(body.Polygons))
	for i, poly := range body.Polygons {
		r[i] = make([][2]float64, len(poly))
		for j, q := range poly {
			r[i][j] = [2]float64{q[0] + x + tx, q[1] + y + ty}
		}
	}
	return r
}

// projectedBodyAnchor projects a nominal cardinal port onto the outermost
// body boundary along its screen direction from the body's reference centre.
// It works even if that centre is in a concave cutout. No convex hull is used.
// This is a screen docking contract; it does not assert a physical 3D face port.
func projectedBodyAnchor(p scene.PartInfo, wx, wy, z float64) (float64, float64, bool) {
	region := PartBodyRegion(p, 0, 0)
	cx, cy := geometry.ProjectIso(p.OffWX+p.W/2, p.OffWY+p.D/2, p.OffWZ+p.H/2)
	sx, sy := geometry.ProjectIso(wx, wy, z)
	dx, dy := sx-cx, sy-cy
	if math.Hypot(dx, dy) < 1e-8 {
		return wx, wy, false
	}
	best := math.Inf(-1)
	for _, poly := range region {
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			ex, ey := b[0]-a[0], b[1]-a[1]
			den := dx*ey - dy*ex
			if math.Abs(den) < 1e-10 {
				continue
			}
			t := ((a[0]-cx)*ey - (a[1]-cy)*ex) / den
			u := ((a[0]-cx)*dy - (a[1]-cy)*dx) / den
			if t >= 0 && u >= -1e-9 && u <= 1+1e-9 {
				best = math.Max(best, t)
			}
		}
	}
	if math.IsInf(best, -1) {
		// A ray can miss every lobe of a concave body. In that case use the
		// closest actual boundary to the nominal port, never the empty bbox.
		distance := math.Inf(1)
		for _, poly := range region {
			for i, a := range poly {
				b := poly[(i+1)%len(poly)]
				ex, ey := b[0]-a[0], b[1]-a[1]
				den := ex*ex + ey*ey
				if den == 0 {
					continue
				}
				u := math.Max(0, math.Min(1, ((sx-a[0])*ex+(sy-a[1])*ey)/den))
				x, y := a[0]+u*ex, a[1]+u*ey
				if dist := math.Hypot(x-sx, y-sy); dist < distance {
					distance, cx, cy = dist, x, y
				}
			}
		}
		if math.IsInf(distance, 1) {
			return wx, wy, false
		}
		sx, sy = cx, cy
	} else {
		sx, sy = cx+best*dx, cy+best*dy
	}
	// projectIso(x,y,z) = (cos30*(x-y), .5*(x+y)-z).
	xMinusY, xPlusY := sx/iso25d.Cos30, 2*(sy+z)
	return (xPlusY + xMinusY) / 2, (xPlusY - xMinusY) / 2, true
}

// Clip only the connected interior portion at the endpoint. Checking all
// interval boundaries also handles a segment that exits and re-enters a
// concavity even though both its vertices are inside.
func ClipRouteEndRegion(pts [][2]float64, region geometry.ScreenRegion, inset float64) [][2]float64 {
	return ClipRouteEndRegionTracked(pts, region, inset, nil)
}

func ClipRouteEndRegionTracked(pts [][2]float64, region geometry.ScreenRegion, inset float64, trace *ConnectorPathTrace) [][2]float64 {
	if len(pts) < 2 || !region.ContainsEndpoint(pts[len(pts)-1]) {
		return pts
	}
	for i := len(pts) - 1; i >= 1; i-- {
		a, b := pts[i-1], pts[i]
		q := geometry.Quadratic{a, {(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}, b}
		t, found := q.EndpointBoundaryRegion(region, false)
		if !found {
			continue
		}
		entry := q.At(t)
		dx, dy := entry[0]-a[0], entry[1]-a[1]
		if length := math.Hypot(dx, dy); length > inset {
			entry[0] -= dx / length * inset
			entry[1] -= dy / length * inset
			t *= (length - inset) / length
		}
		trace.ClipEnd(i-1, t)
		return append(append([][2]float64{}, pts[:i]...), entry)
	}
	return pts
}

func ClipRouteStartRegion(pts [][2]float64, region geometry.ScreenRegion, inset float64) [][2]float64 {
	return ClipRouteStartRegionTracked(pts, region, inset, nil)
}

func ClipRouteStartRegionTracked(pts [][2]float64, region geometry.ScreenRegion, inset float64, trace *ConnectorPathTrace) [][2]float64 {
	rev := make([][2]float64, len(pts))
	for i, p := range pts {
		rev[len(pts)-1-i] = p
	}
	trace.Reverse()
	rev = ClipRouteEndRegionTracked(rev, region, inset, trace)
	trace.Reverse()
	out := make([][2]float64, len(rev))
	for i, p := range rev {
		out[len(rev)-1-i] = p
	}
	return out
}
