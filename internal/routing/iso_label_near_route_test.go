package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math"
	"testing"
)

func TestDetachedNarrowLabelReturnsToRoute(t *testing.T) {
	route := [][2]float64{{0, 0}, {90, 0}}
	// The route is longer than 1.6 times the narrow label width. That must
	// not exempt a displaced label from restoration.
	x, y, ok := NearbyIsoLabel(route, 30, 45, -104, nil, nil)
	if !ok || math.Abs(y) > 40 || x < 0 || x > 90 {
		t.Fatalf("detached label retained: %g,%g %v", x, y, ok)
	}
	peer := []ConnectorTextStroke{{A: [2]float64{0, -18}, B: [2]float64{90, -18}, Radius: 2}}
	x, y, ok = NearbyIsoLabel(route, 30, 45, -104, nil, nil, peer...)
	box := geometry.ScreenRect{X0: x - 17, Y0: y - 12, X1: x + 17, Y1: y + 12}
	if !ok || ConnectorTextStrokeHits(box, peer) {
		t.Fatal("restoration covers another relationship")
	}
	if _, _, ok = NearbyIsoLabel(route, 30, 45, 18, nil, nil); ok {
		t.Fatal("already associated label changed")
	}
	wall := geometry.ScreenRegion{{{-200, -200}, {200, -200}, {200, 200}, {-200, 200}}}
	if _, _, ok = NearbyIsoLabel(route, 30, 45, -104, []geometry.ScreenRegion{wall}, nil); ok {
		t.Fatal("accepted label inside body")
	}
}
