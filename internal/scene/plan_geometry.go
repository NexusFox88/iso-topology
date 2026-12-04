package scene

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// PlanFootprints observes an already resolved scene without changing authored data.
func PlanFootprints(n *model.Node, theme *model.Theme) []geometry.PlanRect {
	var rects []geometry.PlanRect
	if n.Shape == "composite" {
		collectPlanRects(n.Parts, 0, 0, 0, theme, &rects, n.GridStep)
	} else {
		st := style.ResolveStyleWithRole(theme, n.Shape, n.Role, n.Preset, n.Style)
		w, d, h := PartDimensions(&model.CompositePart{Shape: n.Shape, Geom: n.Geom, Appearance: n.Appearance})
		rects = append(rects, PlanRectFor(n.Label, n.Label, 0, 0, 0, w, d, h, n.Shape, st, false))
	}
	return rects
}

// collectPlanRects walks the part tree, accumulating each part's ABSOLUTE world
// corner (parent corner + own resolved offset). applyLayout has already filled
// in computed footprints (auto-sized containers included) and parent-relative
// offsets, so a plain accumulation is exact.
func collectPlanRects(parts []*model.CompositePart, ox, oy, oz float64, theme *model.Theme, out *[]geometry.PlanRect, grid ...float64) {
	gridStep := 0.0
	if len(grid) > 0 {
		gridStep = grid[0]
	}
	planCollectAt(parts, ox, oy, oz, theme, out, gridStep, -1)
}

func planCollectAt(parts []*model.CompositePart, ox, oy, oz float64, theme *model.Theme, out *[]geometry.PlanRect, gridStep float64, parent int) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		x, y, z := PartLocalOffset(p, gridStep)
		x, y, z = x+ox, y+oy, z+oz
		w, d, h := PlanDims(p.Shape, p.Geom)
		if p.Appearance != nil {
			w, d, h = PartDimensions(p)
		}
		container := model.IsContainerShape(p.Shape) || len(p.Parts) > 0
		st := style.ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
		i := len(*out)
		r := PlanRectFor(p.ID, p.Label, x, y, z, w, d, h, p.Shape, st, container)
		r.Parent = parent
		*out = append(*out, r)
		if len(p.Parts) > 0 {
			childZ := z
			if model.IsContainerShape(p.Shape) {
				childZ += GroupSubstrateHeight(p)
			}
			planCollectAt(p.Parts, x, y, childZ, theme, out, gridStep, i)
		}
	}
}

func PlanDims(shape string, g *model.Geom) (w, d, h float64) {
	return PartDimensions(&model.CompositePart{Shape: shape, Geom: g})
}

func PlanRectFor(id, label string, x, y, z, w, d, h float64, shape string, st *model.Style, container bool) geometry.PlanRect {
	r := geometry.PlanRect{Id: id, Label: label, X: x, Y: y, Z: z, W: w, D: d, H: h, Container: container, Parent: -1}
	r.FontSize, r.Weight = style.PlanFontLabel, "400"
	if container {
		r.FontSize, r.Weight = style.PlanFontTitle, "600"
	}
	if st != nil && st.Text != nil {
		r.Family = st.Text.Family
		if st.Text.Weight != "" {
			r.Weight = st.Text.Weight
		}
		if st.Text.Size != nil {
			r.FontSize = *st.Text.Size
		}
	}
	r.Boundary = shape == "boundary"
	// Fill from the resolved top face (gradient → its start colour).
	fill := "#cfd8e3"
	if st != nil && st.Palette != nil {
		if st.Palette.Top != "" {
			fill = st.Palette.Top
		} else if st.Palette.TopGradient != nil && st.Palette.TopGradient.From != "" {
			fill = st.Palette.TopGradient.From
		}
	}
	r.Fill = fill
	r.Stroke = "#334155"
	if st != nil && st.Stroke != nil && st.Stroke.Color != "" {
		r.Stroke = st.Stroke.Color
	}
	if container && !r.Boundary {
		// translucent substrate so children read on top; lane label stays dark.
		r.Fill = planTint(fill)
		r.TextColor = "#475569"
	} else {
		// Leaf label: pick black/white by the footprint's luminance. The
		// theme's own text colour is tuned for the iso TOP face (often a dark
		// slab), so honouring it here would print invisible light-on-light.
		if style.PlanIsDark(r.Fill) {
			r.TextColor = "#f1f5f9"
		} else {
			r.TextColor = "#0f172a"
		}
	}
	return r
}

// planTint lightens a hex colour toward white for substrate fills; non-hex
// inputs pass through (the renderer falls back to the raw value).
func planTint(hex string) string {
	r, g, b, ok := style.ParseHex6(hex)
	if !ok {
		return hex
	}
	mix := func(c int) int { return c + (255-c)*72/100 } // 72% toward white
	return fmt.Sprintf("#%02X%02X%02X", mix(r), mix(g), mix(b))
}
