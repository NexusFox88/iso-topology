package routing_test

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"testing"
)

func TestSupportingPlateDoesNotHideBoardTraces(t *testing.T) {
	infos := []scene.PartInfo{
		{Id: "plate", Shape: "rectangle", W: 400, D: 300, H: 12},
		{Id: "blocker", Shape: "rectangle", OffWX: 150, W: 40, D: 100, H: 80},
		{Id: "a", Shape: "rectangle", OffWX: 40, OffWY: 40, OffWZ: 12, W: 50, D: 50, H: 20},
		{Id: "b", Shape: "rectangle", OffWX: 250, OffWY: 40, OffWZ: 12, W: 50, D: 50, H: 20},
	}
	indexes := map[string]int{"plate": 0, "blocker": 1, "a": 2, "b": 3}
	if got := routing.ConnectorPaintLayer("a.right", "b.left", indexes, 0, false, infos); got != 1 {
		t.Fatalf("paint layer %d: expected above support, below foreground blocker", got)
	}
	infos[0].H = 100
	if got := routing.ConnectorPaintLayer("a.right", "b.left", indexes, 0, false, infos); got != 0 {
		t.Fatalf("raised route above an enclosing foreground body: %d", got)
	}
}
func TestShortConnectorLabelLeavesStrokeVisible(t *testing.T) {
	route := [][2]float64{{0, 0}, {24, 0}}
	x, y := routing.KeepShortRouteVisible(route, 12, 0, 70, nil, nil)
	if x == 12 && y == 0 {
		t.Fatal("pill still hides entire short route")
	}
	for _, p := range route {
		if p[0] >= x-35 && p[0] <= x+35 && p[1] >= y-10 && p[1] <= y+10 {
			t.Fatal("label hides endpoint")
		}
	}
	long := [][2]float64{{0, 0}, {400, 0}}
	x, y = routing.KeepShortRouteVisible(long, 200, 0, 70, nil, nil)
	if x != 200 || y != 0 {
		t.Fatal("clean inline label moved")
	}
	obstacle := []geometry.ScreenRect{{X0: -100, Y0: -100, X1: 100, Y1: -5}}
	_, y = routing.KeepShortRouteVisible(route, 12, 0, 70, obstacle, nil)
	if y < 0 {
		t.Fatal("label moved into body")
	}
}
