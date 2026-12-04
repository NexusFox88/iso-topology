package layout

import (
	"math"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// arrangeModelGraph retains graph placement as a preference, then enforces
// disjoint ground territories. Force placement optimizes centre distances and
// cannot by itself guarantee clearance for differently sized group slabs.
// This opt-in path also keeps authored pins authoritative across force trials.
func arrangeModelGraph(parts []*model.CompositePart, connectors []*model.Connector, lay *model.Layout, cell float64, path string, issues *[]model.Issue) {
	var kids []*model.CompositePart
	pins := map[*model.CompositePart]model.WorldPoint{}
	for _, p := range parts {
		if p == nil || p.ID == "" {
			continue
		}
		kids = append(kids, p)
		if p.Offset != nil {
			pins[p] = *p.Offset
		}
	}
	arrangeScopedGraph(kids, connectors, lay, cell, path, issues)
	gap := 1.4 * cell
	if lay.Gap != nil && *lay.Gap >= 0 {
		gap = *lay.Gap * cell
	}
	var placed []*model.CompositePart
	for _, p := range kids {
		if pin, ok := pins[p]; ok {
			cp := pin
			p.Offset = &cp
			placed = append(placed, p)
		}
	}
	for _, p := range kids {
		if _, ok := pins[p]; ok {
			continue
		}
		if p.Offset == nil {
			p.Offset = &model.WorldPoint{}
		}
		pref := *p.Offset
		w, d := scene.PartFootprint(p)
		fits := func(x, y float64, clearance float64) bool {
			for _, other := range placed {
				o := other.Offset
				ow, od := scene.PartFootprint(other)
				if x < o.WX+ow+clearance && x+w+clearance > o.WX && y < o.WY+od+clearance && y+d+clearance > o.WY {
					return false
				}
			}
			return true
		}
		// Correct real collisions, not a user's already clear tight composition.
		if !fits(pref.WX, pref.WY, 0) {
			type point struct{ x, y float64 }
			var candidates []point
			for _, other := range placed {
				o := other.Offset
				ow, od := scene.PartFootprint(other)
				candidates = append(candidates,
					point{o.WX + ow + gap, math.Max(0, pref.WY)},
					point{o.WX - w - gap, math.Max(0, pref.WY)},
					point{math.Max(0, pref.WX), o.WY + od + gap},
					point{math.Max(0, pref.WX), o.WY - d - gap})
			}
			best := math.Inf(1)
			for _, c := range candidates {
				dist := math.Hypot(c.x-pref.WX, c.y-pref.WY)
				if c.x < 0 || c.y < 0 || dist >= best || !fits(c.x, c.y, gap) {
					continue
				}
				best, p.Offset.WX, p.Offset.WY = dist, c.x, c.y
			}
		}
		placed = append(placed, p)
	}
}
