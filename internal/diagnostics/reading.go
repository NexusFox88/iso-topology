package diagnostics

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// LabelGap measures a label against its own drawable line, excluding opaque
// spans. Labels on parallel and reverse edges must not borrow other routes.
func LabelGap(d *routing.ConnectorDrawing) float64 {
	if d == nil || d.Label == nil || d.Kind != "polyline" {
		return math.Inf(1)
	}
	box := routing.ConnectorLabelRect(*d.Label)
	// Leave the pill padding out of the association test.
	box = box.Inflate(-min(4, d.Label.Rect[3]*.2))
	best := math.Inf(1)
	for _, span := range d.Coverage.Spans {
		if len(span.OpaqueParts) > 0 || span.Segment < 0 || span.Segment+1 >= len(d.Points) {
			continue
		}
		a, b := d.Points[span.Segment], d.Points[span.Segment+1]
		at := func(t float64) float64 {
			x, y := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			return math.Hypot(max(0, box.X0-x, x-box.X1), max(0, box.Y0-y, y-box.Y1))
		}
		lo, hi := span.T0, span.T1
		for n := 0; n < 32; n++ {
			l, r := (2*lo+hi)/3, (lo+2*hi)/3
			if at(l) < at(r) {
				hi = r
			} else {
				lo = l
			}
		}
		best = min(best, at((lo+hi)/2))
	}
	return best
}

func ReadingDefects(n *model.Node, result render.SceneResult, display *DisplayReport, width float64) []ReportDefect {
	var issues []ReportDefect
	if display == nil || display.SVGWidth <= 0 || display.Status != "complete" {
		return []ReportDefect{{Severity: "error", Kind: "measurement", Location: "canvas", Message: "Cannot measure final type at the requested width."}}
	}
	scale := width / display.SVGWidth
	headings := map[string]bool{}
	var groups func([]*model.CompositePart)
	groups = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if len(p.Parts) > 0 {
				headings[p.ID] = true
				groups(p.Parts)
			}
		}
	}
	groups(n.Parts)
	if len(headings) > 0 {
		// DisplayReport only retains the eight smallest lines. A group title
		// outside that list must still pass the larger caption threshold.
		if obs, e := svgdoc.InspectTypographyScale(result.SVG); e == nil {
			for _, line := range obs.Text {
				if headings[line.ID] && line.ProjectedEm*scale < 14 {
					issues = append(issues, ReportDefect{Severity: "error", Kind: "small-heading", Location: line.ID, Message: fmt.Sprintf("Group title needs at least %.0f px of display width.", math.Ceil(14*display.SVGWidth/line.ProjectedEm))})
				}
			}
		}
	}
	if len(result.Routes) != len(n.Connectors) {
		issues = append(issues, ReportDefect{Severity: "error", Kind: "missing-route", Location: "connectors", Message: "Rendered edge count differs from the source."})
	}

	var labels []geometry.ScreenRect
	for _, r := range result.Routes {
		d := r.Drawing
		if d == nil {
			continue
		}
		add := func(kind, msg string) {
			issues = append(issues, ReportDefect{Severity: "error", Location: fmt.Sprintf("connector[%d]", r.Index), Kind: kind, Message: msg})
		}
		if len(d.Coverage.UnresolvedParts) > 0 {
			add("coverage", fmt.Sprintf("Cannot establish route visibility at %v.", d.Coverage.UnresolvedParts))
		}
		if len(d.Arrow) == 3 {
			a, b, c := d.Arrow[0], d.Arrow[1], d.Arrow[2]
			if math.Hypot(a[0]-(b[0]+c[0])/2, a[1]-(b[1]+c[1])/2)*scale < 5.99 {
				add("small-arrow", "Arrow is shorter than 6 display pixels.")
			}
		}
		if d.Label == nil {
			continue
		}
		if gap := LabelGap(d) * scale; gap > 4 {
			add("label-gap", fmt.Sprintf("%q is %.1f px from its own visible path. Open space alongside that edge.", d.Label.Text, gap))
		}
		rect := routing.ConnectorLabelRect(*d.Label)
		for _, old := range labels {
			if old.Inflate(4/scale - .01).Intersects(rect) {
				add("label-gap", "Adjacent captions need at least 4 display pixels of clearance.")
				break
			}
		}
		labels = append(labels, rect)
		for _, other := range result.Routes {
			if other.Drawing == nil {
				continue
			}
			if other.Index != r.Index {
				pts := other.Drawing.Points
				for j := 1; j < len(pts); j++ {
					if routing.ConnectorTextStrokeHits(rect.Inflate(-2), []routing.ConnectorTextStroke{{A: pts[j-1], B: pts[j]}}) {
						add("label-binding", fmt.Sprintf("Another route, connector[%d], crosses this caption.", other.Index))
						break
					}
				}
			}
			for _, pt := range other.Drawing.Arrow {
				if pt[0] > rect.X0 && pt[0] < rect.X1 && pt[1] > rect.Y0 && pt[1] < rect.Y1 {
					add("arrow-caption", "Caption obscures an arrow.")
					break
				}
			}
		}
	}
	return issues
}
