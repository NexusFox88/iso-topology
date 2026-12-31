package editing

import (
	"context"
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// shortlist estimates port pressure on the occupied faces only. No SVG,
// labels, interaction model or source edits are produced by this pass.
func shortlist(ctx context.Context, d *model.Document, grids []layout.ReadingGrid, pitch, gap, width float64) []layout.ReadingGrid {
	if len(grids) <= gridBudget {
		return grids
	}
	work := projectDefaults(d, true, true)
	model.UseReadingGrid(work.Canvas)
	model.UseAutomaticPorts(work.Canvas)
	autoSize := style.PrepareReadingCards(work)
	style.StyleReadingRoles(work)
	style.FitReadingFaces(work, width, autoSize)
	resolveInferredFaces(work.Scene().Parts)
	n := work.Scene()
	var ranks []gridEstimate
	seen := map[[64][4]int]bool{}
	evaluate := func(g layout.ReadingGrid) {
		if ctx.Err() != nil {
			return
		}
		key := g.Footprint()
		if seen[key] {
			return
		}
		seen[key] = true
		g.Apply(n, pitch, gap)
		var infos []scene.PartInfo
		var walk func([]*model.CompositePart, float64, float64, float64)
		walk = func(parts []*model.CompositePart, x, y, z float64) {
			for _, p := range parts {
				q := p.Geom
				shape := p.Shape
				if len(p.Parts) > 0 {
					shape = "rectangle"
				}
				ox, oy := x+p.Offset.WX, y+p.Offset.WY
				infos = append(infos, scene.PartInfo{Id: p.ID, IsSubstrate: len(p.Parts) > 0, Shape: shape, OffWX: ox, OffWY: oy, OffWZ: z, W: q.W, D: q.D, H: q.H})
				walk(p.Parts, ox, oy, z+q.H)
			}
		}
		walk(n.Parts, 0, 0, 0)
		solver := routing.NewReadingRouter(infos, 0, 0)
		solver.PlanPorts(n.Connectors)
		var paths [][][2]float64
		type membership struct {
			group string
			x, y  float64
		}
		within := map[string]membership{}
		for _, g := range n.Parts {
			for _, p := range g.Parts {
				within[p.ID] = membership{g.ID, p.Offset.WX + p.Geom.W/2, p.Offset.WY + p.Geom.D/2}
			}
		}
		bends := 0
		cost := 0.
		minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, b := range infos {
			x, y := b.OffWX-b.OffWY, b.OffWX+b.OffWY
			minX, maxX = min(minX, x-b.D), max(maxX, x+b.W)
			minY, maxY = min(minY, y), max(maxY, y+b.W+b.D)
		}
		wide, high := (maxX-minX)*geometry.Cos30, (maxY-minY)/2
		cost += wide*.24 + max(0, high-wide*.78)*3.5
		// The long side determines the smallest available em after projection.
		cost += max(0, wide-5.6*pitch) * 1.8
		for _, b := range infos {
			if b.IsSubstrate && b.W > pitch*3 && b.D <= pitch && b.OffWX-b.OffWY+b.W+pitch > maxX {
				cost += 550
			}
		}
		for _, group := range n.Parts {
			if len(group.Parts) < 3 || group.Geom.D < pitch {
				continue
			}
			// Keep space behind a hub so a later branch can avoid the
			// existing exits and the caption on the near edge.
			for _, p := range group.Parts {
				if p.Offset.WY < pitch*.5 && (p.Offset.WX < pitch*.5 || p.Offset.WX > group.Geom.W-pitch) {
					cost += 850
				}
			}
		}
		for _, edge := range n.Connectors {
			a, b := within[edge.From], within[edge.To]
			if a.group != "" && a.group == b.group {
				dx, dy := math.Abs(a.x-b.x), math.Abs(a.y-b.y)
				cost += (dx+dy)/pitch*270 + min(dx, dy)/pitch*500
			} else if a.group == "" && b.group != "" {
				// Prefer an unobstructed entrance onto the leading side of a
				// tray. This keeps its opposite side free for an extension.
				for _, root := range n.Parts {
					if root.ID == edge.From && len(root.Parts) == 0 {
						for _, lane := range n.Parts {
							if lane.ID == b.group && lane.Geom.D > pitch {
								dx := (lane.Offset.WX + b.x) - (root.Offset.WX + root.Geom.W/2)
								dy := (lane.Offset.WY + b.y) - (root.Offset.WY + root.Geom.D/2)
								cost += min(2400, (max(0, pitch-dx)+math.Abs(dy))*3)
							}
						}
					}
				}
			}
			line, ok := solver.Resolve(edge)
			p := line.Points
			if !ok || len(p) < 2 {
				cost += 100000
				continue
			}
			if ctx.Err() != nil {
				return
			}
			bends += len(p) - 2
			length := 0.
			for j := 1; j < len(p); j++ {
				a, b := p[j-1], p[j]
				length += math.Hypot(b[0]-a[0], b[1]-a[1])
				for _, previous := range paths {
					for k := 1; k < len(previous); k++ {
						if _, _, _, _, cross := geometry.InteriorContact(a, b, previous[k-1], previous[k], .5); cross {
							if len(n.Connectors) > len(infos) {
								cost += 1460
							} else {
								cost += 20000
							}
						}
					}
				}
			}
			direct := math.Hypot(p[0][0]-p[len(p)-1][0], p[0][1]-p[len(p)-1][1])
			cost += length/24 + float64(len(p)-2)*92 + max(0, length/max(1, direct)-1.25)*60
			if edge.Label != "" {
				cost += max(0, 114-length) * 25
			}
			if len(n.Connectors) > len(infos) {
				cost += float64(len(p)-2) * 330
			}
			paths = append(paths, p)
		}
		ranks = append(ranks, gridEstimate{g, cost, bends})
	}
	sortRanks := func() { sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].cost < ranks[j].cost }) }
	for _, g := range grids {
		evaluate(g)
	}
	if ctx.Err() != nil {
		return nil
	}
	sortRanks()
	if len(n.Connectors) >= 5 {
		for _, v := range ranks[:min(4, len(ranks))] {
			for _, g := range v.grid.LocalRepairs() {
				evaluate(g)
			}
		}
		if ctx.Err() != nil {
			return nil
		}
		sortRanks()
	}
	return selectGrids(ranks, len(n.Connectors))
}

type gridEstimate struct {
	grid  layout.ReadingGrid
	cost  float64
	bends int
}

const gridBudget = 8

// Similar port assignments can crowd out a very different, straighter
// arrangement. If even the short list needs detours, keep six winners by
// total cost and reserve two slots for simpler routes in the leading band.
// This operates only on coarse paths, before any of the eight full renders.
func selectGrids(ranks []gridEstimate, edges int) []layout.ReadingGrid {
	diverse := len(ranks) > gridBudget && edges > 0
	for _, r := range ranks[:min(gridBudget, len(ranks))] {
		if r.bends <= edges {
			diverse = false
			break
		}
	}
	if diverse {
		alternatives := ranks[gridBudget-2 : min(4*gridBudget, len(ranks))]
		sort.SliceStable(alternatives, func(i, j int) bool { return alternatives[i].bends < alternatives[j].bends })
	}
	out := make([]layout.ReadingGrid, min(gridBudget, len(ranks)))
	for i := range out {
		out[i] = ranks[i].grid
	}
	return out
}
