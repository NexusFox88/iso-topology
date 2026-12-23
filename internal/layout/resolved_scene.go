package layout

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

// ResolvedLayout owns every field the layout solver writes. Rendering and
// observation must not consume the author's Layout/Place declarations or bake
// solved coordinates into the input document.
func ResolvedLayout(n *model.Node, canvas *model.Canvas) *model.Node {
	n = scene.CloneSceneForEval(n)
	ApplyLayout(n, canvas)
	return n
}

// ResolvedModelGraph produces an opt-in composition candidate. It must be
// evaluated against the normal resolved drawing before adoption: graph-aware
// grouping and tighter slabs can improve one route while obstructing another.
// It deliberately does not replace the renderer's default layout behavior.
func ResolvedModelGraph(n *model.Node, canvas *model.Canvas) *model.Node {
	n = scene.CloneSceneForEval(n)
	applyLayout(n, canvas, scene.HasModelAppearance(n))
	return n
}

// ResolvedPlanGeometry solves positions on a clone and collects plan footprints.
func ResolvedPlanGeometry(n *model.Node, theme *model.Theme, canvas *model.Canvas) (*model.Node, []geometry.PlanRect) {
	n = ResolvedLayout(n, canvas)
	rects := scene.PlanFootprints(n, theme)
	if canvas != nil && canvas.IconMode != "" {
		icons := map[string]string{n.Label: n.Icon}
		scene.WalkAtomicParts(n.Parts, func(p *model.CompositePart) {
			if p.Appearance == nil {
				icons[p.ID] = p.Icon
			}
		})
		for i, r := range rects {
			if !r.Container {
				rects[i].ServiceIcon = icons[r.Id]
			}
		}
	}
	return n, rects
}

// ResolveLowered runs the renderer's own lowering pass and returns a map from
// part id to its lowered form — whose Offset is the part's absolute WORLD
// position and whose Geom carries the resolved (slab) height. Because this is
// the SAME function the renderer uses (lowerCompositeParts), any coordinate it
// reports is exactly what gets drawn — there is no second, divergent position
// model. (applyLayout first solves place/layout into concrete offsets.)
func ResolveLowered(doc *model.Document) map[string]*model.CompositePart {
	if doc == nil {
		return nil
	}
	scene := doc.Scene()
	if scene == nil {
		return nil
	}
	scene = ResolvedLayout(scene, doc.Canvas)
	m := map[string]*model.CompositePart{}
	for _, p := range scenepkg.LowerCompositeParts(scene.Parts, 0, 0, 0, scene.GridStep) {
		if p != nil && p.ID != "" {
			if _, exists := m[p.ID]; !exists {
				m[p.ID] = p // first wins: the group substrate, not its label part
			}
		}
	}
	return m
}

// ResolvedGroupOrder evaluates cyclic/reflected sibling orders without
// changing authored order or connector identity. Design ranks the routed output.
func ResolvedGroupOrder(n *model.Node, canvas *model.Canvas, order int) *model.Node {
	source := n.Parts
	n = scene.CloneSceneForEval(n)
	parts := append([]*model.CompositePart(nil), n.Parts...)
	if len(parts) == 0 {
		return n
	}
	for i := range parts {
		j := (i + order) % len(parts)
		if order >= len(parts) {
			j = len(parts) - 1 - j
		}
		n.Parts[i] = parts[j]
	}
	applyLayout(n, canvas, true)
	byID := map[string]*model.CompositePart{}
	for _, p := range n.Parts {
		if p != nil {
			byID[p.ID] = p
		}
	}
	for i, p := range source {
		if p != nil {
			n.Parts[i] = byID[p.ID]
		} else {
			n.Parts[i] = nil
		}
	}
	return n
}

// ResolvedDesignGraph offers graph-aware group layout as a measured candidate.
// Plain render keeps its existing layout; Design compares actual output first.
func ResolvedDesignGraph(n *model.Node, canvas *model.Canvas) *model.Node {
	n = scene.CloneSceneForEval(n)
	applyLayout(n, canvas, true)
	return n
}

// CompactResolvedGraph reduces empty spacing without changing node dimensions,
// content or authored geometry. Callers must compare the fully routed result
// before accepting this Design-only candidate; overlaps are never certified here.
func CompactResolvedGraph(n *model.Node, factor float64) {
	for _, p := range n.Parts {
		if p != nil && p.Offset != nil {
			p.Offset.WX *= factor
			p.Offset.WY *= factor
		}
	}
}

// ResolvedNativeClearance is an explicit candidate that reserves actual caption
// corridors before routing native assemblies. It preserves authored pins and
// does not change ordinary or imported-model default layout behavior.
func ResolvedNativeClearance(n *model.Node, canvas *model.Canvas) *model.Node {
	n = scene.CloneSceneForEval(n)
	applyLayout(n, canvas, true, true)
	return n
}
