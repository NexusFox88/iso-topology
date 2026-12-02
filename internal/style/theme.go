package style

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// ResolveStyle applies the canonical four-layer merge for a node:
//
//	theme.Style            (document-wide defaults)
//	theme.Shapes[shape]    (per-shape-type defaults — optional)
//	theme.Presets[preset]  (named design-system preset — optional, v2.5)
//	nodeStyle              (per-node overrides — optional)
//
// Kept as the role-less form for API compatibility; parts with a semantic
// role resolve through ResolveStyleWithRole.
func ResolveStyle(theme *model.Theme, shape, preset string, nodeStyle *model.Style) *model.Style {
	return ResolveStyleWithRole(theme, shape, "", preset, nodeStyle)
}

// ResolveStyleWithRole is ResolveStyle plus the semantic-role layer:
//
//	theme.Style → theme.Shapes[shape] → theme.Roles[role] → theme.Presets[preset] → nodeStyle
//
// The role sits below preset/style so `role:` supplies the theme's design-
// system look while an explicit `preset:` or `style:` still wins per part.
func ResolveStyleWithRole(theme *model.Theme, shape, role, preset string, nodeStyle *model.Style) *model.Style {
	var base *model.Style
	var perShape *model.Style
	var fromRole *model.Style
	var fromPreset *model.Style
	if theme != nil {
		base = &theme.Style
		if theme.Shapes != nil {
			perShape = theme.Shapes[shape]
		}
		if role != "" && theme.Roles != nil {
			fromRole = theme.Roles[role]
		}
		if preset != "" && theme.Presets != nil {
			fromPreset = theme.Presets[preset]
		}
	}
	merged := MergeStyle(base, perShape)
	merged = MergeStyle(merged, fromRole)
	merged = MergeStyle(merged, fromPreset)
	merged = MergeStyle(merged, nodeStyle)
	return merged
}

// ResolvePartStyle returns the fully-resolved style (theme → shape default →
// preset → node overrides) for the part with the given id — i.e. exactly what
// the renderer paints — or nil if no such part exists. Studio uses it to show
// the EFFECTIVE colour of a face whose colour is inherited from a preset/theme
// or expressed as a gradient, where the raw node YAML carries nothing.
func ResolvePartStyle(doc *model.Document, id string) *model.Style {
	if doc == nil {
		return nil
	}
	var found *model.CompositePart
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found != nil {
				continue
			}
			if p.ID == id {
				found = p
				return
			}
			walk(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n == nil {
			continue
		}
		walk(n.Parts)
		if found != nil {
			break
		}
	}
	if found != nil {
		return ResolveStyleWithRole(doc.Theme, found.Shape, found.Role, found.Preset, found.Style)
	}
	// id may name a top-level (non-composite) node, keyed in the map.
	if n, ok := doc.Nodes[id]; ok && n != nil {
		return ResolveStyleWithRole(doc.Theme, n.Shape, n.Role, n.Preset, n.Style)
	}
	return nil
}

// MergeStyle returns a new Style whose fields come from `over` when present,
// otherwise from `base`.
func MergeStyle(base, over *model.Style) *model.Style {
	if base == nil && over == nil {
		return nil
	}
	if base == nil {
		base = &model.Style{}
	}
	if over == nil {
		over = &model.Style{}
	}
	return &model.Style{
		Palette: mergePalette(base.Palette, over.Palette),
		Faces:   mergeFaces(base.Faces, over.Faces),
		Stroke:  mergeStroke(base.Stroke, over.Stroke),
		Text:    mergeText(base.Text, over.Text),
		Effects: mergeEffects(base.Effects, over.Effects),
	}
}

func mergePalette(b, o *model.Palette) *model.Palette {
	if b == nil && o == nil {
		return nil
	}
	if b == nil {
		b = &model.Palette{}
	}
	if o == nil {
		o = &model.Palette{}
	}
	return &model.Palette{
		Top:   FirstNonEmpty(o.Top, b.Top),
		Left:  FirstNonEmpty(o.Left, b.Left),
		Right: FirstNonEmpty(o.Right, b.Right),
		// v2.1 — per-face gradients flow through the same precedence as
		// solid fills: the more-specific layer wins as a whole struct.
		TopGradient:   firstNonNilGradient(o.TopGradient, b.TopGradient),
		LeftGradient:  firstNonNilGradient(o.LeftGradient, b.LeftGradient),
		RightGradient: firstNonNilGradient(o.RightGradient, b.RightGradient),
	}
}

func firstNonNilGradient(a, b *model.FaceGradient) *model.FaceGradient {
	if a != nil {
		return a
	}
	return b
}

func mergeStroke(b, o *model.Stroke) *model.Stroke {
	if b == nil && o == nil {
		return nil
	}
	if b == nil {
		b = &model.Stroke{}
	}
	if o == nil {
		o = &model.Stroke{}
	}
	return &model.Stroke{
		Color: FirstNonEmpty(o.Color, b.Color),
		Width: firstNonNilFloat(o.Width, b.Width),
		Dash:  FirstNonEmpty(o.Dash, b.Dash),
	}
}

func mergeText(b, o *model.Text) *model.Text {
	if b == nil && o == nil {
		return nil
	}
	if b == nil {
		b = &model.Text{}
	}
	if o == nil {
		o = &model.Text{}
	}
	return &model.Text{
		Family:    FirstNonEmpty(o.Family, b.Family),
		Size:      firstNonNilFloat(o.Size, b.Size),
		Weight:    FirstNonEmpty(o.Weight, b.Weight),
		Color:     FirstNonEmpty(o.Color, b.Color),
		Orient:    FirstNonEmpty(o.Orient, b.Orient),
		BoxBg:     FirstNonEmpty(o.BoxBg, b.BoxBg),
		BoxBorder: FirstNonEmpty(o.BoxBorder, b.BoxBorder),
	}
}

func mergeEffects(b, o *model.Effects) *model.Effects {
	if b == nil && o == nil {
		return nil
	}
	if b == nil {
		b = &model.Effects{}
	}
	if o == nil {
		o = &model.Effects{}
	}
	out := &model.Effects{
		Opacity:      firstNonNilFloat(o.Opacity, b.Opacity),
		Margin:       firstNonNilFloat(o.Margin, b.Margin),
		CornerRadius: firstNonNilFloat(o.CornerRadius, b.CornerRadius),
		Blur:         firstNonNilFloat(o.Blur, b.Blur),
	}
	// v2.1 — DropShadow / Backglow / Pattern follow the same all-or-nothing
	// override semantics as the rest of Style: a non-nil override wins
	// the whole struct.
	if o.DropShadow != nil {
		out.DropShadow = o.DropShadow
	} else {
		out.DropShadow = b.DropShadow
	}
	if o.Backglow != nil {
		out.Backglow = o.Backglow
	} else {
		out.Backglow = b.Backglow
	}
	if o.Pattern != nil {
		out.Pattern = o.Pattern
	} else {
		out.Pattern = b.Pattern
	}
	if o.Wireframe != nil {
		out.Wireframe = o.Wireframe
	} else {
		out.Wireframe = b.Wireframe
	}
	if o.FaceSplit != nil {
		out.FaceSplit = o.FaceSplit
	} else {
		out.FaceSplit = b.FaceSplit
	}
	if o.Grain != nil {
		out.Grain = o.Grain
	} else {
		out.Grain = b.Grain
	}
	if o.Outline != nil {
		out.Outline = o.Outline
	} else {
		out.Outline = b.Outline
	}
	return out
}

func FirstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func firstNonNilFloat(a, b *float64) *float64 {
	if a != nil {
		return a
	}
	return b
}

// mergeFaces — per-key override: a part's face entry wins wholesale
// over the preset's entry for the same face name.
func mergeFaces(b, o map[string]*model.FaceStyle) map[string]*model.FaceStyle {
	if b == nil && o == nil {
		return nil
	}
	out := map[string]*model.FaceStyle{}
	for k, v := range b {
		out[k] = v
	}
	for k, v := range o {
		out[k] = v
	}
	return out
}
