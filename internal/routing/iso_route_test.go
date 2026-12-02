package routing_test

import (
	"encoding/json"
	"reflect"
	"testing"

	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// Exercise the routing boundary without rendering or parsing SVG. Observation
// flags and previous requests must not change route selection or authored data.
func TestIsoRouterObservationAndRequestIsolation(t *testing.T) {
	infos := []scene.PartInfo{
		{Id: "a", Shape: "rectangle", W: 100, D: 100, H: 20},
		{Id: "b", Shape: "rectangle", W: 100, D: 100, H: 40, OffWX: 400, OffWY: 200, OffWZ: 30},
	}
	conns := []*model.Connector{
		{From: "a.right", To: "b.left", Routing: "orthogonal"},
		{From: "a.right", To: "b.left", Routing: "orthogonal2"},
		{From: "a.right", To: "b.left", Routing: "straight"},
		{From: "a.right", To: "b.left", Routing: "bezier"},
		{From: "a.port-right", To: "b.port-left", Routing: "orthogonal", Waypoints3D: []model.WorldPoint{{WX: 220, WY: 150, WZ: 60}}},
	}
	before, err := json.Marshal(conns)
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(collect, trace bool) []routing.IsoPath {
		r := routing.NewIsoRouter(conns, infos, nil)
		paths := make([]routing.IsoPath, len(conns))
		for i, c := range conns {
			p, ok := r.Resolve(i, c, collect, trace)
			if !ok || len(p.Points) < 2 {
				t.Fatalf("connector %d produced no route", i)
			}
			if (c.Routing == "straight" || c.Routing == "bezier") && (len(p.RouteWorld) != 0 || len(p.RouteScreen) != 0) {
				t.Fatalf("connector %d leaked legacy data-route geometry", i)
			}
			if collect && (len(p.World3D) < 2 || (c.Routing == "bezier" && len(p.ObservedWorld) != routing.BezierRouteSamples+1)) {
				t.Fatalf("connector %d lost historical observation", i)
			}
			if trace && p.Trace == nil {
				t.Fatalf("connector %d lost provenance", i)
			}
			paths[i] = p
		}
		return paths
	}
	baseline := resolve(false, false)
	for _, flags := range [][2]bool{{true, false}, {true, true}, {false, false}} {
		paths := resolve(flags[0], flags[1])
		for i, p := range paths {
			want := baseline[i]
			if !reflect.DeepEqual(p.Points, want.Points) || !reflect.DeepEqual(p.RouteWorld, want.RouteWorld) || !reflect.DeepEqual(p.RouteScreen, want.RouteScreen) {
				t.Fatalf("connector %d changed with observation flags %v or another request", i, flags)
			}
		}
	}
	after, err := json.Marshal(conns)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("routing mutated authored connectors")
	}
}
