package routing

import (
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
)

// coverageIndex only rejects point queries outside conservative face bounds.
// Leaves still use the original polygon predicate, including its boundary
// tolerance and degenerate-face behavior. Faces remain in authored order for
// intersection cuts and reporting; the index owns a separate permutation.
type coverageIndex struct {
	nodes []coverageIndexNode
	order []int
}
type coverageIndexNode struct {
	bounds              geometry.OccRect
	lo, hi, left, right int
}

func newCoverageIndex(faces []coverageFace) *coverageIndex {
	if len(faces) < 32 {
		return nil
	}
	index := &coverageIndex{order: make([]int, len(faces))}
	for i, f := range faces {
		b := f.bounds
		for _, v := range []float64{b.X0, b.Y0, b.X1, b.Y1} {
			// Preserve the old linear predicate for non-finite caller-supplied regions.
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil
			}
		}
		index.order[i] = i
	}
	var build func(int, int) int
	build = func(lo, hi int) int {
		bounds := faces[index.order[lo]].bounds
		for _, i := range index.order[lo+1 : hi] {
			b := faces[i].bounds
			bounds.X0 = math.Min(bounds.X0, b.X0)
			bounds.Y0 = math.Min(bounds.Y0, b.Y0)
			bounds.X1 = math.Max(bounds.X1, b.X1)
			bounds.Y1 = math.Max(bounds.Y1, b.Y1)
		}
		at := len(index.nodes)
		index.nodes = append(index.nodes, coverageIndexNode{bounds: bounds, lo: lo, hi: hi, left: -1, right: -1})
		if hi-lo <= 8 {
			return at
		}
		horizontal := bounds.X1-bounds.X0 >= bounds.Y1-bounds.Y0
		ids := index.order[lo:hi]
		center := func(i int) float64 {
			b := faces[i].bounds
			if horizontal {
				return b.X0*.5 + b.X1*.5
			}
			return b.Y0*.5 + b.Y1*.5
		}
		sort.Slice(ids, func(i, j int) bool {
			a, b := center(ids[i]), center(ids[j])
			if a == b {
				return ids[i] < ids[j]
			}
			return a < b
		})
		middle := lo + (hi-lo)/2
		left, right := build(lo, middle), build(middle, hi)
		index.nodes[at].left, index.nodes[at].right = left, right
		return at
	}
	build(0, len(faces))
	return index
}

func coverageBoundsContain(b geometry.OccRect, p [2]float64) bool {
	const epsilon = 1e-8 // Exactly the existing PolygonContains broad-phase margin.
	return !(p[0] < b.X0-epsilon || p[0] > b.X1+epsilon || p[1] < b.Y0-epsilon || p[1] > b.Y1+epsilon)
}
func (f coverageFace) contains(p [2]float64) bool {
	return coverageBoundsContain(f.bounds, p) && geometry.PolygonContains(p, f.poly)
}
func (index *coverageIndex) contains(faces []coverageFace, p [2]float64, at int) bool {
	node := index.nodes[at]
	if !coverageBoundsContain(node.bounds, p) {
		return false
	}
	if node.left < 0 {
		for _, i := range index.order[node.lo:node.hi] {
			if faces[i].contains(p) {
				return true
			}
		}
		return false
	}
	return index.contains(faces, p, node.left) || index.contains(faces, p, node.right)
}
