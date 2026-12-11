package layout

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"math"
	"sort"
	"strings"
)

// InsertionNeighbors proposes empty-space candidates around semantic neighbors.
// Final projected collision, routing and typography checks belong to the caller.
// Radial nudges alone cannot escape a poor initial slot in a large composition.
func InsertionNeighbors(parts []*model.CompositePart, index int, edges []*model.Connector) [][2]float64 {
	if index < 0 || index >= len(parts) || parts[index] == nil {
		return nil
	}
	p := parts[index]
	neighbors := map[string]bool{}
	for _, e := range edges {
		if e == nil {
			continue
		}
		a, b := strings.Split(e.From, ".")[0], strings.Split(e.To, ".")[0]
		if a == p.ID {
			neighbors[b] = true
		}
		if b == p.ID {
			neighbors[a] = true
		}
	}
	w, d := scene.PartFootprint(p)
	var result [][2]float64
	var centers [][2]float64
	for _, q := range parts {
		if q == nil || q.Offset == nil || !neighbors[q.ID] {
			continue
		}
		qw, qd := scene.PartFootprint(q)
		x, y := q.Offset.WX, q.Offset.WY
		centers = append(centers, [2]float64{x + qw/2, y + qd/2})
		for _, gap := range []float64{24, 48, 96, 160, 256, 384} {
			for _, a := range []float64{x - w - gap, x + (qw-w)/2, x + qw + gap} {
				for _, b := range []float64{y - d - gap, y + (qd-d)/2, y + qd + gap} {
					result = append(result, [2]float64{a, b})
				}
			}
		}
	}
	cost := func(p [2]float64) float64 {
		sum := 0.0
		for _, c := range centers {
			sum += math.Hypot(p[0]+w/2-c[0], p[1]+d/2-c[1])
		}
		return sum
	}
	sort.SliceStable(result, func(i, j int) bool { return cost(result[i]) < cost(result[j]) })
	return result
}
