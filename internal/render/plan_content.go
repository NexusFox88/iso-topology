package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

func emitPlanLegacyPill(sb *strings.Builder, p routing.PlanPill) {
	g := routing.MeasurePlanPill(p)
	if g.Custom {
		fmt.Fprintf(sb, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="4" ry="4" fill="%s" stroke="#e2e8f0" stroke-width="1"/><text x="%.2f" y="%.2f" font-family="%s" font-weight="%s" font-size="%.2f" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`, g.X-g.W/2, g.Y-g.H/2, g.W, g.H, svgdoc.PlanEsc(p.Bg), g.X, g.Y, svgdoc.PlanEsc(g.Family), svgdoc.PlanEsc(g.Weight), g.Size, svgdoc.PlanEsc(p.Ink), svgdoc.PlanEsc(p.Label))
		return
	}
	fmt.Fprintf(sb, `<rect x="%.2f" y="%.2f" width="%.2f" height="16" rx="4" ry="4" fill="%s" stroke="#e2e8f0" stroke-width="1"/>`+`<text x="%.2f" y="%.2f" font-size="10" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`, g.X, g.Y, g.W, svgdoc.PlanEsc(p.Bg), g.X+g.W/2, g.Y+8, svgdoc.PlanEsc(p.Ink), svgdoc.PlanEsc(p.Label))
}
