package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

func ClipQuadraticEndpoints(pts, source, target [][2]float64, startInset, endInset float64) [][2]float64 {
	return ClipQuadraticRegions(pts, geometry.ScreenRegion{source}, geometry.ScreenRegion{target}, startInset, endInset)
}

func ClipQuadraticRegions(pts [][2]float64, source, target geometry.ScreenRegion, startInset, endInset float64) [][2]float64 {
	return ClipQuadraticRegionsTracked(pts, source, target, startInset, endInset, nil)
}

func ClipQuadraticRegionsTracked(pts [][2]float64, source, target geometry.ScreenRegion, startInset, endInset float64, trace *ConnectorPathTrace) [][2]float64 {
	q := geometry.Quadratic{pts[0], pts[1], pts[2]}
	lo, trimStart := q.EndpointBoundaryRegion(source, true)
	hi, trimEnd := q.EndpointBoundaryRegion(target, false)
	if lo >= hi-1e-12 || (!trimStart && !trimEnd) {
		return pts
	}
	visible := q.Portion(lo, hi)
	// Measure insets along the curve, never along its control polygon. Keep
	// very short exposed spans rather than reversing or deleting the route.
	samples := visible.Samples(.01)
	lengths := make([]float64, len(samples))
	for i := 1; i < len(samples); i++ {
		lengths[i] = lengths[i-1] + math.Hypot(samples[i].P[0]-samples[i-1].P[0], samples[i].P[1]-samples[i-1].P[1])
	}
	if !trimStart {
		startInset = 0
	}
	if !trimEnd {
		endInset = 0
	}
	total := lengths[len(lengths)-1]
	if total > startInset+endInset {
		parameterAt := func(distance float64) float64 {
			for i := 1; i < len(samples); i++ {
				if lengths[i] >= distance && lengths[i] > lengths[i-1] {
					u := (distance - lengths[i-1]) / (lengths[i] - lengths[i-1])
					return samples[i-1].T + u*(samples[i].T-samples[i-1].T)
				}
			}
			return 1
		}
		a, b := parameterAt(startInset), parameterAt(total-endInset)
		visible = visible.Portion(a, b)
		lo, hi = lo+a*(hi-lo), lo+b*(hi-lo)
	}
	if trace != nil {
		trace.Legs[0].portion(lo, hi)
	}
	return [][2]float64{visible[0], visible[1], visible[2]}
}
