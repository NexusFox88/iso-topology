package scene

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

type PartInfo struct {
	Id                  string
	ParentID            string // authored container identity; substrates support child captions
	Shape               string // v1.6.3 — needed by shape-aware anchor refinement
	W, D, H             float64
	OffWX, OffWY, OffWZ float64
	// v1.6 screen-label intent: when set, renderComposite suppresses the
	// part's iso-tilted top-face label and instead splices a horizontal
	// label box under the part's projected bounding box.
	ScreenLabel   string
	LabelBg       string
	LabelBorder   string
	LabelColor    string
	LabelFamily   string
	LabelWeight   string
	LabelFontSize float64
	Sides         int // prism family: geom.sides
	IsSubstrate   bool
	CaptionRegion geometry.ScreenRegion // resolved group caption ink, before viewport translation
	Body          *iso25d.ProjectedBody // resolved from the actual renderer options
}

func LowerCompositeParts(in []*model.CompositePart, offX, offY, offZ float64, grid ...float64) []*model.CompositePart {
	gridStep := 0.0
	if len(grid) > 0 {
		gridStep = grid[0]
	}
	out := make([]*model.CompositePart, 0, len(in))
	for _, p := range in {
		if p == nil {
			continue
		}
		// Clone even at the scene origin: lowering may mark a platform or
		// resolve a caption, neither of which belongs on the author's part.
		cp := *p
		x, y, z := PartLocalOffset(p, gridStep)
		cp.Offset = &model.WorldPoint{WX: x + offX, WY: y + offY, WZ: z + offZ}
		cp.Position = nil
		base := &cp
		if model.IsContainerShape(p.Shape) {
			// Substrate first (z-ordered behind children).
			sub := groupSubstrate(base)
			// v3.0 — a populated group's label used to render at the top-
			// face centre UNDER its children (paint order), so it was
			// invisible in every real scene. Strip it from the slab and
			// emit it as a small iso_text at the slab's front-left corner
			// AFTER the children, so it paints on top and sits in the
			// padding strip the layout solver keeps child-free.
			groupLabel := sub.Label
			if len(p.Parts) > 0 {
				sub.Label = ""
			}
			out = append(out, sub)
			// base.Offset is the group's ABSOLUTE iso position (it already
			// includes offX/Y/Z). Nested children expect their parent's
			// absolute pos as the new origin, so seed the recursion with
			// base.Offset directly — not offX + base.Offset (that would
			// double-count when we recurse beyond one level of nesting).
			childOffX, childOffY := base.Offset.WX, base.Offset.WY
			childOffZ := base.Offset.WZ + GroupSubstrateHeight(base)
			out = append(out, LowerCompositeParts(p.Parts, childOffX, childOffY, childOffZ, gridStep)...)
			if groupLabel != "" && len(p.Parts) > 0 {
				out = append(out, groupLabelPart(sub, groupLabel))
			}
			continue
		}
		if p.Stack != nil && p.Stack.Count > 1 {
			out = append(out, expandStack(base, p.Stack)...)
			continue
		}
		out = append(out, base)
	}
	return out
}

// translatePart returns a shallow clone of p with offX/offY/offZ added
// To its Offset. Used by lowerCompositeParts to propagate parent group
// offsets without mutating the author's input tree.
func translatePart(p *model.CompositePart, offX, offY, offZ float64) *model.CompositePart {
	if offX == 0 && offY == 0 && offZ == 0 {
		return p
	}
	cp := *p
	if cp.Offset == nil {
		cp.Offset = &model.WorldPoint{WX: offX, WY: offY, WZ: offZ}
	} else {
		w := *cp.Offset
		w.WX += offX
		w.WY += offY
		w.WZ += offZ
		cp.Offset = &w
	}
	return &cp
}

// expandStack returns Count copies of p with z-stepped offsets. The
// bottom copy keeps the original id; copies above are suffixed "~k" so
// connectors can address a specific layer ("workers~2.right-mid").
func expandStack(p *model.CompositePart, s *model.Stack) []*model.CompositePart {
	gap := s.Gap
	if gap <= 0 {
		gap = 6
		if p.Geom != nil && p.Geom.H > 0 {
			gap = p.Geom.H + 4
		}
	}
	out := make([]*model.CompositePart, 0, s.Count)
	for k := 0; k < s.Count; k++ {
		cp := *p
		cp.Stack = nil
		if k > 0 {
			cp.ID = fmt.Sprintf("%s~%d", p.ID, k)
		}
		base := model.WorldPoint{}
		if cp.Offset != nil {
			base = *cp.Offset
		}
		base.WZ += float64(k) * gap
		cp.Offset = &base
		out = append(out, &cp)
	}
	return out
}

// groupSubstrate emits the translucent rounded panel that visually
// represents the group container. Its size is the group's own Geom (so
// the author or agent controls dimensions explicitly — much simpler
// for agent generation than auto-bbox math) and its style defaults to
// a low-opacity tinted panel that reads as "inside this region".
func groupSubstrate(p *model.CompositePart) *model.CompositePart {
	boundary := p.Shape == "boundary"
	cp := *p
	// Only mutate owned copies when supplying slab defaults. These pointers
	// otherwise alias both p and the original document's style/geometry.
	if cp.Geom != nil {
		g := *cp.Geom
		cp.Geom = &g
	}
	if cp.Style != nil {
		s := *cp.Style
		cp.Style = &s
		if s.Stroke != nil {
			stroke := *s.Stroke
			s.Stroke = &stroke
		}
		if s.Effects != nil {
			effects := *s.Effects
			s.Effects = &effects
		}
	}
	cp.Shape = "rectangle"
	(*model.CompositePartIsSubstrate(&(cp))) = true
	cp.Parts = nil
	if boundary {
		// v3.5 — outline-only flat region: transparent faces, dashed
		// stroke, near-zero height. The author's style still overrides.
		if cp.Geom == nil {
			cp.Geom = &model.Geom{W: 360, D: 240, H: 2}
		} else if cp.Geom.H == 0 {
			cp.Geom.H = 2
		}
		if cp.Style == nil {
			cp.Style = &model.Style{}
		}
		if cp.Style.Palette == nil {
			cp.Style.Palette = &model.Palette{Top: "none", Left: "none", Right: "none"}
		}
		if cp.Style.Stroke == nil {
			w := 1.3
			cp.Style.Stroke = &model.Stroke{Color: "#7C8DB5", Width: &w, Dash: "6 5"}
		} else if cp.Style.Stroke.Dash == "" {
			cp.Style.Stroke.Dash = "6 5"
		}
		if cp.Style.Effects == nil {
			r := 12.0
			cp.Style.Effects = &model.Effects{CornerRadius: &r}
		}
		return &cp
	}
	if cp.Geom == nil {
		cp.Geom = &model.Geom{W: 360, D: 240, H: GroupSubstrateHeight(p)}
	} else if cp.Geom.H == 0 {
		cp.Geom.H = GroupSubstrateHeight(p)
	}
	if cp.Style == nil {
		cp.Style = &model.Style{}
	}
	// v3.1 — a preset on the group must win: the fallback palette/stroke
	// below used to land in part.Style, which OUTRANKS the preset in the
	// style cascade and silently clobbered it. A semantic role is the same
	// class: theme.roles styles the slab, so injecting defaults here would
	// shadow the theme (the tray sides rendered default grey under a dark
	// theme — caught by the theme×density verification matrix).
	if cp.Preset != "" || cp.Role != "" {
		return &cp
	}
	if cp.Style.Palette == nil {
		cp.Style.Palette = &model.Palette{Top: "#EEF1F8", Left: "#C9D1E5", Right: "#D9DFF0"}
	}
	if cp.Style.Stroke == nil {
		w := 1.0
		cp.Style.Stroke = &model.Stroke{Color: "#7C8DB5", Width: &w}
	}
	if cp.Style.Effects == nil {
		r := DefaultGroupCornerRadius
		cp.Style.Effects = &model.Effects{CornerRadius: &r}
	} else if cp.Style.Effects.CornerRadius == nil {
		r := DefaultGroupCornerRadius
		cp.Style.Effects.CornerRadius = &r
	}
	return &cp
}

// DefaultGroupCornerRadius is the rounding a preset-less group/boundary gets, so
// its substrate renders as a soft slab. The validator reads it to know a group
// will render via the rounded path (which collapses left/right into one side
// band) even when the author set no cornerRadius.
const DefaultGroupCornerRadius = 14.0

// DefaultGroupSubstrateH is the slab thickness a group gets when geom.h is
// unset (an outline-only boundary uses 2). Children sit ON the slab, so partHeight,
// the substrate lowering here, and the reparent base-z math (editops) all read
// this same value — keep them in lockstep.
const DefaultGroupSubstrateH = 40.0

func GroupSubstrateHeight(p *model.CompositePart) float64 {
	if p != nil && p.Geom != nil && p.Geom.H > 0 {
		return p.Geom.H
	}
	if p != nil && p.Shape == "boundary" {
		return 2
	}
	return DefaultGroupSubstrateH
}

func WalkAtomicParts(parts []*model.CompositePart, fn func(*model.CompositePart)) {
	for _, p := range parts {
		if p == nil || p.ID == "" {
			if p != nil && model.IsContainerShape(p.Shape) {
				WalkAtomicParts(p.Parts, fn)
			}
			continue
		}
		if model.IsContainerShape(p.Shape) {
			WalkAtomicParts(p.Parts, fn)
			continue
		}
		fn(p)
	}
}

// groupLabelPart builds the front-edge iso_text replacement for a
// populated group's label. Color follows the slab's stroke so the
// caption reads as part of the substrate's design system.
func groupLabelPart(sub *model.CompositePart, label string) *model.CompositePart {
	w, d := 360.0, 240.0
	if sub.Geom != nil {
		if sub.Geom.W > 0 {
			w = sub.Geom.W
		}
		if sub.Geom.D > 0 {
			d = sub.Geom.D
		}
	}
	_ = w
	color := "#7C8DB5"
	if sub.Style != nil && sub.Style.Stroke != nil && sub.Style.Stroke.Color != "" {
		color = sub.Style.Stroke.Color
	}
	if sub.Style != nil && sub.Style.Text != nil && sub.Style.Text.Color != "" {
		color = sub.Style.Text.Color
	}
	text := GroupCaptionText(sub)
	text.Color = color
	block := textmetrics.LayoutFreeText(label, text.Family, text.Weight, *text.Size)
	off := &model.WorldPoint{WX: 14 - block.MinX, WY: d - 14 - block.MaxY, WZ: GroupSubstrateHeight(sub)}
	if sub.Offset != nil {
		off.WX += sub.Offset.WX
		off.WY += sub.Offset.WY
		off.WZ += sub.Offset.WZ
	}
	return model.WithCompositePartState(&model.CompositePart{
		Shape: "iso_text",

		Label:  label,
		Offset: off,
		Style: &model.Style{
			Text: text,
		},
	}, true, false, false, sub.ID)
}

// GroupCaptionText is the single caption style contract used by layout and
// lowering. Materialized theme fields are retained; explicit source wins.
func GroupCaptionText(p *model.CompositePart) *model.Text {
	size := 13.0
	text := &model.Text{Size: &size}
	if p != nil && p.Style != nil && p.Style.Text != nil {
		*text = *p.Style.Text
		if text.Size == nil || *text.Size <= 0 {
			text.Size = &size
		}
	}
	return text
}
