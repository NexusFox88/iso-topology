package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
	"sort"
)

// channelAlternatives exposes sparse free tracks as independent choices to the
// joint allocator. Unlike one shortest-path answer per edge, alternative tracks
// allow a later constrained edge to displace an earlier flexible edge.
func channelAlternatives(source, target [3]float64, sx, sy, tx, ty float64, obstacles []geometry.PlanRect) [][][3]float64 {
	z := math.Min(source[2], target[2])
	a, b := source, target
	a[0] += sx * 24
	a[1] += sy * 24
	b[0] += tx * 24
	b[1] += ty * 24
	var xs, ys []float64
	for _, r := range obstacles {
		if r.Container {
			continue
		}
		xs = append(xs, r.X-24, r.X+r.W+24)
		ys = append(ys, r.Y-24, r.Y+r.D+24)
	}
	choose := func(v []float64, mid float64) []float64 {
		if len(v) == 0 {
			return nil
		}
		v = r2Coords(v)
		lo, hi := v[0], v[len(v)-1]
		sort.SliceStable(v, func(i, j int) bool {
			a, b := math.Abs(v[i]-mid), math.Abs(v[j]-mid)
			if a != b {
				return a < b
			}
			return v[i] < v[j]
		})
		if len(v) > 6 {
			v = v[:6]
		}
		return r2Coords(append(v, lo, hi))
	}
	xs = choose(xs, (source[0]+target[0])/2)
	ys = choose(ys, (source[1]+target[1])/2)
	var out [][][3]float64
	for _, x := range xs {
		out = append(out, OrthogonalThread3D([][3]float64{source, a, {a[0], a[1], z}, {x, a[1], z}, {x, b[1], z}, {b[0], b[1], z}, b, target}))
	}
	for _, y := range ys {
		out = append(out, OrthogonalThread3D([][3]float64{source, a, {a[0], a[1], z}, {a[0], y, z}, {b[0], y, z}, {b[0], b[1], z}, b, target}))
	}
	return out
}

func adjacentTrunks(world [][3]float64, pitch float64) [][][3]float64 {
	best, axis, longest := 0, 0, 2*pitch
	for i := 1; i+2 < len(world); i++ {
		a, b := world[i], world[i+1]
		if a[2] != b[2] {
			continue
		}
		for d := 0; d < 2; d++ {
			length := math.Abs(a[1-d] - b[1-d])
			if length <= longest || a[d] != b[d] || world[i-1][1-d] != a[1-d] || world[i+2][1-d] != b[1-d] || world[i-1][2] != a[2] || world[i+2][2] != b[2] {
				continue
			}
			best, axis, longest = i, d, length
		}
	}
	if best == 0 {
		return nil
	}
	var lanes [][][3]float64
	for _, delta := range []float64{-pitch, pitch, -2 * pitch, 2 * pitch} {
		a, b := world[best][axis]-world[best-1][axis], world[best+1][axis]-world[best+2][axis]
		if (a+delta)*a <= 0 || (b+delta)*b <= 0 || math.Min(math.Abs(a+delta), math.Abs(b+delta)) < 10 {
			continue
		}
		lane := append([][3]float64(nil), world...)
		lane[best][axis] += delta
		lane[best+1][axis] += delta
		lanes = append(lanes, lane)
	}
	return lanes
}
