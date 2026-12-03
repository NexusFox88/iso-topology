package routing_test

import (
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

func TestPlanSimpleRoutesUseMinimumBends(t *testing.T) {
	// Vary size, offset, direction and axis rather than accepting one screenshot.
	for _, vertical := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			for _, offset := range []float64{-15, 0, 15, 30} {
				for _, size := range []float64{50, 80, 120} {
					a := geometry.PlanRect{Id: "a", X: 0, Y: 0, W: 100, D: 100, H: 20}
					b := geometry.PlanRect{Id: "b", X: 220, Y: offset, W: 80, D: size, H: 20}
					if vertical {
						a.X, a.Y, a.W, a.D = a.Y, a.X, a.D, a.W
						b.X, b.Y, b.W, b.D = b.Y, b.X, b.D, b.W
					}
					if reverse {
						a, b = b, a
					}
					n := &model.Node{Connectors: []*model.Connector{{From: a.Id, To: b.Id, Routing: "orthogonal"}}}
					rects := []geometry.PlanRect{a, b}
					_, old := routing.RoutePlanGeometry(n, rects, true)
					got, _ := routing.SimplifyPlanRoutes(rects, old, nil, 0, 0)
					if len(got) != 1 || geometry.PlanBends(got[0].Pts) != 0 || !routing.PlanAttachmentsValid(got[0].Pts, a, b) || !routing.PlanRouteSurfaceClear(got[0], rects, got, 0, 0) {
						t.Fatalf("axis=%v reverse=%v offset=%v size=%v: %+v", vertical, reverse, offset, size, got)
					}
					again, _ := routing.SimplifyPlanRoutes(rects, old, nil, 0, 0)
					if !reflect.DeepEqual(got, again) {
						t.Fatal("nondeterministic route")
					}
				}
			}
		}
	}
}

func TestPlanSimpleRoutesDiagonalAndObstacle(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		a := geometry.PlanRect{Id: "a", W: 80, D: 80, H: 20}
		b := geometry.PlanRect{Id: "b", X: 220, Y: 220, W: 80, D: 80, H: 20}
		if reverse {
			a, b = b, a
		}
		n := &model.Node{Connectors: []*model.Connector{{From: a.Id, To: b.Id, Routing: "orthogonal"}}}
		for _, blocked := range []bool{false, true} {
			rects := []geometry.PlanRect{a, b}
			if blocked {
				rects = append(rects, geometry.PlanRect{Id: "obstacle", X: 0, Y: 140, W: 300, D: 60, H: 20})
			}
			_, old := routing.RoutePlanGeometry(n, rects, true)
			got, _ := routing.SimplifyPlanRoutes(rects, old, nil, 0, 0)
			if !blocked && geometry.PlanBends(got[0].Pts) != 1 {
				t.Fatalf("unobstructed diagonal should have one turn: %v", got[0].Pts)
			}
			if blocked && !reflect.DeepEqual(got[0].Pts, old[0].Pts) && geometry.RouteHitsRect(got[0].Pts, rects[2]) {
				t.Fatal("simplification tunneled through obstacle")
			}
		}
	}
}

func TestPlanSimpleRoutesPreserveAuthoredConstraints(t *testing.T) {
	a := geometry.PlanRect{Id: "a", W: 80, D: 80, H: 20}
	b := geometry.PlanRect{Id: "b", X: 220, Y: 220, W: 80, D: 80, H: 20}
	for _, c := range []*model.Connector{
		{From: "a.port-right", To: "b.port-left", Routing: "orthogonal"},
		{From: "a", To: "b", Routing: "straight"},
		{From: "a", To: "b", Elbow: "xFirst"},
		{From: "a", To: "b", Bend: &model.WorldPoint{WX: 20}},
		{From: "a", To: "b", Waypoints: []model.WorldPoint{{WX: 120, WY: 20}}},
		{From: "a", To: "b", Waypoints3D: []model.WorldPoint{{WX: 120, WY: 20, WZ: 30}}},
	} {
		n := &model.Node{Connectors: []*model.Connector{c}}
		rects := []geometry.PlanRect{a, b}
		_, old := routing.RoutePlanGeometry(n, rects, true)
		got, _ := routing.SimplifyPlanRoutes(rects, old, nil, 0, 0)
		if !reflect.DeepEqual(old, got) {
			t.Fatalf("changed authored constraint: %+v", c)
		}
	}
}
