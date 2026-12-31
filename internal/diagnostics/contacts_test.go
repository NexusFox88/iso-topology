package diagnostics

import (
	"github.com/NexusFox88/iso-topology/internal/routing"
	"testing"
)

func TestDrawingContactsClassifiesSubmittedGeometry(t *testing.T) {
	route := func(i int, p ...[2]float64) routing.ConnectorRoute {
		return routing.ConnectorRoute{Index: i, Drawing: &routing.ConnectorDrawing{Kind: "polyline", Points: p}}
	}
	h := route(0, [2]float64{0, 0}, [2]float64{10, 0})
	for _, tc := range []struct {
		name     string
		x, start float64
		mask     bool
		want     string
	}{
		{"shared start", 0, 0, false, ""}, {"meet", 10, -2, false, ""}, {"near miss", 5, .1, false, ""}, {"different ports", 3, -2, false, "route-crossing"}, {"interior", 6, -2, false, "route-crossing"}, {"opaque", 5, -2, true, "projected-crossing"}, {"outside mask", 5, -9, true, "route-crossing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := route(1, [2]float64{tc.x, tc.start}, [2]float64{tc.x, 2})
			if tc.mask {
				v.Drawing.Coverage.Spans = []routing.ConnectorCoverSpan{{T0: .4, T1: .6, OpaqueParts: []string{"frame"}}}
			}
			g := DrawingContacts([]routing.ConnectorRoute{h, v}, 1)
			if tc.want == "" && len(g) != 0 || tc.want != "" && (len(g) != 1 || g[0].Kind != tc.want || (g[0].Severity == "error") != (tc.want == "route-crossing")) {
				t.Fatalf("contacts: %+v", g)
			}
		})
	}
	if got := DrawingContacts([]routing.ConnectorRoute{{Index: 3}}, 1); len(got) != 1 || got[0].Severity != "error" {
		t.Fatal(got)
	}
}
