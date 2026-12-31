package editing

import (
	"testing"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestNewProjectKeepsAuthoredConstraints(t *testing.T) {
	root := &model.Node{Shape: "composite"}
	for _, id := range []string{"a", "b", "c", "d"} {
		root.Parts = append(root.Parts, &model.CompositePart{ID: id, Shape: "rectangle"})
	}
	for _, id := range []string{"b", "c", "d"} {
		root.Connectors = append(root.Connectors, &model.Connector{From: "a", To: id})
	}
	d := &model.Document{Nodes: map[string]*model.Node{"scene": root}}
	if o := NewProjectOptions(d, DesignOptions{}); o.Previous == nil || o.Previous.Presentation != layout.AutomaticPresentation {
		t.Fatal(o)
	}
	for _, prev := range []*layout.LayoutState{{Version: 1, Presentation: "reading-v2"}, {Version: 1, Positions: map[string]layout.LayoutPosition{"a": {Locked: true}}}, {Version: 1, DisplayWidth: 1250}} {
		if NewProjectOptions(d, DesignOptions{Previous: prev}).Previous != prev {
			t.Fatal("lost previous state")
		}
	}
	check := func() {
		t.Helper()
		if NewProjectOptions(d, DesignOptions{}).Previous != nil {
			t.Fatal("overrode authored constraint")
		}
	}
	root.Parts[0].Offset = &model.WorldPoint{}
	check()
	root.Parts[0].Offset = nil
	root.Connectors[1].From = "a.bottom"
	check()
	root.Connectors[1].From = "a"
	root.Connectors[0].Routing = "bezier"
	check()
	root.Connectors[0].Routing = ""
	d.Canvas = &model.Canvas{Projection: "top"}
	check()
}

func TestGridDiversityStaysWithinBudget(t *testing.T) {
	var ranks []gridEstimate
	for i := 0; i < 40; i++ {
		ranks = append(ranks, gridEstimate{cost: float64(i), bends: 10})
	}
	ranks[11].bends, ranks[21].bends, ranks[39].bends = 5, 5, 1
	if n := len(selectGrids(ranks, 10)); n != 8 || ranks[6].cost != 6 {
		t.Fatal("displaced a simple layout")
	}
	if n := len(selectGrids(ranks, 7)); n != 8 || ranks[5].cost != 5 || ranks[6].cost != 11 || ranks[7].cost != 21 {
		t.Fatalf("expected six cost winners and two near, low-bend grids, got %v", ranks[:8])
	}
}
