package render

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// A plan scene lives for one request. Its resolved geometry, accepted routes,
// frame and final content are shared by consumers; there is no document-keyed
// or cross-request cache that can become stale after an edit.
type resolvedPlanScene struct {
	node          *model.Node
	Rects         []geometry.PlanRect
	byID          map[string]geometry.PlanRect
	Edges         []scene.PlanEdge
	ox, oy        float64
	width, height float64
	details       bool
	Content       *routing.PlanContentLayout
	Crowding      *quality.PlanRouteCrowding
}

func ResolvePlanScene(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize, details bool) *resolvedPlanScene {
	if n == nil {
		return &resolvedPlanScene{details: details}
	}
	n, rects := ResolvedPlanGeometry(n, theme, canvas)
	return resolvePlanSceneGeometry(n, rects, canvas, optimize, details)
}

func resolvePlanSceneGeometry(n *model.Node, rects []geometry.PlanRect, canvas *model.Canvas, optimize, details bool) *resolvedPlanScene {
	p := &resolvedPlanScene{node: n, Rects: rects, details: details}
	p.byID, p.Edges = routePlanGeometry(n, rects, optimize)
	if len(rects) == 0 {
		return p
	}
	p.ox, p.oy, p.width, p.height = routing.PlanFrame(rects, p.Edges, canvas)
	if optimize {
		p.Edges, p.Content = routing.RefinePlanRoutesContent(rects, p.Edges, p.ox, p.oy, 32)
		p.Edges, p.Content, p.Crowding = routing.RefinePlanRouteCrowding(rects, p.Edges, p.Content, p.ox, p.oy)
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
