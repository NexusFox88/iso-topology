package scene

import (
	"github.com/NexusFox88/iso-topology/meshasset"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// PartLocalOffset combines the two authored coordinate systems exactly once.
// Lowered parts have Position cleared and carry only an absolute Offset.
func PartLocalOffset(p *model.CompositePart, gridStep float64) (x, y, z float64) {
	x, y = PartGridOffset(p, gridStep)
	if p.Offset != nil {
		x, y, z = x+p.Offset.WX, y+p.Offset.WY, p.Offset.WZ
	}
	return
}

func PartGridOffset(p *model.CompositePart, gridStep float64) (x, y float64) {
	if p != nil && p.Position != nil && gridStep > 0 {
		return float64(p.Position.I) * gridStep, float64(p.Position.J) * gridStep
	}
	return 0, 0
}

func IncludeGridOffsets(parts []*model.CompositePart, gridStep float64) func() {
	if gridStep <= 0 {
		return func() {}
	}
	type shifted struct {
		p         *model.CompositePart
		x, y      float64
		hadOffset bool
	}
	var changes []shifted
	var walk func([]*model.CompositePart)
	walk = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if p.Position != nil && gridStep > 0 {
				x, y := PartGridOffset(p, gridStep)
				changes = append(changes, shifted{p, x, y, p.Offset != nil})
				if p.Offset == nil {
					p.Offset = &model.WorldPoint{}
				}
				p.Offset.WX += x
				p.Offset.WY += y
			}
			walk(p.Parts)
		}
	}
	walk(parts)
	return func() {
		for _, c := range changes {
			c.p.Offset.WX -= c.x
			c.p.Offset.WY -= c.y
			if !c.hadOffset && *c.p.Offset == (model.WorldPoint{}) {
				c.p.Offset = nil
			}
		}
	}
}

// PartDimensions follows the renderer's actual shape dispatch and defaults.
// Original options remain untouched: supplying a previously omitted dimension
// can affect other defaults (notably a person's head proportions).
func PartDimensions(p *model.CompositePart) (w, d, h float64) {
	if model.IsContainerShape(p.Shape) {
		p = groupSubstrate(p)
	}
	o := iso25d.ConvertOpts{}
	if p.Geom != nil {
		o.Width, o.Depth, o.Height = p.Geom.W, p.Geom.D, p.Geom.H
		o.Sides, o.TopScale, o.Params = p.Geom.Sides, p.Geom.TopScale, p.Geom.Params
	}
	if p.Appearance != nil {
		if p.Appearance.Assembly != nil {
			dims := meshasset.AssemblyDimensions(o.Width, o.Depth, o.Height)
			o.Width, o.Depth, o.Height = dims[0], dims[1], dims[2]
		}
		o.Model = model.AppearanceMeshAt(p.Appearance, o.Width, o.Depth, o.Height)
		return iso25d.ShapeDimensions("model", o)
	}
	return iso25d.ShapeDimensions(p.Shape, o)
}

func StackBase(id string) string {
	if i := strings.Index(id, "~"); i >= 0 {
		return id[:i]
	}
	return id
}
