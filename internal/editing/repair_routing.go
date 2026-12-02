package editing

import (
	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
)

// maxRoutingUpgradesPerRound caps how many connectors one repair iteration
// may upgrade, so a dense scene escalates gradually and every accepted step
// stays individually measured against the converging loop.
const maxRoutingUpgradesPerRound = 3

// RepairRouting upgrades orthogonal connectors implicated in a crossing or
// tunnel to orthogonal2, one at a time, keeping only strict improvements.
// Returns whether any connector's routing changed.
func RepairRouting(doc *model.Document, scene *model.Node) bool {
	if doc == nil || scene == nil || len(scene.Connectors) == 0 {
		return false
	}
	// Candidate screen before any (expensive) measurement: only a plain
	// orthogonal connector with no hand-authored route override (bend /
	// waypoints — a user-dragged route is the user's call, never rerouted).
	candidate := repairableOrthogonal
	any := false
	for _, c := range scene.Connectors {
		if candidate(c) {
			any = true
			break
		}
	}
	if !any {
		return false
	}
	before := diagnostics.Readability(doc)
	base := diagnostics.RoutingDefectSum(before)
	if base <= 0 {
		return false // no crossing/tunnel anywhere — nothing to repair
	}
	baseCost := before.Cost
	defectsBefore := diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
	implicated := diagnostics.RoutingDefectConnectors(scene, doc.Theme, doc.Canvas)
	changed, upgrades := false, 0
	for ci := 0; ci < len(scene.Connectors) && upgrades < maxRoutingUpgradesPerRound; ci++ {
		c := scene.Connectors[ci]
		if !candidate(c) || !implicated[ci] {
			continue
		}
		c.Routing = "orthogonal2"
		now := diagnostics.Readability(doc)
		sum := diagnostics.RoutingDefectSum(now)
		var nextDefects quality.VisualDefects
		if sum < base-1e-9 && now.Cost < baseCost-1e-9 {
			nextDefects = diagnostics.SceneVisualDefects(scene, doc.Theme, doc.Canvas)
		}
		if nextDefects != nil && nextDefects.NoWorseThan(defectsBefore) {
			base, baseCost = sum, now.Cost
			defectsBefore = nextDefects
			changed = true
			upgrades++
			if base <= 0 {
				break // routing-clean — stop escalating
			}
		} else {
			c.Routing = "orthogonal" // no strict win — roll back untouched
		}
	}
	return changed
}

// repairableOrthogonal excludes every authored route override before repair.
func repairableOrthogonal(c *model.Connector) bool {
	return c != nil && c.Routing == "orthogonal" && c.Elbow == "" && c.Bend == nil && len(c.Waypoints) == 0 && len(c.Waypoints3D) == 0
}
