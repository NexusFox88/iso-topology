package geometry

import (
	"math"
)

// PlanPoint is a world-space point (a crossing location).
type PlanPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// planZTol absorbs small z-gaps (a chip resting on a plate) so "same floor"
// stays robust. planThinH is the height below which a part is flat decoration
// (a silkscreen frame, an inlay) rather than a body worth routing around.
const (
	planZTol  = 6.0
	PlanThinH = 2.0
)

// EdgeZLevel is the mid-height of an edge's two endpoints.
func EdgeZLevel(a, b PlanRect) float64 {
	return ((a.Z + a.H/2) + (b.Z + b.H/2)) / 2
}

// SameFloor reports whether an obstacle shares the edge's height band. Things
// stacked clearly above or below (e.g. the substrate plates a chip sits on) are
// not obstacles in the flattened top-down view, only co-located by projection.
func SameFloor(edgeZ float64, r PlanRect) bool {
	return edgeZ >= r.Z-planZTol && edgeZ <= r.Z+r.H+planZTol
}

// EnclosesBoth reports whether r contains BOTH endpoints' footprints in x,y —
// i.e. r is a shared backplane/substrate the two nodes sit on. A route between
// them runs across that plate (a PCB trace), not "through" an obstacle, so it
// must not be flagged as tunnelling.
func EnclosesBoth(r, a, b PlanRect) bool {
	in := func(c PlanRect) bool {
		return r.X <= c.X && c.X+c.W <= r.X+r.W && r.Y <= c.Y && c.Y+c.D <= r.Y+r.D
	}
	return in(a) && in(b)
}

func PlanLen(pts [][2]float64) float64 {
	var l float64
	for i := 1; i < len(pts); i++ {
		l += math.Abs(pts[i][0]-pts[i-1][0]) + math.Abs(pts[i][1]-pts[i-1][1])
	}
	return l
}

// PlanBends counts genuine turns (a non-zero cross product between consecutive
// segment directions); collinear or zero-length joints don't count.
func PlanBends(pts [][2]float64) int {
	b := 0
	for i := 1; i < len(pts)-1; i++ {
		ax, ay := pts[i][0]-pts[i-1][0], pts[i][1]-pts[i-1][1]
		bx, by := pts[i+1][0]-pts[i][0], pts[i+1][1]-pts[i][1]
		if math.Abs(ax*by-ay*bx) > 1e-9 {
			b++
		}
	}
	return b
}

// SegInt returns the proper (interior) intersection of segments ab and cd, if
// any. Endpoints that merely touch (shared corners, T-junctions) are excluded.
func SegInt(a, b, c, d [2]float64) (PlanPoint, bool) {
	rx, ry := b[0]-a[0], b[1]-a[1]
	sx, sy := d[0]-c[0], d[1]-c[1]
	den := rx*sy - ry*sx
	if math.Abs(den) < 1e-9 {
		return PlanPoint{}, false // parallel / degenerate
	}
	t := ((c[0]-a[0])*sy - (c[1]-a[1])*sx) / den
	u := ((c[0]-a[0])*ry - (c[1]-a[1])*rx) / den
	const eps = 1e-6
	if t > eps && t < 1-eps && u > eps && u < 1-eps {
		return PlanPoint{X: a[0] + t*rx, Y: a[1] + t*ry}, true
	}
	return PlanPoint{}, false
}

// RouteHitsRect reports whether any segment of a route passes through the
// interior of a rect (inset slightly so grazing a face or corner doesn't count).
func RouteHitsRect(pts [][2]float64, r PlanRect) bool {
	const in = 3.0
	x0, y0, x1, y1 := r.X+in, r.Y+in, r.X+r.W-in, r.Y+r.D-in
	if x1 <= x0 || y1 <= y0 {
		return false
	}
	inside := func(p [2]float64) bool { return p[0] > x0 && p[0] < x1 && p[1] > y0 && p[1] < y1 }
	corners := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		if inside(a) || inside(b) {
			return true
		}
		for k := 0; k < 4; k++ {
			if _, ok := SegInt(a, b, corners[k], corners[(k+1)%4]); ok {
				return true
			}
		}
	}
	return false
}

func RectsOverlap(a, b PlanRect) bool {
	const eps = 1.0
	// Ground footprint (x,y) must overlap.
	if !(a.X+eps < b.X+b.W && b.X+eps < a.X+a.W &&
		a.Y+eps < b.Y+b.D && b.Y+eps < a.Y+a.D) {
		return false
	}
	// ...AND the two parts must share a vertical band. Parts stacked on
	// different floors (one placed `above` another — a topper, a chip resting on
	// a plate) deliberately share an x,y footprint but do NOT collide; counting
	// them as overlaps produced a phantom the layout could never resolve by
	// nudging gaps. planZTol absorbs a small resting/rounding gap, and a near-
	// flat decoration (h≈0) contributes no band, so neither reads as a collision.
	zLo, zHi := a.Z, a.Z+a.H
	if b.Z > zLo {
		zLo = b.Z
	}
	if b.Z+b.H < zHi {
		zHi = b.Z + b.H
	}
	return zHi-zLo > planZTol
}
