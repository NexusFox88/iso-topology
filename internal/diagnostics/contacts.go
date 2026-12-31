package diagnostics

import (
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/render"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

// DrawingContacts checks the submitted centerlines. A shared node is not
// evidence of a shared port. Only opaque spans hide a geometric crossing.
func DrawingContacts(routes []routing.ConnectorRoute, scale float64) []ReportDefect {
	return SubmittedContacts(routes, scale, "")
}

func SubmittedContacts(routes []routing.ConnectorRoute, scale float64, svg string) []ReportDefect {
	var out []ReportDefect
	if scale <= 0 {
		return nil
	}
	for i, r := range routes {
		d := r.Drawing
		if d == nil || d.Kind != "polyline" || len(d.Points) < 2 {
			out = append(out, ReportDefect{Kind: "route-unmeasured", Severity: "error", Location: fmt.Sprintf("connector[%d]", r.Index), Message: "No measurable submitted polyline."})
			continue
		}
		for _, s := range routes[:i] {
			e := s.Drawing
			if e == nil || e.Kind != "polyline" {
				continue
			}
			for j := 1; j < len(d.Points); j++ {
				for k := 1; k < len(e.Points); k++ {
					x, y, t, u, ok := geometry.InteriorContact(d.Points[j-1], d.Points[j], e.Points[k-1], e.Points[k], .5/scale)
					if !ok {
						continue
					}
					kind, level := "route-crossing", "error"
					if covered(d, j-1, t) || covered(e, k-1, u) {
						kind, level = "projected-crossing", "warning"
					} else if render.HasOverpass(svg, s.Index, r.Index, k-1, j-1, x, y) {
						kind, level = "route-bridge", "warning"
					}
					out = append(out, ReportDefect{Kind: kind, Severity: level, Location: fmt.Sprintf("connector[%d], connector[%d]", s.Index, r.Index), Message: fmt.Sprintf("%s at SVG (%.2f, %.2f) on segments %d and %d.", kind, x, y, k-1, j-1)})
				}
			}
		}
	}
	return out
}

func covered(d *routing.ConnectorDrawing, segment int, t float64) bool {
	for _, s := range d.Coverage.Spans {
		if s.Segment == segment && len(s.OpaqueParts) > 0 && t > s.T0 && t < s.T1 {
			return true
		}
	}
	return false
}
