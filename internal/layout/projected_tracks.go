package layout

import (
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// projectedTrackClearance finds the smallest common track expansion outside
// every projected-body collision interval. It retains row/column membership,
// alignment and authored deltas; a tall foreground object cannot eat a rear
// node's content simply because their ground footprints are disjoint.
// Work is bounded by pairs of convex envelopes, with no render/search loop.
func projectedTrackClearance(kids []*model.CompositePart, xs, ys []float64, cols int) float64 {
	hulls := make([][][2]float64, len(kids))
	for i, k := range kids {
		w, d, h := scene.PartDimensions(k)
		o := iso25d.ConvertOpts{Width: w, Depth: d, Height: h}
		if k.Geom != nil {
			o.Sides = k.Geom.Sides
			o.Params = k.Geom.Params
			o.TopScale = k.Geom.TopScale
		}
		var pts [][2]float64
		for _, poly := range iso25d.ShapeBody(k.Shape, o).Polygons {
			for _, p := range poly {
				pts = append(pts, [2]float64{p[0] + (xs[i]-ys[i])*math.Sqrt(3)/2, p[1] + (xs[i]+ys[i])/2})
			}
		}
		hulls[i] = geometry.ConvexHull(pts)
	}
	type interval struct{ lo, hi float64 }
	var forbidden []interval
	collision := false
	for i, a := range hulls {
		for j := i + 1; j < len(hulls); j++ {
			b := hulls[j]
			if len(a) < 3 || len(b) < 3 {
				continue
			}
			dc, dr := float64(j%cols-i%cols), float64(j/cols-i/cols)
			vx, vy := (dc-dr)*math.Sqrt(3)/2, (dc+dr)/2
			lo, hi := math.Inf(-1), math.Inf(1)
			overlaps := true
			for _, poly := range [][][2]float64{a, b} {
				for k, p := range poly {
					q := poly[(k+1)%len(poly)]
					nx, ny := -(q[1] - p[1]), q[0]-p[0]
					length := math.Hypot(nx, ny)
					if length < 1e-9 {
						continue
					}
					nx /= length
					ny /= length
					amin, amax := projectTrackHull(a, nx, ny)
					bmin, bmax := projectTrackHull(b, nx, ny)
					if bmin >= amax-.01 || amin >= bmax-.01 {
						overlaps = false
					}
					speed := nx*vx + ny*vy
					if math.Abs(speed) < 1e-9 {
						if bmin > amax+6 || amin > bmax+6 {
							lo, hi = 1, 0
						}
						continue
					}
					enter, leave := (amin-6-bmax)/speed, (amax+6-bmin)/speed
					if enter > leave {
						enter, leave = leave, enter
					}
					lo = math.Max(lo, enter)
					hi = math.Min(hi, leave)
				}
			}
			collision = collision || overlaps
			if lo <= hi && hi >= 0 {
				forbidden = append(forbidden, interval{lo, hi})
			}
		}
	}
	// Already clear layouts stay byte-identical. Expansion is corrective,
	// not a blanket padding change or a replacement for the author's gap.
	if !collision {
		return 0
	}
	sort.Slice(forbidden, func(i, j int) bool { return forbidden[i].lo < forbidden[j].lo })
	extra := 0.
	for _, v := range forbidden {
		if v.lo > extra {
			break
		}
		if v.hi >= extra {
			extra = v.hi + .02
		}
	}
	if math.IsInf(extra, 0) || math.IsNaN(extra) {
		return 0
	}
	return extra
}

func projectTrackHull(poly [][2]float64, nx, ny float64) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range poly {
		v := p[0]*nx + p[1]*ny
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	return lo, hi
}
