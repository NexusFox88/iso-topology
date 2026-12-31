package render

import (
	"strings"
	"testing"
)

func TestReadingOverpassKeepsBothWireIdentities(t *testing.T) {
	below := bridgeWire{index: 2, layer: 1, width: 3, points: [][2]float64{{0, 40}, {120, 40}}}
	above := bridgeWire{index: 3, layer: 1, width: 3, points: [][2]float64{{50, 0}, {50, 88}}}
	var b strings.Builder
	above.separate(&b, []bridgeWire{below}, "#101824", 2)
	svg := b.String()
	if !HasOverpass(svg, 2, 3, 0, 0, 50, 40) || HasOverpass(svg, 3, 2, 0, 0, 50, 40) || HasOverpass(svg, 2, 3, 0, 1, 50, 40) ||
		strings.Contains(svg, "data-connector") || !strings.Contains(svg, `stroke="#101824"`) {
		t.Fatal(svg)
	}
	for _, s := range []bridgeWire{
		{index: 4, layer: 0, width: 3, points: above.points},                     // painted earlier
		{index: 4, layer: 1, width: 3, points: [][2]float64{{70, 2}, {70, 43}}},  // tip
		{index: 4, layer: 1, width: 3, points: [][2]float64{{0, 39}, {100, 41}}}, // near parallel
		{index: 4, layer: 1, width: 3, points: [][2]float64{{0, 0}, {0, 80}}},    // endpoint
	} {
		b.Reset()
		s.separate(&b, []bridgeWire{below}, "white", 1)
		if b.Len() != 0 {
			t.Fatalf("unsafe mask: %s", b.String())
		}
	}
}
