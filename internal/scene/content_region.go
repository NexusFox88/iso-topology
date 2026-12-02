package scene

import (
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

// PartContentRegions observes each rendered text line or image viewport after
// wrapping/font fitting. Bound fonts use shaped ink boxes; other text uses
// estimates. Placement and projection come from the shared renderer layout.
func PartContentRegions(p *model.CompositePart, theme *model.Theme, kind string) geometry.ScreenRegion {
	if p == nil {
		return nil
	}
	merged := style.ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
	if merged != nil && merged.Text != nil && merged.Text.Orient == "screen" && kind == "text" {
		return nil
	}
	shape, o := style.FlattenCompositeContent(p, theme)
	if kind == "text" && (strings.EqualFold(o.FontColor, "none") || strings.EqualFold(o.FontColor, "transparent")) {
		return nil
	}
	content := iso25d.ShapeContent(shape, o)
	var dx, dy float64
	if p.Offset != nil {
		dx, dy = geometry.ProjectIso(p.Offset.WX, p.Offset.WY, p.Offset.WZ)
	}
	var out geometry.ScreenRegion
	for _, e := range content.Elements {
		if e.Kind != kind || (kind == "text" && strings.TrimSpace(e.Text) == "") {
			continue
		}
		poly := make([][2]float64, 4)
		for i, v := range e.Quad {
			poly[i] = [2]float64{v[0] + dx, v[1] + dy}
		}
		out = append(out, poly)
	}
	return out
}
