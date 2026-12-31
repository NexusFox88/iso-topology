package routing

import (
	"slices"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func TestReadingPlanSharedDocks(t *testing.T) {
	// The diagonal branch shares its departure and its arrow with straight
	// links. An independent path crosses its middle leg.
	for _, vertical := range []bool{false, true} {
		for _, mode := range []string{"free", "authored", "blocked"} {
			point := func(x, y float64) [2]float64 {
				if vertical {
					return [2]float64{y, x}
				}
				return [2]float64{x, y}
			}
			box := func(id string, x, y float64) geometry.PlanRect {
				p := point(x, y)
				return geometry.PlanRect{Id: id, X: p[0], Y: p[1], W: 120, D: 120, H: 30}
			}
			a, b, c, d := box("a", 0, 0), box("b", 400, 0), box("c", 0, 480), box("d", 400, 480)
			u, v := box("u", 0, 240), box("v", 400, 240)
			rects := []geometry.PlanRect{a, b, c, d, u, v}
			edge := func(i int, from, to geometry.PlanRect, pts ...[2]float64) scene.PlanEdge {
				return scene.PlanEdge{Ci: i, C: &model.Connector{From: from.Id, To: to.Id, Arrow: "triangle"}, From: from, To: to, Pts: pts}
			}
			edges := []scene.PlanEdge{
				edge(0, a, b, point(120, 60), point(400, 60)),
				edge(1, c, d, point(120, 540), point(400, 540)),
				edge(2, u, v, point(120, 300), point(400, 300)),
				edge(3, a, d, point(120, 60), point(260, 60), point(260, 540), point(400, 540)),
			}
			if mode == "blocked" {
				r := box("obstacle", 150, 90)
				r.W, r.D = 56, 56
				rects = append(rects, r)
			}
			if mode == "authored" {
				edges[3].C.Elbow = "x"
			}
			before := slices.Clone(edges[3].Pts)
			SpreadReadingPorts(edges, rects)
			p := edges[3].Pts
			if mode != "free" {
				if !slices.Equal(before, p) {
					t.Fatalf("%s branch changed: %v", mode, p)
				}
				continue
			}
			if p[0] == before[0] || p[3] == before[3] || !PlanAttachmentsValid(p, a, d) {
				t.Fatalf("coincident or invalid docks: %v", p)
			}
			cross, ok := geometry.SegInt(p[1], p[2], edges[2].Pts[0], edges[2].Pts[1])
			want := point(260, 300)
			if !ok || cross.X != want[0] || cross.Y != want[1] {
				t.Fatalf("crossing moved: %v", p)
			}
		}
	}
}
