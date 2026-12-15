package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"math"
)

// Projected bodies cast exclusion footprints onto the current route plane.
// This is conservative search guidance, not an inverse reconstruction of a
// submitted route: routes remain authored in world coordinates and are checked
// against the actual projected bodies before acceptance.
func (r *IsoRouter) negotiatedObstacles(infos []scene.PartInfo, from, to string) []geometry.PlanRect {
	z := math.Min(r.Anchors.BaseZ(from), r.Anchors.BaseZ(to))
	out := append([]geometry.PlanRect(nil), r.obstacles...)
	for _, p := range infos {
		if p.IsSubstrate || p.Id == model.ConnectorTarget(from) || p.Id == model.ConnectorTarget(to) {
			continue
		}
		region := PartBodyRegion(p, r.Anchors.Tx, r.Anchors.Ty)
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, poly := range region {
			for _, v := range poly {
				x, y := geometry.IsoUnproject(v[0]-r.Anchors.Tx, v[1]-r.Anchors.Ty, z)
				x0 = math.Min(x0, x)
				y0 = math.Min(y0, y)
				x1 = math.Max(x1, x)
				y1 = math.Max(y1, y)
			}
		}
		if !math.IsInf(x0, 1) {
			out = append(out, geometry.PlanRect{Id: p.Id, X: x0 - 2, Y: y0 - 2, W: x1 - x0 + 4, D: y1 - y0 + 4, Z: z, H: geometry.PlanThinH + 1})
		}
	}
	return out
}
