package layout

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// ResolvedLayout owns every field the layout solver writes. Rendering and
// observation must not consume the author's Layout/Place declarations or bake
// solved coordinates into the input document.
func ResolvedLayout(n *model.Node, canvas *model.Canvas) *model.Node {
	n = scene.CloneSceneForEval(n)
	ApplyLayout(n, canvas)
	return n
}

// ResolvedPlanGeometry solves positions on a clone and collects plan footprints.
func ResolvedPlanGeometry(n *model.Node, theme *model.Theme, canvas *model.Canvas) (*model.Node, []geometry.PlanRect) {
	n = ResolvedLayout(n, canvas)
	return n, scene.PlanFootprints(n, theme)
}
