package layout

import (
	"context"
	"math"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// Large, flat graphs have too many permutations for pairwise swaps in the
// interactive budget. Traverse dependency paths first, then compare folds
// along the two world axes and across the projected width.
func LargeFlat(n *model.Node) bool {
	if len(n.Parts) <= 20 {
		return false
	}
	for _, p := range n.Parts {
		if p == nil || len(p.Parts) > 0 {
			return false
		}
	}
	return true
}

func sweepGrids(ctx context.Context, g ReadingGrid) []ReadingGrid {
	size := len(g.cells)
	seen := make([]bool, size)
	waiting := make([]int, size)
	for _, e := range g.links {
		waiting[e.b]++
	}
	order := make([]int, 0, size)
	last := -1
	for len(order) < size {
		if ctx.Err() != nil {
			return nil
		}
		next := -1
		// An edge to a ready successor keeps a pipeline continuous. Ties
		// follow source order. In a cycle start where fewest inputs remain.
		for _, e := range g.links {
			if e.a == last && !seen[e.b] && (next < 0 || waiting[e.b] < waiting[next]) {
				next = e.b
			}
		}
		if next < 0 {
			for i := range seen {
				if !seen[i] && (next < 0 || waiting[i] < waiting[next]) {
					next = i
				}
			}
		}
		seen[next] = true
		order = append(order, next)
		for _, e := range g.links {
			if e.a == next {
				waiting[e.b]--
			}
		}
		last = next
	}
	var grids []ReadingGrid
	side := int(math.Ceil(math.Sqrt(float64(size))))
	for _, cols := range []int{side, side + 1, side - 1, side + 2} {
		for _, diagonal := range []bool{true, false} {
			trial := g.clone()
			for i, k := range order {
				col, row := i%cols, i/cols
				if row%2 != 0 {
					col = cols - 1 - col
				}
				x, y := col, row
				if diagonal {
					x, y = row+(col+1)/2, row-col/2
				}
				trial.cells[k] = gridCell{float64(x), float64(y)}
			}
			grids = append(grids, trial)
		}
	}
	return grids
}
