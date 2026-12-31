package render

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// A plan scene lives for one request. Its resolved geometry, accepted routes,
// frame and final content are shared by consumers; there is no document-keyed
// or cross-request cache that can become stale after an edit.
type resolvedPlanScene struct {
	Routing       *routing.RoutingReport
	node          *model.Node
	Rects         []geometry.PlanRect
	byID          map[string]geometry.PlanRect
	Edges         []scene.PlanEdge
	ox, oy        float64
	width, height float64
	reading       bool
	details       bool
	Content       *routing.PlanContentLayout
	Crowding      *quality.PlanRouteCrowding
}

func ResolvePlanScene(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize, details bool) *resolvedPlanScene {
	if n == nil {
		return &resolvedPlanScene{details: details}
	}
	if model.UsesReadingPlan(canvas) {
		return resolveReadingPlan(n, theme, canvas, optimize, details)
	}
	n, rects := layout.ResolvedPlanGeometry(n, theme, canvas)
	return resolvePlanSceneGeometry(n, rects, canvas, optimize, details)
}

func resolvePlanSceneGeometry(n *model.Node, rects []geometry.PlanRect, canvas *model.Canvas, optimize, details bool) *resolvedPlanScene {
	if canvas != nil && canvas.Routing == "negotiated" {
		copy := *n
		copy.Connectors = scene.PolicyConnectors(n, canvas)
		n = &copy
	}
	p := &resolvedPlanScene{node: n, Rects: rects, details: details}
	p.byID, p.Edges = routing.RoutePlanGeometry(n, rects, optimize)
	if len(rects) == 0 {
		return p
	}
	p.ox, p.oy, p.width, p.height = routing.PlanFrame(rects, p.Edges, canvas)
	if optimize {
		p.Edges, p.Content = routing.RefinePlanRoutesContent(rects, p.Edges, p.ox, p.oy, 32)
		p.Edges, p.Content, p.Crowding = routing.RefinePlanRouteCrowding(rects, p.Edges, p.Content, p.ox, p.oy)
		p.Edges, p.Content = routing.SimplifyPlanRoutes(rects, p.Edges, p.Content, p.ox, p.oy)
		p.Crowding = routing.ObservePlanRouteCrowding(rects, p.Edges, p.ox, p.oy)
	}
	if canvas != nil && canvas.Routing == "negotiated" {
		p.Edges, p.Routing = routing.NegotiatePlan(rects, p.Edges, canvas)
		p.Content = nil
		p.ox, p.oy, p.width, p.height = routing.PlanFrame(rects, p.Edges, canvas)
		p.Crowding = routing.ObservePlanRouteCrowding(rects, p.Edges, p.ox, p.oy)
	}
	return p
}

func (p *resolvedPlanScene) LayoutContent() *routing.PlanContentLayout {
	if p.Content == nil {
		c := routing.ResolvePlanContent(p.Rects, p.Edges, p.ox, p.oy, p.details)
		p.Content = &c
	}
	return p.Content
}

func (p *resolvedPlanScene) Evaluate(defects quality.VisualDefects) *quality.PlanReport {
	var leaves []geometry.PlanRect
	for _, r := range p.Rects {
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	report := quality.EvalGeomWithDefects(leaves, p.Edges, defects)
	if p.Crowding == nil {
		p.Crowding = routing.ObservePlanRouteCrowding(p.Rects, p.Edges, p.ox, p.oy)
	}
	report.RouteCrowding = p.Crowding
	if defects != nil {
		for k, v := range routing.PlanCrowdingDefects(p.Crowding) {
			defects[k] = v
		}
	}
	return report
}

// BuildPlanModel resolves a scene to its flat geometry with the scorecard-
// guided router (the better out-of-box default).
func BuildPlanModel(n *model.Node, theme *model.Theme, canvas *model.Canvas) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	return BuildPlanModelOpt(n, theme, canvas, true)
}

// BuildPlanModelOpt shares geometry between baseline and optimized routes.
// Only route selection/refinement changes when optimize changes.
func BuildPlanModelOpt(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize bool) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	p := ResolvePlanScene(n, theme, canvas, optimize, false)
	return p.Rects, p.byID, p.Edges
}

// Keep the original router available as the complete compatibility baseline.
// Refinement only replaces fully verified automatic routes.
func BuildPlanModelBase(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize bool) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	n, rects = layout.ResolvedPlanGeometry(n, theme, canvas)
	byID, edges = routing.RoutePlanGeometry(n, rects, optimize)
	return
}
