package render

import (
	"fmt"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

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
	rc.Paint = append(rc.Paint, routing.ConnectorPaintPart{Id: id, Region: region, Uncertain: p.Uncertain, Error: p.MaxError})
}
