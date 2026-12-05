package scene

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// OccPaintRegions caches per-part lowering for one read-only observation. Body
// geometry must not be substituted here: transparent faces do not hide text,
// and semantic envelopes (array/rack) do not prove any filled pixel coverage.
type occPaintObservation struct {
	Regions    map[*model.CompositePart]geometry.ScreenRegion
	Unresolved map[*model.CompositePart]bool
	Uncertain  bool
}

func OccPaintRegions(flat []*model.CompositePart, theme *model.Theme) occPaintObservation {
	uncertain := false
	out := make(map[*model.CompositePart]geometry.ScreenRegion, len(flat))
	unresolved := make(map[*model.CompositePart]bool)
	for _, p := range flat {
		if p == nil || (*model.CompositePartGroupLabel(p)) || (*model.CompositePartIsSubstrate(p)) || model.IsContainerShape(p.Shape) {
			continue
		}
		shape, o := style.Flatten(&model.Node{Shape: p.Shape, Appearance: p.Appearance, Geom: p.Geom, Style: p.Style, Preset: p.Preset, Role: p.Role}, theme)
		coverage := iso25d.ShapePaint(shape, o, .5)
		uncertain = uncertain || coverage.Uncertain
		if coverage.Uncertain {
			unresolved[p] = true
		}
		r := geometry.ScreenRegion(coverage.Polygons)
		var x, y float64
		if p.Offset != nil {
			x, y = geometry.ProjectIso(p.Offset.WX, p.Offset.WY, p.Offset.WZ)
		}
		for _, poly := range r {
			for i := range poly {
				poly[i][0] += x
				poly[i][1] += y
			}
		}
		out[p] = r
	}
	return occPaintObservation{Regions: out, Unresolved: unresolved, Uncertain: uncertain}
}
