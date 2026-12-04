package routing

import (
	"encoding/json"
	"fmt"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"math"
	"reflect"
	"testing"
)

func TestIsoSimpleRoutesSharedCorridors(t *testing.T) {
	for _, shape := range []string{"rectangle", "cylinder"} {
		for _, size := range []float64{60, 100} {
			for direction := 0; direction < 4; direction++ {
				for _, offset := range []float64{-20, 0, 20} {
					t.Run(fmt.Sprintf("%s/%g/%d/%g", shape, size, direction, offset), func(t *testing.T) {
						x, y := 300., offset
						if direction%2 == 1 {
							x, y = y, x
						}
						if direction >= 2 {
							x, y = -x, -y
						}
						infos := []scene.PartInfo{{Id: "a", Shape: shape, W: size, D: size, H: 20}, {Id: "b", Shape: shape, W: size, D: size, H: 20, OffWX: x, OffWY: y}}
						c := &model.Connector{From: "a", To: "b", Routing: "orthogonal", Arrow: "triangle"}
						before, _ := json.Marshal(c)
						var expected IsoPath
						for i, flags := range [][2]bool{{false, false}, {true, false}, {true, true}, {false, true}} {
							r := NewIsoRouter([]*model.Connector{c}, infos, nil)
							p, ok := r.Resolve(0, c, flags[0], flags[1])
							if !ok {
								t.Fatal("missing route")
							}
							bends, _ := isoSimpleMeasure(p.Points)
							if bends != 0 {
								t.Fatalf("clear shared corridor needs no bends: %v", p.Points)
							}
							if i == 0 {
								expected = p
							} else if !reflect.DeepEqual(p.Points, expected.Points) || !reflect.DeepEqual(p.RouteWorld, expected.RouteWorld) {
								t.Fatal("observation changed geometry")
							}
							if flags[0] && len(p.World3D) != len(p.RouteWorld) {
								t.Fatal("lost world provenance")
							}
						}
						after, _ := json.Marshal(c)
						if string(before) != string(after) {
							t.Fatal("mutated authored connector")
						}
					})
				}
			}
		}
	}
}

func TestIsoSimpleRoutesRespectConstraints(t *testing.T) {
	infos := []scene.PartInfo{{Id: "a", Shape: "rectangle", W: 100, D: 80, H: 20}, {Id: "b", Shape: "rectangle", W: 100, D: 80, H: 20, OffWX: 300, OffWY: 15}}
	for _, kind := range []string{"face", "port", "bend", "elbow", "waypoint", "3d", "tier", "orthogonal2"} {
		t.Run(kind, func(t *testing.T) {
			c := &model.Connector{From: "a", To: "b", Routing: "orthogonal"}
			parts := append([]scene.PartInfo(nil), infos...)
			switch kind {
			case "face":
				c.From = "a.right"
			case "port":
				c.To = "b.port-left"
			case "bend":
				c.Bend = &model.WorldPoint{WX: 20}
			case "elbow":
				c.Elbow = "yFirst"
			case "waypoint":
				c.Waypoints = []model.WorldPoint{{WX: 180, WY: 180}}
			case "3d":
				c.Waypoints3D = []model.WorldPoint{{WX: 180, WY: 180, WZ: 50}}
			case "tier":
				parts[1].OffWZ = 30
			case "orthogonal2":
				c.Routing = "orthogonal2"
			}
			baseline := NewIsoRouter([]*model.Connector{c}, parts, nil)
			baseline.disableSimplify = true
			want, _ := baseline.Resolve(0, c, true, true)
			p, _ := NewIsoRouter([]*model.Connector{c}, parts, nil).Resolve(0, c, true, true)
			if !reflect.DeepEqual(p, want) {
				t.Fatal("changed authored or cross-tier route")
			}
		})
	}
}

func TestIsoSimpleRoutesDoNotCutThroughObstacle(t *testing.T) {
	infos := []scene.PartInfo{{Id: "a", Shape: "rectangle", W: 80, D: 80, H: 20}, {Id: "b", Shape: "rectangle", W: 80, D: 80, H: 20, OffWX: 400}, {Id: "wall", Shape: "rectangle", W: 100, D: 160, H: 60, OffWX: 180, OffWY: -40}}
	c := &model.Connector{From: "a", To: "b", Routing: "orthogonal"}
	r := NewIsoRouter([]*model.Connector{c}, infos, nil)
	baseline := *r
	baseline.disableSimplify = true
	baseline.srcIndex, baseline.tgtIndex = map[string]int{}, map[string]int{}
	want, _ := baseline.Resolve(0, c, false, false)
	got, _ := r.Resolve(0, c, false, false)
	if reflect.DeepEqual(want.Points, got.Points) {
		t.Fatal("automatic obstacle escape retained the blocked path")
	}
	coverage := ObserveConnectorCoverage(&ConnectorDrawing{Kind: "polyline", Points: got.Points}, []ConnectorPaintPart{{Id: "wall", Region: PartBodyRegion(infos[2], 0, 0)}})
	for _, span := range coverage.Spans {
		if len(span.OpaqueParts) > 0 && span.T1-span.T0 > 1e-5 {
			t.Fatal("escape still cuts through wall", got.Points)
		}
	}
	if bends, _ := isoSimpleMeasure(got.Points); bends > 2 {
		t.Fatal("simple obstacle escape needs at most two bends", got.Points)
	}
}

func TestIsoSimpleRoutesPreserveFutureCrossingPairs(t *testing.T) {
	route := [][2]float64{{0, 0}, {100, 0}}
	if isoSimpleCrowding(route, [][][2]float64{{{50, -50}, {50, 50}}}) == 0 {
		t.Fatal("missed future transverse crossing")
	}
	if isoSimpleCrowding(route, [][][2]float64{{{20, 5}, {80, 5}}}) == 0 {
		t.Fatal("missed near parallel overlap")
	}
	if isoSimpleCrowding(route, [][][2]float64{{{20, 30}, {80, 30}}}) != 0 {
		t.Fatal("invented overlap")
	}
	_, length := isoSimpleMeasure([][2]float64{{0, 0}, {50, 0}, {100, 0}})
	if math.Abs(length-100) > .001 {
		t.Fatal(length)
	}
}
