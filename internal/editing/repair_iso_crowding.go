package editing

import (
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

// This actuator uses the public painter, not the experimental depth renderer.
// It only chooses the other existing elbow order for an automatic route. A
// strict reduction in conflict identities must preserve every observed defect,
// terminal, marker, label, per-edge complexity and visible ink fraction.
func RepairIsoRouteCrowding(doc *model.Document, scene *model.Node) bool {
	if doc == nil || scene == nil || len(scene.Connectors) < 2 || (doc.Canvas != nil && doc.Canvas.Projection == "top") {
		return false
	}
	eligible := func(c *model.Connector) bool {
		return repairableOrthogonal(c) && !strings.Contains(c.From, ".") && !strings.Contains(c.To, ".")
	}
	any := false
	for _, c := range scene.Connectors {
		any = any || eligible(c)
	}
	if !any {
		return false
	}
	before := render.RenderSceneObserved(doc, true)
	if before.IsoRouteCrowding == nil || before.IsoRouteCrowding.Status != "complete" || len(before.IsoRouteCrowding.Conflicts) == 0 {
		return false
	}
	// Legacy pills and unbound screen labels cannot prove their real text ink.
	for _, label := range before.ScreenLabels {
		if label.TextMetrics != "shaped-ink" {
			return false
		}
	}
	for _, r := range before.Routes {
		if r.Drawing != nil && r.Drawing.Label != nil && r.Drawing.Label.Typography == nil {
			return false
		}
	}
	baseCost := diagnostics.Readability(doc).Cost
	defects := diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
	changed, attempts := false, 0
	for i, c := range scene.Connectors {
		if !eligible(c) {
			continue
		}
		implicated := false
		for _, v := range before.IsoRouteCrowding.Conflicts {
			implicated = implicated || v.ConnectorIndex == i || v.PeerIndex == i
		}
		if !implicated {
			continue
		}
		for _, elbow := range []string{"xFirst", "yFirst"} {
			if attempts == 8 {
				return changed
			}
			attempts++
			c.Elbow = elbow
			after := render.RenderSceneObserved(doc, true)
			crowding := after.IsoRouteCrowding
			if crowding != nil && crowding.Status == "complete" && len(crowding.Conflicts) < len(before.IsoRouteCrowding.Conflicts) &&
				routing.IsoCrowdingDefects(crowding).NoWorseThan(routing.IsoCrowdingDefects(before.IsoRouteCrowding)) && diagnostics.IsoCrowdingRouteQuality(before, after) {
				cost := diagnostics.Readability(doc).Cost
				if cost <= baseCost+1e-9 {
					next := diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
					if next.NoWorseThan(defects) {
						before, defects, baseCost, changed = after, next, cost, true
						break
					}
				}
			}
			c.Elbow = ""
		}
	}
	return changed
}
