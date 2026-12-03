package layout

// The measured-box clearance rule is adapted from open-diagram's Diagram.ring
// and _separation, Copyright (c) 2026 Luke Deasy, MIT licensed. See
// LICENSES/open-diagram.txt and development/open-diagram-integration.md.

import (
	"math"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// ringClearanceRadius preserves the existing circle, angular order and minimum
// radius, but expands it until EVERY pair of measured footprints has gap on at
// least one axis. A hub-only estimate misses collisions between satellites.
//
// open-diagram grows a trial radius in steps and checks all pairs each time.
// Here centres are linear in radius: separation on x is
// R*abs(cos(a)-cos(b)) - (width(a)+width(b))/2, and similarly on y.
// Solving each pair's inequality gives the same clearance rule in one bounded
// O(n²) pass, without step-size overshoot or an unbounded search loop.
// Authored offsets remain fine-tune deltas, applied by arrangeRing afterwards;
// they are never silently cancelled to enforce automatic spacing.
func ringClearanceRadius(kids []*model.CompositePart, radius, gap float64) float64 {
	type box struct{ x, y, w, d float64 }
	boxes := make([]box, len(kids))
	for i, p := range kids {
		w, d := scene.PartFootprint(p)
		boxes[i] = box{w: w, d: d}
		if i > 0 {
			angle := -math.Pi/2 + 2*math.Pi*float64(i-1)/float64(len(kids)-1)
			boxes[i].x, boxes[i].y = math.Cos(angle), math.Sin(angle)
		}
	}
	axisRadius := func(distance, extent float64) float64 {
		if distance < 1e-12 {
			return math.Inf(1)
		}
		return (extent + gap) / distance
	}
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			rx := axisRadius(math.Abs(a.x-b.x), (a.w+b.w)/2)
			ry := axisRadius(math.Abs(a.y-b.y), (a.d+b.d)/2)
			radius = math.Max(radius, math.Min(rx, ry))
		}
	}
	return radius
}
