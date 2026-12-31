package render

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// A fused multiply-add can move a caption exactly at half a hundredth
// across the SVG formatter's tie boundary. Snap only after positioning.
func readingCoordinate(v float64) float64 {
	return math.Round(math.Round(v*1e6)/1e4) / 100
}

// Preserve world centers while reserving room for separate arrows and
// titles. The offline reader and Studio share paint, hit areas and reports.
func resolveReadingPlan(root *model.Node, theme *model.Theme, canvas *model.Canvas, optimize, details bool) *resolvedPlanScene {
	n, rects := layout.ResolvedPlanGeometry(root, theme, canvas)
	dark := style.PlanIsDark(canvas.Background)
	for i := range rects {
		r := &rects[i]
		r.FontSize = 19
		r.Family, r.Weight = "Source Sans Pro", "600"
		if r.Container {
			if dark {
				r.Fill, r.TextColor, r.Stroke = "#0D1A2A", "#DCEBFF", "#446481"
			}
			continue
		}
		if dark && !style.PlanIsDark(r.Fill) {
			r.Fill, r.TextColor = "#182537", "#ECF4FF"
		}
		// Use the same rounding on all CPUs before routing. Even a single
		// ULP at a clearance boundary can switch a path to the opposite face.
		r.Y = math.FMA(.14, r.D, r.Y)
		r.D *= .72
		if r.W > 150 {
			r.X += 10
			r.W -= 20
		}
	}
	p := resolvePlanSceneGeometry(n, rects, canvas, optimize, details)
	routing.SpreadReadingPorts(p.Edges, p.Rects)
	p.Content = nil
	p.reading = true
	p.Crowding = routing.ObservePlanRouteCrowding(p.Rects, p.Edges, p.ox, p.oy)
	for i, text := range p.LayoutContent().Texts {
		if text.Font == nil && p.Rects[i].Label != "" {
			r := p.Rects[i]
			record := &p.Content.Texts[i].Record
			record.FontSize = min(19, (r.W-14)/float64(len([]rune(r.Label))))
			if r.Container {
				record.FontSize = 18
			}
			record.FontWeight = "600"
		}
	}
	return p
}
