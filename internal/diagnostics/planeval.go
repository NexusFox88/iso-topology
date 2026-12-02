package diagnostics

import (
	"context"
	"fmt"

	"github.com/MarkovWangRR/iso-topology/internal/d2input"
	"github.com/MarkovWangRR/iso-topology/internal/input"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
)

// EvaluatePlanText parses a document and scores its plan-view layout.
func EvaluatePlanText(format string, src []byte) (*quality.PlanReport, error) {
	doc, err := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if err != nil {
		return nil, err
	}
	scene := doc.Scene()
	if scene == nil {
		return nil, fmt.Errorf("document has no scene to evaluate")
	}
	return EvaluatePlan(scene, doc.Theme, doc.Canvas), nil
}

// EvaluatePlan computes the scorecard from a scene's flat geometry.
func EvaluatePlan(n *model.Node, theme *model.Theme, canvas *model.Canvas) *quality.PlanReport {
	return render.ResolvePlanScene(n, theme, canvas, true, false).Evaluate(nil)
}

// RenderPlanAnnotated renders the plan view with every crossing and tunnelling
// edge highlighted in red, and returns the scorecard alongside it.
func RenderPlanAnnotated(n *model.Node, theme *model.Theme, canvas *model.Canvas) (string, *quality.PlanReport) {
	p := render.ResolvePlanScene(n, theme, canvas, true, false)
	rep := p.Evaluate(nil)
	return render.RenderResolvedPlan(p, canvas, rep, nil, nil), rep
}
