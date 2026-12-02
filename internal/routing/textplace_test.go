package routing_test

import (
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	routingpkg "github.com/MarkovWangRR/iso-topology/internal/routing"
)

func TestPlaceTextKeepsCleanSpot(t *testing.T) {
	anchor := geometry.ScreenRect{X0: 100, Y0: 100, X1: 200, Y1: 180}
	x, y := routingpkg.PlaceTextBox(60, 20, anchor, 120, 190, 150, 140, nil)
	if x != 120 || y != 190 {
		t.Fatalf("clean preferred spot must be kept, got (%v, %v)", x, y)
	}
}

func TestPlaceTextAvoidsCrossingAndTouching(t *testing.T) {
	anchor := geometry.ScreenRect{X0: 100, Y0: 100, X1: 200, Y1: 180}
	// An obstacle sits exactly where the preferred spot is.
	blocker := geometry.ScreenRect{X0: 100, Y0: 185, X1: 220, Y1: 230}
	x, y := routingpkg.PlaceTextBox(60, 20, anchor, 120, 190, 150, 140, []geometry.ScreenRect{blocker})
	box := geometry.ScreenRect{X0: x, Y0: y, X1: x + 60, Y1: y + 20}
	if box.Intersects(blocker.Inflate(geometry.TextClearance)) {
		t.Fatalf("placed box still touches the obstacle: %+v", box)
	}
	if box.Intersects(anchor.Inflate(geometry.TextClearance)) {
		t.Fatalf("placed box touches its own anchor: %+v", box)
	}
}

func TestPlaceTextStaysInPreferredDirectionFirst(t *testing.T) {
	// Below is blocked NEAR the anchor only → consistency wins: the
	// label escalates distance WITHIN "below" rather than switching
	// sides.
	anchor := geometry.ScreenRect{X0: 0, Y0: 100, X1: 100, Y1: 180}
	blockNear := geometry.ScreenRect{X0: -50, Y0: 182, X1: 150, Y1: 230}
	x, y := routingpkg.PlaceTextBox(60, 20, anchor, 20, 190, 400, 140, []geometry.ScreenRect{blockNear})
	if y <= anchor.Y1 {
		t.Fatalf("label should remain below, got y=%v", y)
	}
	if x != anchor.Cx()-30 {
		t.Fatalf("below placement should stay centred, got x=%v", x)
	}
}

func TestPlaceTextFallsOutward(t *testing.T) {
	// Anchor on the far LEFT of the scene; below is blocked at EVERY
	// distance → the next candidate must be the leftward (peripheral)
	// side, not rightward into the scene.
	anchor := geometry.ScreenRect{X0: 0, Y0: 100, X1: 100, Y1: 180}
	blockBelow := geometry.ScreenRect{X0: -200, Y0: 182, X1: 300, Y1: 600}
	x, _ := routingpkg.PlaceTextBox(60, 20, anchor, 20, 190, 400, 140, []geometry.ScreenRect{blockBelow})
	if x >= anchor.X0 {
		t.Fatalf("text should fall outward (left), got x=%v", x)
	}
}

func TestLeaderStartsOnSilhouetteEdge(t *testing.T) {
	anchor := geometry.ScreenRect{X0: 100, Y0: 100, X1: 200, Y1: 200}
	// Box below the node: leader must start on the BOTTOM edge, never
	// inside the body.
	lx, ly := routingpkg.LeaderStart(anchor, 150, 300)
	if ly != anchor.Y1 || lx != 150 {
		t.Fatalf("leader should start at bottom edge centre, got (%v, %v)", lx, ly)
	}
	// Box to the right: starts on the right edge.
	lx, ly = routingpkg.LeaderStart(anchor, 350, 150)
	if lx != anchor.X1 || ly != 150 {
		t.Fatalf("leader should start at right edge, got (%v, %v)", lx, ly)
	}
}

func TestPlaceTextStackedLabelsDontCollide(t *testing.T) {
	anchor := geometry.ScreenRect{X0: 100, Y0: 100, X1: 200, Y1: 180}
	first := geometry.ScreenRect{X0: 120, Y0: 190, X1: 180, Y1: 210}
	x, y := routingpkg.PlaceTextBox(60, 20, anchor, 120, 190, 150, 300, []geometry.ScreenRect{first})
	box := geometry.ScreenRect{X0: x, Y0: y, X1: x + 60, Y1: y + 20}
	if box.Intersects(first.Inflate(geometry.TextClearance)) {
		t.Fatalf("second label overlaps the first: %+v", box)
	}
}
