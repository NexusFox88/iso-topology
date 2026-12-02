package geometry

import (
	"math"
	"sort"
)

type Quadratic [3][2]float64

func (q Quadratic) At(t float64) [2]float64 {
	u := 1 - t
	return [2]float64{
		u*u*q[0][0] + 2*u*t*q[1][0] + t*t*q[2][0],
		u*u*q[0][1] + 2*u*t*q[1][1] + t*t*q[2][1],
	}
}

// Portion preserves the exact locus and tangents of q on [lo, hi]. Its
// control follows from the derivative at lo, with the parameter rescaled.
func (q Quadratic) Portion(lo, hi float64) Quadratic {
	a, b := q.At(lo), q.At(hi)
	var c [2]float64
	for k := range c {
		c[k] = a[k] + (hi-lo)*((1-lo)*(q[1][k]-q[0][k])+lo*(q[2][k]-q[1][k]))
	}
	return Quadratic{a, c, b}
}

// QuadraticRoots uses the stable quadratic formula to avoid cancelling a
// near-zero root. Scaling also makes the linear/tangent limits predictable.
func QuadraticRoots(a, b, c float64) []float64 {
	s := math.Max(math.Abs(a), math.Max(math.Abs(b), math.Abs(c)))
	if s == 0 {
		return nil // the curve lies on the supporting line
	}
	a, b, c = a/s, b/s, c/s
	if math.Abs(a) < 1e-14 {
		if math.Abs(b) < 1e-14 {
			return nil
		}
		return []float64{-c / b}
	}
	d := b*b - 4*a*c
	if d < -1e-14*(b*b+math.Abs(4*a*c)) {
		return nil
	}
	if d <= 0 {
		return []float64{-b / (2 * a)}
	}
	u := -.5 * (b + math.Copysign(math.Sqrt(d), b))
	return []float64{u / a, c / u}
}

// PolygonContains includes the boundary and supports concave simple outlines.
// Tangencies are classified by open intervals, not by an assumed root order.
func PolygonContains(p [2]float64, poly [][2]float64) bool {
	const epsilon = 1e-8
	inside := false
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		if math.Abs((p[0]-a[0])*dy-(p[1]-a[1])*dx) <= epsilon*math.Max(1, math.Hypot(dx, dy)) &&
			p[0] >= math.Min(a[0], b[0])-epsilon && p[0] <= math.Max(a[0], b[0])+epsilon &&
			p[1] >= math.Min(a[1], b[1])-epsilon && p[1] <= math.Max(a[1], b[1])+epsilon {
			return true
		}
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
			inside = !inside
		}
	}
	return inside
}

// EndpointBoundary finds the boundary of the contiguous endpoint portion
// inside poly. Intersections are exact quadratic/edge roots. A tangent alone
// never clips the curve. All-inside curves have no exposed endpoint to dock;
// leave them intact for the existing renderer's overlap behavior.
func (q Quadratic) EndpointBoundary(poly [][2]float64, start bool) (float64, bool) {
	return q.EndpointBoundaryRegion(ScreenRegion{poly}, start)
}

func (q Quadratic) EndpointBoundaryRegion(region ScreenRegion, start bool) (float64, bool) {
	end := 1.0
	if start {
		end = 0
	}
	if !region.ContainsEndpoint(q.At(end)) {
		return end, false
	}
	ts := []float64{0, 1}
	for _, poly := range region {
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			dx, dy := b[0]-a[0], b[1]-a[1]
			den := dx*dx + dy*dy
			if den < 1e-20 {
				continue
			}
			cross := func(x, y float64) float64 { return x*dy - y*dx }
			roots := QuadraticRoots(
				cross(q[0][0]-2*q[1][0]+q[2][0], q[0][1]-2*q[1][1]+q[2][1]),
				2*cross(q[1][0]-q[0][0], q[1][1]-q[0][1]),
				cross(q[0][0]-a[0], q[0][1]-a[1]))
			for _, t := range roots {
				if t < -1e-10 || t > 1+1e-10 {
					continue
				}
				t = math.Max(0, math.Min(1, t))
				p := q.At(t)
				u := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / den
				if u >= -1e-10 && u <= 1+1e-10 {
					ts = append(ts, t)
				}
			}
		}
	}
	sort.Float64s(ts)
	boundary, found := end, false
	for i := 1; i < len(ts); i++ {
		if ts[i]-ts[i-1] < 1e-12 || region.Contains(q.At((ts[i]+ts[i-1])/2)) {
			continue
		}
		if start {
			return ts[i-1], true
		}
		boundary, found = ts[i], true
	}
	return boundary, found
}

type curveSample struct {
	P [2]float64
	T float64
}

// Samples adapts to SCREEN-space curvature, with a bounded subdivision count.
// A control point within tolerance of its chord segment bounds the quadratic's
// deviation by that tolerance (convex hull property). Samples serve labels,
// collision rectangles and short endpoint insets; SVG still emits an exact Q.
func (q Quadratic) Samples(tolerance float64) []curveSample {
	out := []curveSample{{q[0], 0}}
	var split func(Quadratic, float64, float64, int)
	split = func(c Quadratic, lo, hi float64, depth int) {
		dx, dy := c[2][0]-c[0][0], c[2][1]-c[0][1]
		t := 0.0
		if den := dx*dx + dy*dy; den > 0 {
			t = math.Max(0, math.Min(1, ((c[1][0]-c[0][0])*dx+(c[1][1]-c[0][1])*dy)/den))
		}
		d := math.Hypot(c[1][0]-c[0][0]-t*dx, c[1][1]-c[0][1]-t*dy)
		if d <= tolerance || depth == 16 {
			out = append(out, curveSample{c[2], hi})
			return
		}
		mid := (lo + hi) / 2
		split(c.Portion(0, .5), lo, mid, depth+1)
		split(c.Portion(.5, 1), mid, hi, depth+1)
	}
	split(q, 0, 1, 0)
	return out
}

// Bound the submitted path, including the full round stroke. Quadratic control
// Points are not on the curve; use its analytic extrema so a large control hull
// does not needlessly shrink the diagram when fit to the viewport. The one-unit
// guard also absorbs viewBox decimal rounding. This is SVG-user-space geometry,
// not a promise about the antialias footprint at arbitrary export scales.
func ConnectorStrokeBounds(points [][2]float64, curved bool, width float64) ScreenRect {
	b := ScreenRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
	add := func(p [2]float64) {
		b.X0, b.Y0 = math.Min(b.X0, p[0]), math.Min(b.Y0, p[1])
		b.X1, b.Y1 = math.Max(b.X1, p[0]), math.Max(b.Y1, p[1])
	}
	if curved && len(points) == 3 {
		q := Quadratic{points[0], points[1], points[2]}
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
	b.X0, b.Y0, b.X1, b.Y1 = b.X0-radius, b.Y0-radius, b.X1+radius, b.Y1+radius
	return b
}
