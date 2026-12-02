package geometry_test

import (
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

// rectsOverlap must be DEPTH-AWARE: two parts that share an x,y footprint but sit
// on different floors (one placed `above` the other — a topper, a chip resting on
// a plate) are STACKED, not colliding. Before the z-band check they registered as
// phantom node-overlaps the layout could never resolve by nudging gaps — the #1
// source of the diagram agent's measure_layout thrash / timeouts.
func TestRectsOverlap_DepthAware(t *testing.T) {
	body := geometry.PlanRect{X: 0, Y: 0, W: 100, D: 100, Z: 0, H: 40}
	cases := []struct {
		name string
		b    geometry.PlanRect
		want bool
	}{
		{"same floor, overlapping footprint", geometry.PlanRect{X: 50, Y: 50, W: 100, D: 100, Z: 0, H: 40}, true},
		{"stacked on top (above): same footprint, higher floor", geometry.PlanRect{X: 0, Y: 0, W: 100, D: 100, Z: 40, H: 20}, false},
		{"flat decoration on top (h≈0)", geometry.PlanRect{X: 0, Y: 0, W: 100, D: 100, Z: 40, H: 0}, false},
		{"disjoint footprint", geometry.PlanRect{X: 200, Y: 0, W: 100, D: 100, Z: 0, H: 40}, false},
		{"genuinely interpenetrating (same floor + footprint)", geometry.PlanRect{X: 10, Y: 10, W: 100, D: 100, Z: 10, H: 40}, true},
	}
	for _, c := range cases {
		if got := geometry.RectsOverlap(body, c.b); got != c.want {
			t.Errorf("%s: rectsOverlap = %v, want %v", c.name, got, c.want)
		}
		// symmetry
		if got := geometry.RectsOverlap(c.b, body); got != c.want {
			t.Errorf("%s (swapped): rectsOverlap = %v, want %v", c.name, got, c.want)
		}
	}
}
