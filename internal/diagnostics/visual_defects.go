package diagnostics

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

// SceneVisualDefects observes the current evaluator's supported geometry. It
// is a conservative candidate gate, not a proof of arbitrary 3-D visibility.
// Keep defect identity and severity so fixing one pair cannot buy a new pair.
func SceneVisualDefects(n *model.Node, theme *model.Theme, canvas *model.Canvas) quality.VisualDefects {
	if canvas != nil && canvas.Projection == "top" {
		// The top projection uses its own router. Testing its moves against
		// iso routes could accept a crossing the user actually sees in plan.
		p := render.ResolvePlanScene(n, theme, canvas, true, true)
		d, _ := routing.PlanRouteContentDefects(*p.LayoutContent())
		p.Evaluate(d)
		routing.AddPlanLabelFitDefects(d, p.Rects)
		for _, issue := range planFootprintComposite(n, canvas, "scene") {
			d.Add(quality.VisualDefect{Kind: "plan", A: issue.Path, B: issue.Message})
		}
		return d
	}
	var observed *render.SceneResult
	if n != nil && len(n.Connectors) >= 2 {
		s := render.RenderSceneObserved(&model.Document{Nodes: map[string]*model.Node{"scene": n}, Theme: theme, Canvas: canvas}, true)
		observed = &s
	}
	d := connectorLabelDefectsObserved(n, theme, canvas, observed)
	if observed != nil && observed.IsoRouteCrowding != nil {
		for k, v := range routing.IsoCrowdingDefects(observed.IsoRouteCrowding) {
			d[k] = v
		}
	}
	evaluateIsoWithDefects(n, theme, canvas, RouteSourceCollector, d)
	AddContentFitDefects(d, contentFitsInNode(n, theme, canvas, "scene"))
	for _, issue := range labelOcclusionComposite(n, theme, canvas, "scene") {
		d.Add(quality.VisualDefect{Kind: "label", A: issue.Path, B: issue.Message})
	}
	for _, oc := range BodyOcclusionsInNode(n, theme, canvas, BodyOcclusionThreshold) {
		d[quality.VisualDefect{Kind: "body", A: oc.Hidden, B: oc.Occluder}] = oc.Frac
	}
	for _, issue := range lintComposite(n, theme, canvas, "scene") {
		d.Add(quality.VisualDefect{Kind: "solid", A: issue.Path, B: issue.Message})
	}
	return d
}
