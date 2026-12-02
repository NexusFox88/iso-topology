package isotopo_test

import (
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/layout"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// An auto-sized group must grow to fit its own caption: a long label on a
// narrow content box widens the slab so the caption never overruns it.
func TestLabelReservedFootprint_GrowsForLongCaption(t *testing.T) {
	g := &model.CompositePart{
		ID: "obs", Shape: "group",
		Label: "LangSmith · Observability & Tracing Suite",
		Parts: []*model.CompositePart{{ID: "a", Shape: "rectangle"}},
	}
	contentW := 168.0 // two small chips in a row — far narrower than the caption
	w, _ := layout.LabelReservedFootprint(g, contentW, 200, 28)
	if w <= contentW {
		t.Fatalf("slab width must grow to fit a long caption: got %.0f, content was %.0f", w, contentW)
	}
}

// A short caption that already fits must not change the footprint — existing
// diagrams stay byte-identical (the golden suite depends on this).
func TestLabelReservedFootprint_NoOpWhenItFits(t *testing.T) {
	g := &model.CompositePart{
		ID: "svc", Shape: "group", Label: "API",
		Parts: []*model.CompositePart{{ID: "a", Shape: "rectangle"}},
	}
	w, d := layout.LabelReservedFootprint(g, 400, 300, 80)
	if w != 400 || d != 300 {
		t.Fatalf("a caption that already fits must not resize the slab: got (%.0f, %.0f)", w, d)
	}
}

// A group with no caption (or no children) reserves nothing.
func TestLabelReservedFootprint_NoCaptionNoChange(t *testing.T) {
	cases := []*model.CompositePart{
		{ID: "g", Shape: "group", Parts: []*model.CompositePart{{ID: "a"}}},                                   // no label
		{ID: "g", Shape: "group", Label: "A very long caption that would otherwise force a wide slab indeed"}, // no children
	}
	for i, g := range cases {
		w, d := layout.LabelReservedFootprint(g, 120, 120, 40)
		if w != 120 || d != 120 {
			t.Fatalf("case %d: must not reserve without both a caption and children: got (%.0f, %.0f)", i, w, d)
		}
	}
}

// Explicit author dimensions still win end-to-end: a group sized by the author
// keeps that size even when the caption would want more (the reservation only
// enlarges an auto-derived footprint, via ensureFootprint).
func TestGroupCaption_ExplicitDimsRespected(t *testing.T) {
	doc := &model.Document{Nodes: map[string]*model.Node{
		"scene": {Shape: "composite", Parts: []*model.CompositePart{
			{
				ID: "obs", Shape: "group",
				Label:  "LangSmith · Observability & Tracing Suite",
				Geom:   &model.Geom{W: 150, D: 120}, // author-fixed, deliberately narrow
				Layout: &model.Layout{Mode: "row"},
				Parts:  []*model.CompositePart{{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 60, D: 50, H: 16}}},
			},
		}},
	}}
	layout.ApplyLayout(doc.Nodes["scene"], nil)
	g := doc.Nodes["scene"].Parts[0]
	if g.Geom.W != 150 || g.Geom.D != 120 {
		t.Fatalf("explicit group dims must be respected, got W=%.0f D=%.0f", g.Geom.W, g.Geom.D)
	}
}
