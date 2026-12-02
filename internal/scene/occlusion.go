package scene

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

func occDims(p *model.CompositePart) (w, d, h float64) {
	return PartDimensions(p)
}

// OccTopBox is the part's top-down (x,y) footprint.
func OccTopBox(p *model.CompositePart) geometry.OccRect {
	w, d, _ := occDims(p)
	var ox, oy float64
	if p.Offset != nil {
		ox, oy = p.Offset.WX, p.Offset.WY
	}
	return geometry.OccRect{X0: ox, Y0: oy, X1: ox + w, Y1: oy + d}
}

// ResolveGroupLabelOcclusion uses later filled faces and resolved text regions;
// Unresolved coverage retains the legacy protective fallback. Call after painter-order resolution so
// depth sorting cannot undo the decision. A small overlap warrants protecting
// text even when it is below the stronger cramped-layout warning threshold.
func ResolveGroupLabelOcclusion(flat []*model.CompositePart, themes ...*model.Theme) []*model.CompositePart {
	var theme *model.Theme
	if len(themes) > 0 {
		theme = themes[0]
	}
	hasLabel := false
	for _, p := range flat {
		if p != nil && (*model.CompositePartGroupLabel(p)) {
			hasLabel = true
			break
		}
	}
	if !hasLabel {
		return flat
	}

	paint := OccPaintRegions(flat, theme)
	occluded := make([]bool, len(flat))
	for i, lb := range flat {
		if lb == nil || !(*model.CompositePartGroupLabel(lb)) {
			continue
		}
		text := PartContentRegions(lb, theme, "text")
		// Only LATER-painted parts can cover the label; substrates/slabs sit
		// below it and other labels never occlude.
		for j := i + 1; j < len(flat); j++ {
			q := flat[j]
			if q == nil || (*model.CompositePartGroupLabel(q)) || (*model.CompositePartIsSubstrate(q)) || q.Shape == "iso_text" || model.IsContainerShape(q.Shape) {
				continue
			}
			if geometry.ContentCovered(text, paint.Regions[q], 1e-6) || (paint.Unresolved[q] && len(text) > 0 && captionLiftFallback(lb, q)) {
				occluded[i] = true
				break
			}
		}
	}

	out := make([]*model.CompositePart, 0, len(flat))
	var lifted []*model.CompositePart
	for i, p := range flat {
		if occluded[i] {
			lifted = append(lifted, p)
		} else {
			out = append(out, p)
		}
	}
	return append(out, lifted...)
}
