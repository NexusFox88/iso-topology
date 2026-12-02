package diagnostics

import (
	"math"
	"reflect"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// RoutingDefectSum is the weighted crossing/tunnel sum the actuator
// optimizes, in readability.go's own weighting (tunnel 3, crossing 1).
func RoutingDefectSum(r ReadabilityReport) float64 {
	return WTunnel*float64(r.Tunnels) + WCrossing*float64(r.Crossings)
}

// RoutingDefectConnectors returns the set of connector indices whose REAL
// rendered iso route (in-memory collector, WS-E) participates in a tunnel or
// an edge-edge crossing — the same kernel and exclusions as evalGeom, but
// attributed per connector so the actuator knows which edge to escalate.
func RoutingDefectConnectors(scene *model.Node, theme *model.Theme, canvas *model.Canvas) map[int]bool {
	n := scenepkg.CloneSceneForEval(scene)
	rects, _, edges := render.BuildPlanModel(n, theme, canvas)
	real := IsoCollectedRoutes(n, theme, canvas, false)
	for i := range edges {
		if r, ok := real[edges[i].Ci]; ok {
			edges[i].Pts = r
		}
	}
	var leaves []geometry.PlanRect
	for _, r := range rects {
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	bad := map[int]bool{}
	for _, e := range edges {
		if routing.RouteTunnels(e.Pts, e.From.Id, e.To.Id, geometry.EdgeZLevel(e.From, e.To), leaves) > 0 {
			bad[e.Ci] = true
		}
	}
	for i := 0; i < len(edges); i++ {
		for j := i + 1; j < len(edges); j++ {
			if quality.EdgesAdjacent(edges[i], edges[j]) {
				continue // shared endpoint = hub, not a crossing (evalGeom)
			}
			if routesIntersect(edges[i].Pts, edges[j].Pts) {
				bad[edges[i].Ci] = true
				bad[edges[j].Ci] = true
			}
		}
	}
	return bad
}

// routesIntersect reports whether two polyline routes properly cross
// (interior intersection, endpoints touching excluded — segInt's rule).
func routesIntersect(a, b [][2]float64) bool {
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			if _, ok := geometry.SegInt(a[i-1], a[i], b[j-1], b[j]); ok {
				return true
			}
		}
	}
	return false
}

func IsoCrowdingRouteQuality(before, after render.SceneResult) bool {
	// Root dimensions include bodies, final route ink and export padding.
	// Two units cover integer rounding of the two independently moving bounds.
	frame := func(svg string) (float64, float64, bool) {
		root, err := svgdoc.FindRootSVG(svg)
		if err != nil {
			return 0, 0, false
		}
		_, _, w, h, err := svgdoc.ParseViewBox(svgdoc.ExtractAttr(root.Tag(), "viewBox"))
		return w, h, err == nil && w > 0 && h > 0
	}
	aw, ah, aok := frame(before.SVG)
	bw, bh, bok := frame(after.SVG)
	if !aok || !bok || bw > aw+2 || bh > ah+2 {
		return false
	}
	if len(before.Routes) != len(after.Routes) || !reflect.DeepEqual(before.ScreenLabels, after.ScreenLabels) || !reflect.DeepEqual(before.ConnectorLabels, after.ConnectorLabels) {
		return false
	}
	for i, a := range before.Routes {
		b := after.Routes[i]
		x, y := a.Drawing, b.Drawing
		if a.Index != b.Index || x == nil || y == nil || len(x.Points) < 2 || len(y.Points) < 2 || x.ProjectionOrigin != y.ProjectionOrigin ||
			x.Points[0] != y.Points[0] || x.Points[len(x.Points)-1] != y.Points[len(y.Points)-1] || !reflect.DeepEqual(x.Arrow, y.Arrow) {
			return false
		}
		if reflect.DeepEqual(x.Points, y.Points) {
			continue
		}
		// World length/turns protect the editable route; final screen length and
		// vertical variation prevent a hidden shortcut or a new visual tent.
		if geometry.PlanLen(b.World) > geometry.PlanLen(a.World)+1e-6 || geometry.PlanBends(b.World) > geometry.PlanBends(a.World) {
			return false
		}
		length := func(points [][2]float64) (float64, float64) {
			l, v := 0., 0.
			for j := 1; j < len(points); j++ {
				dx, dy := points[j][0]-points[j-1][0], points[j][1]-points[j-1][1]
				l += math.Hypot(dx, dy)
				v += math.Abs(dy)
			}
			return l, v
		}
		al, av := length(x.Points)
		bl, bv := length(y.Points)
		if bl > al+.03 || bv > av+.03 {
			return false
		}
		visible := func(c *routing.IsoRouteCrowding, index int) float64 {
			g := (*routing.IsoRouteCrowdingInk(c))[index]
			all := geometry.RegionArea(g.Total)
			if all <= 0 {
				return 0
			}
			return geometry.RegionArea(g.Raw) / all
		}
		if visible(after.IsoRouteCrowding, b.Index)+1e-9 < visible(before.IsoRouteCrowding, a.Index) {
			return false
		}
	}
	return true
}
