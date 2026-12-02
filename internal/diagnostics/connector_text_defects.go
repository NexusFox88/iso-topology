package diagnostics

import (
	"strings"

	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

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
	for i, c := range n.Connectors {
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
