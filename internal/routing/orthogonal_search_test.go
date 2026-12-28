package routing_test

import (
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/routing"
)

func TestRouteIncludesFinalBendInArrivalCost(t *testing.T) {
	// The elbow reaches the target first but needs a terminal bend. The
	// staircase ties it after that bend and wins by its inward X heading.
	start := routing.RouterAnchor{ID: "a", DX: 1}
	end := routing.RouterAnchor{ID: "b", X: 100, Y: 100, DX: -1}
	want := [][2]float64{{0, 0}, {50, 0}, {50, 100}, {100, 100}}
	if got := routing.Route(start, end, nil, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
