package diagnostics

import (
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

// SceneVisualDefects observes the current evaluator's supported geometry. It
// is a conservative candidate gate, not a proof of arbitrary 3-D visibility.
// Keep defect identity and severity so fixing one pair cannot buy a new pair.
func SceneVisualDefects(n *model.Node, theme *model.Theme, canvas *model.Canvas) quality.VisualDefects {
	return SceneVisualDefectsObserved(n, theme, canvas, nil)
}

// SceneVisualDefectsObserved reuses a detailed render of exactly this scene.
// It never changes routes or omits checks; callers own the observation.
func SceneVisualDefectsObserved(n *model.Node, theme *model.Theme, canvas *model.Canvas, observed *render.SceneResult) quality.VisualDefects {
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
	if observed == nil && n != nil && len(n.Connectors) >= 1 {
		s := render.RenderSceneObserved(&model.Document{Nodes: map[string]*model.Node{"scene": n}, Theme: theme, Canvas: canvas}, true)
		observed = &s
	}
	d := connectorLabelDefectsObserved(n, theme, canvas, observed)
	for k, v := range SubmittedRouteCoverage(observed) {
		d[k] = v
	}
	if observed != nil && observed.IsoRouteCrowding != nil {
		for k, v := range routing.IsoCrowdingDefects(observed.IsoRouteCrowding) {
			d[k] = v
		}
	}
	for k, v := range GroupRouteDefects(n, theme, canvas, observed) {
		d[k] = v
	}
	evaluateIsoObserved(n, theme, canvas, RouteSourceCollector, d, observed)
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

// These keys preserve connector identity, including parallel semantic edges.
// Besides presence/state, preserve the counterparts and measured clearance
// shortfall of already-blocked labels. Aggregate improvement cannot pay for a
// newly obstructed object or a deeper existing obstruction.
func ConnectorLabelPlacementDefects(n *model.Node, theme *model.Theme, canvas *model.Canvas) quality.VisualDefects {
	return connectorLabelDefectsObserved(n, theme, canvas, nil)
}

func connectorLabelDefectsObserved(n *model.Node, theme *model.Theme, canvas *model.Canvas, observed *render.SceneResult) quality.VisualDefects {
	out := quality.VisualDefects{}
	if n == nil {
		return out
	}
	size := 13.0
	if canvas != nil && canvas.Projection == "top" {
		size = 10
	}
	measured := map[int]bool{}
	for i, c := range scenepkg.ModelConnectors(n) {
		if c != nil && c.LabelFontFamily != "" && strings.TrimSpace(c.Label) != "" && routing.LayoutConnectorText(c, size).Font != nil {
			measured[i] = true
		}
	}
	if len(measured) == 0 {
		return out
	}
	if observed == nil {
		s := render.RenderSceneObserved(&model.Document{Nodes: map[string]*model.Node{"scene": n}, Theme: theme, Canvas: canvas}, true)
		observed = &s
	}
	scene := observed
	for _, record := range scene.ConnectorLabels {
		delete(measured, record.ConnectorIndex)
		if record.Label.Typography.Placement == "blocked" {
			out[quality.VisualDefect{Kind: "connector-label-blocked", Edge: record.ConnectorIndex}] = 1
		}
	}
	for i := range measured {
		out[quality.VisualDefect{Kind: "connector-label-missing", Edge: i}] = 1
	}
	routing.AddConnectorTextConflictDefects(out, scene.ConnectorLabels)
	return out
}
