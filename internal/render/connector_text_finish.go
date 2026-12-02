package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

// A later infeasible label is retained at its midpoint. It can invalidate an
// earlier placement; final status must describe the whole submitted scene.
// Typography pointers are shared by the drawing/result records at emission.
func FinishConnectorText(svg string, records []routing.ConnectorLabelRecord) string {
	for i, a := range records {
		for j, b := range records {
			if i != j && geometry.Collides(routing.ConnectorLabelRect(a.Label), []geometry.ScreenRect{routing.ConnectorLabelRect(b.Label)}) {
				a.Label.Typography.Placement = "blocked"
			}
		}
		if a.Label.Typography.Placement == "blocked" {
			old := fmt.Sprintf(`<g data-connector-label="%d" data-label-placement="clear-within-scope">`, a.ConnectorIndex)
			new := fmt.Sprintf(`<g data-connector-label="%d" data-label-placement="blocked">`, a.ConnectorIndex)
			svg = strings.Replace(svg, old, new, 1)
		}
	}
	return svg
}
