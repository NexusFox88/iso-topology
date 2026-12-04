package diagnostics

import (
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"testing"
)

func TestDesignConnectorSpaceDoesNotHideShortUnknownRoute(t *testing.T) {
	d := &routing.ConnectorDrawing{Kind: "polyline", Points: [][2]float64{{0, 0}, {10, 0}}, Arrow: [][2]float64{{10, 0}, {2, 3}, {2, -3}}}
	d.Coverage.UnresolvedParts = []string{"curved body"}
	scene := render.SceneResult{Routes: []routing.ConnectorRoute{{Index: 4, Drawing: d}}}
	short, issues := DesignConnectorSpace(scene, 960, 960)
	if len(issues) != 1 || short[4] <= 0 {
		t.Fatal("unknown body cannot make a provably short arrow lead disappear")
	}
	d.Points[0][0] = -40
	short, _ = DesignConnectorSpace(scene, 960, 960)
	if len(short) != 0 {
		t.Fatal("sufficient submitted lead flagged short")
	}
	d.Coverage.Spans = []routing.ConnectorCoverSpan{{Segment: 0, T0: 0, T1: .9, OpaqueParts: []string{"other"}}}
	short, _ = DesignConnectorSpace(scene, 960, 960)
	if len(short) != 1 {
		t.Fatal("known body cover did not shorten available lead")
	}
	d.Kind = "quadratic"
	short, _ = DesignConnectorSpace(scene, 960, 960)
	if len(short) != 0 {
		t.Fatal("unsupported curved path falsely certified")
	}
}
