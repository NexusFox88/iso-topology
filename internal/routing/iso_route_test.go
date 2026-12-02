package routing_test

import (
	"encoding/json"
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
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

// Bare child references must retain their identity across a platform boundary.
// Otherwise a source named "worker" silently attaches to the whole platform.
func TestCrossGroupRouteKeepsNamedEndpoints(t *testing.T) {
	infos := []scene.PartInfo{
		{Id: "platform", Shape: "rectangle", W: 300, D: 200, H: 14, IsSubstrate: true},
		{Id: "worker", Shape: "rectangle", W: 96, D: 96, H: 22, OffWX: 30, OffWY: 30, OffWZ: 14},
		{Id: "db", Shape: "cylinder", W: 96, D: 96, H: 30, OffWX: 450, OffWY: 200},
	}
	parts := []*model.CompositePart{{ID: "platform", Shape: "group", Parts: []*model.CompositePart{{ID: "worker", Shape: "rectangle"}}}, {ID: "db", Shape: "cylinder"}}
	for _, pair := range [][2]string{{"worker", "db"}, {"db", "worker"}, {"platform", "db"}} {
		c := &model.Connector{From: pair[0], To: pair[1], Routing: "orthogonal"}
		r := routing.NewIsoRouter([]*model.Connector{c}, infos, parts)
		from, _ := r.Anchors.Parse(r.From[0])
		to, _ := r.Anchors.Parse(r.To[0])
		if from != pair[0] || to != pair[1] {
			t.Fatalf("%v became %s → %s", pair, from, to)
		}
		if _, ok := r.Resolve(0, c, true, true); !ok {
			t.Fatal("lost cross-platform route")
		}
	}
}

func TestRiserClearsEndpointAtBothHeights(t *testing.T) {
	infos := []scene.PartInfo{{Id: "tile", Shape: "rectangle", W: 96, D: 96, H: 22, OffWZ: 14}}
	ar := routing.NewAnchorResolver(infos, 0, 0)
	for _, side := range []string{"left", "right", "front", "back"} {
		ref := "tile." + side
		x, y, z, _ := ar.World(ref)
		dx, dy := ar.Exit(ref)
		length := ar.RiserClearance(ref, x, y, dx, dy, z, 0, 24)
		if length < 24 {
			t.Fatal("shortened lead-out")
		}
		region := routing.PartBodyRegion(infos[0], 0, 0)
		for step := 0; step <= 28; step++ {
			sx, sy := geometry.ProjectIso(x+dx*length, y+dy*length, float64(step)/2)
			if region.Contains([2]float64{sx, sy}) {
				t.Fatalf("%s riser re-enters body at height %.1f", side, float64(step)/2)
			}
		}
		if got := ar.RiserClearance(ref, x, y, dx, dy, z, z, 24); got != 24 {
			t.Fatalf("same-tier stub changed: %v", got)
		}
	}
}
