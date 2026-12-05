package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"testing"
)

func TestModelCaptionPrefersNearbySide(t *testing.T) {
	owner := geometry.ScreenRect{X0: 0, Y0: 0, X1: 100, Y1: 70}
	obstacle := geometry.ScreenRect{X0: 0, Y0: 80, X1: 100, Y1: 200}
	obstacles := []geometry.ScreenRect{owner, obstacle}
	x, y := PlaceModelCaption(90, 24, owner, 5, 84, obstacles)
	got := geometry.ScreenRect{X0: x, Y0: y, X1: x + 90, Y1: y + 24}
	if geometry.Collides(got, obstacles) || screenRectDistance(got, owner) > 11 {
		t.Fatalf("caption lost its owner: %+v", got)
	}
	x, y = PlaceModelCaption(90, 24, owner, 5, 84, []geometry.ScreenRect{owner})
	if x != 5 || y != 84 {
		t.Fatal("changed a clear preferred caption")
	}
}

func TestModelConnectorCaptionUsesRealClearance(t *testing.T) {
	c := &model.Connector{Label: "query", LabelFontFamily: "Source Sans Pro"}
	req := ConnectorTextRequest{C: c, Block: typography.LayoutScreenText("query", "Source Sans Pro", "600", 13), Points: [][2]float64{{0, 0}, {70, 0}}}
	original := ConnectorTextPlacement{X: 35, Y: 0, Box: ConnectorTextBox(req, 35, 0)}
	positions := []ConnectorTextPlacement{original}
	strokes := []ConnectorTextStroke{{Owner: 0, A: [2]float64{0, 0}, B: [2]float64{70, 0}, Radius: 1}}
	source := func() (ConnectorTextBodies, bool) { return ConnectorTextBodies{DeferredCaptions: true}, true }
	changed := RefineModelConnectorText(positions, []ConnectorTextRequest{req}, nil, nil, strokes, source)
	if !changed[0] || !positions[0].Clear || ConnectorTextStrokeHits(positions[0].Box, strokes) {
		t.Fatalf("label hides its own short edge: %+v", positions)
	}
	// An unsupported producer cannot grant a clearance certificate.
	positions[0] = original
	changed = RefineModelConnectorText(positions, []ConnectorTextRequest{req}, nil, nil, strokes, func() (ConnectorTextBodies, bool) { return ConnectorTextBodies{}, false })
	if changed[0] || positions[0] != original {
		t.Fatal("changed unsupported scene")
	}
}
