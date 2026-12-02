package scene

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
	"github.com/MarkovWangRR/iso-topology/textmetrics"
)

// captionLiftFallback preserves the pre-region lift protection only when a
// later body's filled coverage is unresolved. This legacy box heuristic must
// not feed measured occlusion, scores or repair acceptance. Empty known fills
// never enter it. Remove it as the remaining shapes/materials gain coverage.
func captionLiftFallback(label, body *model.CompositePart) bool {
	if body.Offset == nil {
		return false
	}
	size := 11.0
	if label.Style != nil && label.Style.Text != nil && label.Style.Text.Size != nil && *label.Style.Text.Size > 0 {
		size = *label.Style.Text.Size
	}
	tw := typography.TextWidthPx(label.Label, size, textmetrics.NarrowPartLabel)
	var ox, oy, oz float64
	if label.Offset != nil {
		ox, oy, oz = label.Offset.WX, label.Offset.WY, label.Offset.WZ
	}
	if geometry.OccOverlap(geometry.OccRect{X0: ox, Y0: oy, X1: ox + tw, Y1: oy + size}, OccTopBox(body)) {
		return true
	}
	labelBox := geometry.OccRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
	for _, c := range [4][3]float64{{ox, oy, oz}, {ox + tw, oy, oz}, {ox, oy, oz + size}, {ox + tw, oy, oz + size}} {
		x, y := geometry.ProjectIso(c[0], c[1], c[2])
		labelBox.X0, labelBox.X1 = math.Min(labelBox.X0, x), math.Max(labelBox.X1, x)
		labelBox.Y0, labelBox.Y1 = math.Min(labelBox.Y0, y), math.Max(labelBox.Y1, y)
	}
	w, d, h := occDims(body)
	ox, oy, oz = body.Offset.WX, body.Offset.WY, body.Offset.WZ
	x0, _ := geometry.ProjectIso(ox, oy+d, oz)
	x1, _ := geometry.ProjectIso(ox+w, oy, oz)
	_, y0 := geometry.ProjectIso(ox, oy, oz+h)
	_, y1 := geometry.ProjectIso(ox+w, oy+d, oz)
	return geometry.OccOverlap(labelBox, geometry.OccRect{X0: x0, Y0: y0, X1: x1, Y1: y1})
}
