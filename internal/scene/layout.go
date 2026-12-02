package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

func PartFootprint(p *model.CompositePart) (w, d float64) {
	w, d, _ = PartDimensions(p)
	return
}

func PartHeight(p *model.CompositePart) float64 {
	_, _, h := PartDimensions(p)
	return h
}

// IsGhostPart reports whether a part is pure decoration that other
// parts may legitimately overlap: every face fill is "none" (dashed
// inset frames, ghost volumes) or it renders as a wireframe.
func IsGhostPart(p *model.CompositePart) bool {
	if p.Style == nil {
		return false
	}
	if e := p.Style.Effects; e != nil && e.Wireframe != nil && *e.Wireframe {
		return true
	}
	if pal := p.Style.Palette; pal != nil &&
		pal.Top == "none" && pal.Left == "none" && pal.Right == "none" {
		return true
	}
	return false
}

func CloneParts(parts []*model.CompositePart) []*model.CompositePart {
	if parts == nil {
		return nil
	}
	out := make([]*model.CompositePart, len(parts))
	for i, p := range parts {
		if p == nil {
			continue
		}
		cp := *p
		if p.Offset != nil {
			o := *p.Offset
			cp.Offset = &o
		}
		if p.Geom != nil {
			g := *p.Geom
			cp.Geom = &g
		}
		if p.Place != nil {
			pl := *p.Place
			cp.Place = &pl
		}
		if p.Layout != nil {
			l := *p.Layout
			cp.Layout = &l
		}
		cp.Parts = CloneParts(p.Parts)
		out[i] = &cp
	}
	return out
}
