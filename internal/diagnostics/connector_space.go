package diagnostics

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/internal/render"
)

// DesignConnectorSpace measures the submitted straight lead into a triangle
// arrow, in the actual submitted polyline. The target is a design preference:
// three arrow lengths and at least 24 display pixels. Known body coverage
// shortens that lead; unresolved bodies are not assumed clear. It is not a collision or
// accessibility certificate; curves, transparent surfaces and arrow ink are
// outside this centreline observation. Existing visibility checks remain gates.
func DesignConnectorSpace(scene render.SceneResult, width, svgWidth float64) (map[int]float64, []ReportDefect) {
	short := map[int]float64{}
	var issues []ReportDefect
	if width <= 0 || svgWidth <= 0 {
		return short, issues
	}
	scale := width / svgWidth
	for _, route := range scene.Routes {
		d := route.Drawing
		if d == nil || d.Kind != "polyline" || len(d.Arrow) != 3 || len(d.Points) < 2 {
			continue
		}
		tip := d.Arrow[0]
		base := [2]float64{(d.Arrow[1][0] + d.Arrow[2][0]) / 2, (d.Arrow[1][1] + d.Arrow[2][1]) / 2}
		arrow := math.Hypot(tip[0]-base[0], tip[1]-base[1])
		last := len(d.Points) - 2
		a, b := d.Points[last], d.Points[last+1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		if length < 1e-8 || arrow < 1e-8 {
			continue
		}
		dx, dy = dx/length, dy/length
		visible := 0.0
		for segment := last; segment >= 0; segment-- {
			a, b := d.Points[segment], d.Points[segment+1]
			sx, sy := b[0]-a[0], b[1]-a[1]
			l := math.Hypot(sx, sy)
			if l < 1e-8 {
				continue
			}
			if math.Abs(sx/l-dx)+math.Abs(sy/l-dy) > .001 {
				break
			}
			cut := 0.0
			endpointTrim := 0.0
			if d.Spatial != nil && d.Spatial.Mode == "depth" {
				for _, span := range d.Spatial.Spans {
					if span.Segment == segment && len(span.Occluders) > 0 {
						cut = math.Max(cut, span.T1)
					}
				}
			} else {
				for _, span := range d.Coverage.Spans {
					if span.Segment == segment && len(span.OpaqueParts) > 0 {
						// Submitted SVG coordinates are rounded. At a contour dock,
						// that can put a few thousandths of a pixel inside the body.
						// Deduct that uncertain endpoint length rather than treating
						// it as a body hiding the entire approach. Interior coverage
						// and coverage beyond the serialization tolerance still cut
						// the lead, including on the final segment.
						tail := l * (1 - span.T0)
						if segment == last && span.T1 == 1 && tail >= 0 &&
							tail <= math.Min(.03, d.Coverage.BoundaryError) {
							endpointTrim = math.Max(endpointTrim, tail)
							continue
						}
						cut = math.Max(cut, span.T1)
					}
				}
			}
			visible += math.Max(0, l*(1-math.Min(1, math.Max(0, cut)))-endpointTrim)
			if cut > 0 {
				break
			}
		}
		required := math.Max(3*arrow, 24/scale)
		if !math.IsNaN(visible) && visible+1e-2 < required {
			short[route.Index] = (required - visible) / required
			issues = append(issues, ReportDefect{Kind: "connector-space", Severity: "warning", Location: fmt.Sprintf("edge:%d", route.Index), Message: fmt.Sprintf("arrow approach has at most %.1f px of submitted straight centreline at %.0f px display width; design target %.1f px (three arrow lengths or 24 px). Unresolved body coverage can reduce it further. Increase automatic spacing or recompose; explicit positions remain authoritative", visible*scale, width, required*scale)})
		}
	}
	return short, issues
}
