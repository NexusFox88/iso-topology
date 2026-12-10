package layout

import (
	"encoding/json"
	"math"
	"testing"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func modelLayoutFixture() *model.Node {
	return &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{
		{ID: "sink", Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{{ID: "db", Shape: "rectangle", Appearance: &model.Appearance{Asset: "saved-model"}}}},
		nil,
		{ID: "source", Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{{ID: "api", Shape: "rectangle"}}},
	}, Connectors: []*model.Connector{{From: "api.right", To: "db.left", Label: "query"}}}
}

func TestModelRootLayoutRanksLeafRelationships(t *testing.T) {
	n := modelLayoutFixture()
	before, _ := json.Marshal(n)
	a := ResolvedModelGraph(n, nil)
	if a.Parts[2].Offset.WX >= a.Parts[0].Offset.WX {
		t.Fatal("root ignored leaf-to-leaf dependency")
	}
	again := ResolvedModelGraph(n, nil)
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(again)
	if string(aj) != string(bj) {
		t.Fatal("nondeterministic layout")
	}
	after, _ := json.Marshal(n)
	if string(before) != string(after) {
		t.Fatal("layout changed authored source or connector endpoints")
	}
	// Ordinary groups also rank the same leaf dependencies; this is independent
	// of optional node appearance.
	n.Parts[0].Parts[0].Appearance = nil
	n.Parts = []*model.CompositePart{n.Parts[0], n.Parts[2]}
	ordinary := ResolvedDesignGraph(n, nil)
	if ordinary.Parts[1].Offset.WX >= ordinary.Parts[0].Offset.WX {
		t.Fatal("ordinary root ignored leaf dependency")
	}
}

func compactModelGroup() *model.Node {
	return &model.Node{Shape: "composite", Parts: []*model.CompositePart{{ID: "g", Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{
		{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 140, D: 140, H: 40}, Appearance: &model.Appearance{Asset: "saved-model"}},
		{ID: "b", Shape: "rectangle", Geom: &model.Geom{W: 140, D: 140, H: 40}},
		{ID: "c", Shape: "rectangle", Geom: &model.Geom{W: 140, D: 140, H: 40}},
	}}}, Connectors: []*model.Connector{{From: "a", To: "c"}, {From: "b", To: "c"}}}
}

func TestModelAutoGroupRemovesOnlySharedEmptyMargin(t *testing.T) {
	n := compactModelGroup()
	got := ResolvedModelGraph(n, nil).Parts[0]
	minX, minY := math.Inf(1), math.Inf(1)
	for _, p := range got.Parts {
		minX = math.Min(minX, p.Offset.WX)
		minY = math.Min(minY, p.Offset.WY)
	}
	if minX != 40 || minY != 40 {
		t.Fatalf("unexpected leading padding: %g,%g", minX, minY)
	}
	for _, p := range got.Parts {
		w, d := scene.PartFootprint(p)
		if p.Offset.WX+w > got.Geom.W || p.Offset.WY+d > got.Geom.D {
			t.Fatal("child outside fitted slab")
		}
	}
	for _, explicit := range []bool{false, true} {
		n := compactModelGroup()
		if explicit {
			n.Parts[0].Geom = &model.Geom{W: 2000, D: 2000, H: 12}
		} else {
			n.Parts[0].Parts[0].Offset = &model.WorldPoint{WX: 500, WY: 600, WZ: 3}
		}
		got := ResolvedModelGraph(n, nil).Parts[0]
		if explicit {
			if got.Geom.W != 2000 || got.Geom.D != 2000 {
				t.Fatal("explicit footprint resized")
			}
		} else if *got.Parts[0].Offset != *n.Parts[0].Parts[0].Offset {
			t.Fatal("authored nested pin changed")
		}
	}
}

func TestModelGraphForcePreservesPinsAndSeparatesSlabs(t *testing.T) {
	fixed := &model.CompositePart{ID: "a", Shape: "group", Geom: &model.Geom{W: 950, D: 220, H: 20}, Offset: &model.WorldPoint{WX: 220, WY: 150, WZ: 5}}
	b := &model.CompositePart{ID: "b", Shape: "group", Geom: &model.Geom{W: 160, D: 850, H: 20}}
	c := &model.CompositePart{ID: "c", Shape: "group", Geom: &model.Geom{W: 880, D: 430, H: 20}}
	pin := *fixed.Offset
	parts := []*model.CompositePart{fixed, nil, b, c}
	edges := []*model.Connector{{From: "a", To: "b"}, {From: "b", To: "a"}, {From: "b", To: "c"}, {From: "c", To: "a"}}
	var issues []model.Issue
	arrangeSeparatedGraph(parts, edges, &model.Layout{Mode: "auto"}, 40, "scene", &issues)
	if *fixed.Offset != pin {
		t.Fatal("force placement moved authored pin")
	}
	checkSiblingOverlaps(parts, "scene", &issues)
	if len(issues) != 0 {
		t.Fatalf("overlapping automatic slabs: %+v", issues)
	}
}

func TestModelAutoGroupKeepsSavedChildrenInsideAfterReopen(t *testing.T) {
	n := compactModelGroup()
	old := ResolvedModelGraph(n, nil)
	for _, p := range old.Parts[0].Parts {
		p.Offset.WY += 500
	}
	old.Parts[0].Geom.D += 500
	state := CaptureLayoutState(old)
	reopened := ResolvedModelGraph(n, nil)
	StabilizeLayout(reopened, n, state)
	current := CaptureLayoutState(reopened)
	if LayoutMovement(current, state) != 0 {
		t.Fatal("reopen moved saved children")
	}
	g := reopened.Parts[0]
	for _, p := range g.Parts {
		w, d := scene.PartFootprint(p)
		if p.Offset.WX+w > g.Geom.W || p.Offset.WY+d > g.Geom.D {
			t.Fatal("normalization clipped a restored child")
		}
	}
	// A deleted child does not force surviving saved nodes to repack.
	n.Parts[0].Parts = n.Parts[0].Parts[:2]
	removed := ResolvedModelGraph(n, nil)
	StabilizeLayout(removed, n, state)
	for _, p := range removed.Parts[0].Parts {
		prev := state.Positions["g/"+p.ID]
		if p.Offset.WX != prev.X || p.Offset.WY != prev.Y {
			t.Fatal("deletion moved a surviving child")
		}
	}
}
