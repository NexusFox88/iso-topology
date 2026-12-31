package layout

import (
	"context"
	"fmt"
	"testing"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestReadingCustomPaintDoesNotOwnDimensions(t *testing.T) {
	state := &LayoutState{Presentation: AutomaticPresentation, Positions: map[string]LayoutPosition{
		"lane":      {W: 800, D: 360, H: 12},
		"lane/card": {X: 60, Y: 90, W: 168, D: 145, H: 24},
	}}
	for _, automatic := range []bool{true, false} {
		part := &model.CompositePart{ID: "card", Shape: "rectangle", Role: "hero",
			Geom: &model.Geom{W: 198, D: 145, H: 24}, Style: &model.Style{Palette: &model.Palette{Top: "#ffeedd"}}}
		n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{
			{ID: "lane", Shape: "group", Parts: []*model.CompositePart{part}},
		}}
		if err := ResumeReadingGridWithSizes(n, state, 300, 0, map[*model.CompositePart]bool{part: automatic}); err != nil {
			t.Fatal(err)
		}
		want := 198.0
		if automatic {
			want = 168
		}
		if part.Geom.W != want || part.Offset.WX != 60 || part.Style.Palette.Top != "#ffeedd" {
			t.Fatalf("auto=%t: %+v", automatic, part)
		}
	}
}

func TestReadingSweepIsBoundedAndDeterministic(t *testing.T) {
	n := &model.Node{Shape: "composite"}
	for i := 0; i < 64; i++ {
		id := fmt.Sprint(i)
		n.Parts = append(n.Parts, &model.CompositePart{ID: id, Shape: "rectangle"})
		n.Connectors = append(n.Connectors, &model.Connector{From: id, To: fmt.Sprint((i + 5) % 64)})
	}
	if _, err := CheckReadingInput(n); err == nil {
		t.Fatal("legacy grid limits must not change")
	}
	if _, err := CheckAutomaticInput(n); err != nil {
		t.Fatal(err)
	}
	a, b := AutomaticGrids(t.Context(), n), AutomaticGrids(t.Context(), n)
	if len(a) == 0 || len(a) > 8 || len(a) != len(b) {
		t.Fatal("unexpected search budget")
	}
	for i, g := range a {
		if g.Footprint() != b[i].Footprint() {
			t.Fatal("unstable ordering")
		}
		seen := map[gridCell]bool{}
		for _, cell := range g.cells {
			if seen[cell] {
				t.Fatal("duplicate slot")
			}
			seen[cell] = true
		}
		if len(seen) != 64 {
			t.Fatal("lost a component")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if len(AutomaticGrids(ctx, n)) != 0 {
		t.Fatal("ignored cancellation")
	}
	n.Parts = append(n.Parts, &model.CompositePart{ID: "extra", Shape: "rectangle"})
	if _, err := CheckAutomaticInput(n); err == nil {
		t.Fatal("unbounded layout")
	}
}
