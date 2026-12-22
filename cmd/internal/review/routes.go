package review

import (
	"math"
	"slices"

	iso "github.com/NexusFox88/iso-topology"
)

type Routes struct {
	Unchanged  int           `json:"unchanged"`
	Changed    []RouteChange `json:"changed,omitempty"`
	Unverified []Unverified  `json:"unverified,omitempty"`
}

type RouteChange struct {
	Edge
	Before         Metrics `json:"before"`
	After          Metrics `json:"after"`
	WorldChanged   bool    `json:"world_changed"`
	DrawingChanged bool    `json:"drawing_changed"`
}

type Metrics struct {
	Length float64 `json:"length"`
	Bends  int     `json:"bends"`
}

type Unverified struct {
	Edge
	Count  int    `json:"count"`
	Reason string `json:"reason"`
}

// World is the pre-clip track in diagram units. Drawing records the actual
// submitted stroke, including endpoint clipping and any height changes.
// Compare both, removing only the renderer's common projection origin.
func (r *Routes) compare(edge Edge, a, b iso.ConnectorRoute) {
	if !available(a) || !available(b) {
		r.Unverified = append(r.Unverified, Unverified{edge, 1, "missing comparable route geometry"})
		return
	}
	old, now := simplify(a.World, worldEps), simplify(b.World, worldEps)
	world := !same(old, now, worldEps)
	drawing := a.Drawing.Kind != b.Drawing.Kind || !same(stroke(a.Drawing), stroke(b.Drawing), svgEps)
	if !world && !drawing {
		r.Unchanged++
		return
	}
	r.Changed = append(r.Changed, RouteChange{edge, measure(old, a.Drawing.Kind), measure(now, b.Drawing.Kind), world, drawing})
}

func available(r iso.ConnectorRoute) bool {
	return len(r.World) >= 2 && r.Drawing != nil && len(r.Drawing.Points) >= 2
}

type point = [2]float64

// The renderer rounds World to three decimals and SVG to two. Allow one
// rounding interval on each axis when comparing independently rounded paths.
const (
	worldEps = 0.0015
	svgEps   = 0.015
)

func stroke(d *iso.ConnectorDrawing) []point {
	pts := slices.Clone(d.Points)
	for i := range pts {
		pts[i][0] -= d.ProjectionOrigin[0]
		pts[i][1] -= d.ProjectionOrigin[1]
	}
	// The middle point of a quadratic is a control point.
	if d.Kind == "quadratic" {
		return pts
	}
	return simplify(pts, svgEps)
}

func distance(a, b point) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

func same(a, b []point, eps float64) bool {
	return slices.EqualFunc(a, b, func(x, y point) bool { return distance(x, y) <= eps })
}

// Drop duplicate vertices and points on the segment between their neighbors.
// A collinear reversal is a real detour and must survive normalization.
func simplify(pts []point, eps float64) []point {
	out := make([]point, 0, len(pts))
	for _, c := range pts {
		if len(out) > 0 && distance(out[len(out)-1], c) <= eps {
			continue
		}
		for len(out) >= 2 {
			a, b := out[len(out)-2], out[len(out)-1]
			dx, dy := c[0]-a[0], c[1]-a[1]
			u, v := b[0]-a[0], b[1]-a[1]
			dot := u*dx + v*dy
			if dot <= 0 || dot >= dx*dx+dy*dy || math.Abs(u*dy-v*dx) > eps*math.Hypot(dx, dy) {
				break
			}
			out = out[:len(out)-1]
		}
		out = append(out, c)
	}
	return out
}

func measure(path []point, kind string) Metrics {
	var m Metrics
	for i := 1; i < len(path); i++ {
		m.Length += distance(path[i-1], path[i])
	}
	m.Length = math.Round(m.Length*1000) / 1000
	// The renderer samples curves. Those samples are not individual elbows.
	if kind != "quadratic" {
		m.Bends = max(0, len(path)-2)
	}
	return m
}
