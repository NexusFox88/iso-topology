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
	return n, scene.PlanFootprints(n, theme)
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
