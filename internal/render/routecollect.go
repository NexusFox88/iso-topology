package render

import (
	"fmt"
	"strconv"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	routingpkg "github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// RouteCollector accumulates ConnectorRoutes while InjectCompositeConnectors
// runs. A nil collector disables collection entirely (the default render
// path); a non-nil one only observes — it must never influence the SVG.
type RouteCollector struct {
	labelOwners    *[]geometry.ScreenRect
	Negotiation    *routingpkg.RoutingReport
	Errors         []model.Issue // fatal body errors; no partial drawing is published
	LabelConflicts bool          // detailed diagnostics requested by report/candidate gate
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

// QuantRoute quantizes a collected world coordinate to the exact 3-decimal
// precision the data-route attribute serializes (%.3f): a strconv round-trip,
// so the value is bit-identical to what the legacy regex path parses back out
// of the SVG. This is what lets the parity tests assert that the in-memory
// evaluator reproduces the historical scores field-for-field.
func QuantRoute(v float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 3, 64), 64)
	return f
}

func (rc *RouteCollector) AddPaint(id, shape string, opts iso25d.ConvertOpts, wx, wy, wz float64) {
	if rc == nil || rc.PreClipOnly {
		return
	}
	p := iso25d.ShapePaint(shape, opts, 1) // only complete opacity proves coverage
	if id == "" {
		id = fmt.Sprintf("#part:%d", len(rc.Paint))
	}
	sx, sy := geometry.ProjectIso(wx, wy, wz)
	region := geometry.ScreenRegion(p.Polygons)
	for _, poly := range region {
		for i := range poly {
			poly[i][0] += sx
			poly[i][1] += sy
		}
	}
	rc.Paint = append(rc.Paint, routingpkg.ConnectorPaintPart{Id: id, Region: region, Uncertain: p.Uncertain, Error: p.MaxError})
}
