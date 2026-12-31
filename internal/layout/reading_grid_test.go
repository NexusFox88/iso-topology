package layout_test

import (
	"testing"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestReadingInsertionClearsOversizedNeighbour(t *testing.T) {
	const pitch = 280
	for choice := range 4 {
		fixed := &model.CompositePart{ID: "fixed", Geom: &model.Geom{W: 1120, D: 840}}
		added := &model.CompositePart{ID: "new", Geom: &model.Geom{W: 176, D: 156}}
		node := &model.Node{Parts: []*model.CompositePart{fixed, added}}
		state := layout.LayoutState{Presentation: layout.ReadingPresentation, Positions: map[string]layout.LayoutPosition{
			fixed.ID: {X: 25, Y: 42, W: fixed.Geom.W, D: fixed.Geom.D, Locked: true},
		}}
		if err := layout.ResumeReadingGrid(node, &state, pitch, choice); err != nil {
			t.Fatal(err)
		}
		x, y := fixed.Offset.WX, fixed.Offset.WY
		if x != 25 || y != 42 {
			t.Fatalf("locked object moved to %v", fixed.Offset)
		}
		u, v := added.Offset.WX, added.Offset.WY
		gaps := []float64{u - x - fixed.Geom.W, v - y - fixed.Geom.D, x - u - added.Geom.W, y - v - added.Geom.D}
		if gaps[choice] < pitch/4 {
			t.Errorf("site %d leaves only %g units for the route", choice, gaps[choice])
		}
	}
}
