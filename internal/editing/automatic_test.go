package editing

import (
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"testing"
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
