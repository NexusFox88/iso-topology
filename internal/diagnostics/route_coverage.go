package diagnostics

import (
	"fmt"
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// SubmittedRouteCoverage measures known opaque coverage of emitted polyline
// strokes. It complements ground-plane tunnels: a tall body can hide a route
// without intersecting its world footprint. Unknown coverage stays unknown.
func SubmittedRouteCoverage(observed *render.SceneResult) quality.VisualDefects {
	out := quality.VisualDefects{}
	if observed == nil {
		return out
	}
	for _, route := range observed.Routes {
		d := route.Drawing
		if d == nil || d.Kind != "polyline" || d.Spatial != nil && d.Spatial.Mode == "depth" {
			continue
		}
		for _, span := range d.Coverage.Spans {
			if span.Segment < 0 || span.Segment+1 >= len(d.Points) {
				continue
			}
			a, b := d.Points[span.Segment], d.Points[span.Segment+1]
			length := math.Hypot(b[0]-a[0], b[1]-a[1]) * (span.T1 - span.T0)
			for _, id := range span.OpaqueParts {
				out[quality.VisualDefect{Kind: "route-covered", A: id, Edge: route.Index}] += length
			}
		}
	}
	for k, v := range out {
		if v <= 1 {
			delete(out, k)
		}
	}
	return out
}

func SubmittedRouteCoverageReport(observed *render.SceneResult) []ReportDefect {
	defects := SubmittedRouteCoverage(observed)
	keys := make([]quality.VisualDefect, 0, len(defects))
	for k := range defects {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Edge != keys[j].Edge {
			return keys[i].Edge < keys[j].Edge
		}
		return keys[i].A < keys[j].A
	})
	var out []ReportDefect
	for _, k := range keys {
		out = append(out, ReportDefect{Kind: k.Kind, Severity: "warning", Location: fmt.Sprintf("connector[%d], %s", k.Edge, k.A), Message: fmt.Sprintf("Submitted polyline has %.1fpx covered by opaque node fill.", defects[k])})
	}
	return out
}
