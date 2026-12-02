package render

import (
	"strconv"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	routingpkg "github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

// RouteCollector accumulates ConnectorRoutes while injectCompositeConnectors
// runs. A nil collector disables collection entirely (the default render
// path); a non-nil one only observes — it must never influence the SVG.
type RouteCollector struct {
	LabelConflicts bool // detailed diagnostics requested by report/candidate gate
	Routes         []routingpkg.ConnectorRoute
	Paint          []routingpkg.ConnectorPaintPart
	// Optional output owned by SceneResult. Legacy route-only collection does
	// not allocate or measure screen-label records.
	ScreenLabels *[]typography.ScreenLabel
	// Actual committed SVG body order, indexed by paint rank. GeometryIndex
	// remains the original data-part identity; DOM order drives native hits.
	PartPaint []SubmittedPartPaint
	// Historical planar metrics consume only World/Screen. Avoid calculating
	// body coverage for every search candidate until those consumers migrate.
	PreClipOnly bool
	// Producer-owned byte locations within connector-overlay. They distinguish
	// identical arrow polygons belonging to different edges, without a screen
	// geometry search or extra public SVG attributes.
	ArrowFragments []ConnectorArrowFragment
}

type SubmittedPartPaint struct {
	InstanceID    string `json:"instance_id"`
	GeometryIndex int    `json:"geometry_index"`
	PaintOrder    int    `json:"paint_order"`
}

type ConnectorArrowFragment struct {
	Index, Offset int
	Markup        string
}

// add records one connector's route. Routes with fewer than two points carry
// no geometry and are skipped — mirroring the regex path, which only ever saw
// connectors whose data-route held at least two corners.
func (rc *RouteCollector) add(index int, from, to, routing string, world, screen [][2]float64) *routingpkg.ConnectorRoute {
	if rc == nil || len(world) < 2 || len(world) != len(screen) {
		return nil
	}
	rc.Routes = append(rc.Routes, routingpkg.ConnectorRoute{
		Index:   index,
		From:    from,
		To:      to,
		Routing: routing,
		World:   append([][2]float64(nil), world...),
		Screen:  append([][2]float64(nil), screen...),
	})
	return &rc.Routes[len(rc.Routes)-1]
}

// BezierRouteSamples preserves the historical pre-clip scorecard's sample
// count. Its error is scale-dependent; it is NOT an exact final curve or a
// visibility oracle. Drawing retains the emitted quadratic's actual controls.
const BezierRouteSamples = 16

// sampleBezierRoute converts a drawn bezier connector into parallel
// screen/world polylines. pts is the emitted screen geometry ([start, ctrl,
// end] for the quadratic, or [start, end] when the chord degenerated); the
// world track is recovered by inverse-projecting each sample at a z that
// interpolates linearly between the two anchors' world heights (the same
// linear-z ruling that makes a straight world segment project to the drawn
// straight screen segment).
func sampleBezierRoute(pts [][2]float64, srcZ, tgtZ, tx, ty float64) (screen, world [][2]float64) {
	if len(pts) < 2 {
		return nil, nil
	}
	if len(pts) != 3 {
		// Degenerate chord: the injector drew a straight polyline.
		pts = [][2]float64{pts[0], pts[len(pts)-1]}
		for _, t := range []float64{0, 1} {
			p := pts[int(t)]
			wz := srcZ + t*(tgtZ-srcZ)
			wx, wy := geometry.IsoUnproject(p[0]-tx, p[1]-ty, wz)
			screen = append(screen, p)
			world = append(world, [2]float64{wx, wy})
		}
		return screen, world
	}
	p0, c, p2 := pts[0], pts[1], pts[2]
	for k := 0; k <= BezierRouteSamples; k++ {
		t := float64(k) / BezierRouteSamples
		mt := 1 - t
		sx := mt*mt*p0[0] + 2*t*mt*c[0] + t*t*p2[0]
		sy := mt*mt*p0[1] + 2*t*mt*c[1] + t*t*p2[1]
		wz := srcZ + t*(tgtZ-srcZ)
		wx, wy := geometry.IsoUnproject(sx-tx, sy-ty, wz)
		screen = append(screen, [2]float64{sx, sy})
		world = append(world, [2]float64{wx, wy})
	}
	return screen, world
}

// QuantRoute quantizes a collected world coordinate to the exact 3-decimal
// precision the data-route attribute serializes (%.3f): a strconv round-trip,
// so the value is bit-identical to what the legacy regex path parses back out
// of the SVG. This is what lets the parity tests assert that the in-memory
// evaluator reproduces the historical scores field-for-field.
func QuantRoute(v float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 3, 64), 64)
	return f
}
